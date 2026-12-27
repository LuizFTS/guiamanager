package browser

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// Session owns a launched Chromium browser instance, active page, and isolated temp download dir.
type Session struct {
	Browser     *rod.Browser
	Page        *rod.Page
	DownloadDir string
	launcher    *launcher.Launcher
}

// Open launches a local Chrome/Edge instance configured with an isolated temp download directory.
func Open(ctx context.Context, headless bool, customBrowserPath string) (*Session, error) {
	binPath := strings.TrimSpace(customBrowserPath)
	if binPath == "" {
		found, ok := launcher.LookPath()
		if !ok {
			return nil, fmt.Errorf("Chrome ou Edge não encontrado no sistema; configure o caminho do navegador em Configurações")
		}
		binPath = found
	} else if _, err := os.Stat(binPath); err != nil {
		return nil, fmt.Errorf("navegador configurado não encontrado em %q: %w", binPath, err)
	}

	downloadDir, err := os.MkdirTemp("", "guiamanager-dl-*")
	if err != nil {
		return nil, fmt.Errorf("criar pasta temporária de download: %w", err)
	}

	l := launcher.New().
		Bin(binPath).
		Headless(headless).
		Set("no-first-run").
		Set("disable-popup-blocking")
	if headless {
		l = l.Set("disable-gpu")
	}

	controlURL, err := l.Context(ctx).Launch()
	if err != nil {
		l.Cleanup()
		_ = os.RemoveAll(downloadDir)
		return nil, fmt.Errorf("iniciar navegador (%s): %w", binPath, err)
	}

	b := rod.New().ControlURL(controlURL).Context(ctx)
	if err := b.Connect(); err != nil {
		l.Kill()
		l.Cleanup()
		_ = os.RemoveAll(downloadDir)
		return nil, fmt.Errorf("conectar ao navegador via CDP: %w", err)
	}

	page, err := b.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		_ = b.Close()
		l.Kill()
		l.Cleanup()
		_ = os.RemoveAll(downloadDir)
		return nil, fmt.Errorf("abrir aba inicial: %w", err)
	}

	// Browser-level download behavior captures downloads triggered inside popups/new tabs as well.
	if err := (proto.BrowserSetDownloadBehavior{
		Behavior:      proto.BrowserSetDownloadBehaviorBehaviorAllow,
		DownloadPath:  downloadDir,
		EventsEnabled: true,
	}).Call(b); err != nil {
		_ = b.Close()
		l.Kill()
		l.Cleanup()
		_ = os.RemoveAll(downloadDir)
		return nil, fmt.Errorf("configurar pasta de download do navegador: %w", err)
	}

	return &Session{
		Browser:     b,
		Page:        page,
		DownloadDir: downloadDir,
		launcher:    l,
	}, nil
}

// Close closes the browser, removes its temporary profile, and cleans up the download directory.
func (s *Session) Close() {
	if s == nil {
		return
	}
	if s.Browser != nil {
		_ = s.Browser.Close()
	}
	if s.launcher != nil {
		s.launcher.Kill()
		s.launcher.Cleanup()
	}
	if s.DownloadDir != "" {
		_ = os.RemoveAll(s.DownloadDir)
	}
}

// SnapshotDir records filenames currently present in dir so WaitForPDF detects only new files.
func SnapshotDir(dir string) (map[string]bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	snap := make(map[string]bool, len(entries))
	for _, e := range entries {
		snap[e.Name()] = true
	}
	return snap, nil
}

// WaitForPDF polls downloadDir until a single new completed PDF appears and stops growing.
func WaitForPDF(ctx context.Context, downloadDir string, before map[string]bool) (string, error) {
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()

	lastSizes := make(map[string]int64)
	stableHits := make(map[string]int)

	for {
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("tempo esgotado aguardando download do PDF: %w", ctx.Err())
		case <-ticker.C:
			entries, err := os.ReadDir(downloadDir)
			if err != nil {
				return "", fmt.Errorf("ler pasta de download: %w", err)
			}
			for _, e := range entries {
				name := e.Name()
				if e.IsDir() || before[name] {
					continue
				}
				lower := strings.ToLower(name)
				if strings.HasSuffix(lower, ".crdownload") || strings.HasSuffix(lower, ".tmp") || strings.HasSuffix(lower, ".part") {
					continue
				}
				info, err := e.Info()
				if err != nil || info.Size() == 0 {
					continue
				}
				if prev, ok := lastSizes[name]; ok && prev == info.Size() {
					stableHits[name]++
					if stableHits[name] >= 2 {
						return filepath.Join(downloadDir, name), nil
					}
				} else {
					lastSizes[name] = info.Size()
					stableHits[name] = 0
				}
			}
		}
	}
}

// MoveFile ensures destination parent directories exist and moves src to dst,
// falling back to copy+remove when moving across Windows drives.
func MoveFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("criar pasta de destino %q: %w", filepath.Dir(dst), err)
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("abrir PDF temporário: %w", err)
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("criar PDF em %q: %w", dst, err)
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return fmt.Errorf("copiar PDF para destino: %w", err)
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return fmt.Errorf("finalizar gravação do PDF: %w", err)
	}
	_ = os.Remove(src)
	return nil
}

// ClickXPath waits for an element matched by XPath to become visible and clicks it.
func (s *Session) ClickXPath(ctx context.Context, xpath string, timeout time.Duration) error {
	el, err := s.waitElementX(ctx, xpath, timeout)
	if err != nil {
		return fmt.Errorf("aguardar elemento clicável (%s): %w", xpath, err)
	}
	if err := el.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("clicar em (%s): %w", xpath, err)
	}
	return nil
}

// TypeXPath waits for an input element matched by XPath and types text into it.
func (s *Session) TypeXPath(ctx context.Context, xpath, text string, timeout time.Duration) error {
	el, err := s.waitElementX(ctx, xpath, timeout)
	if err != nil {
		return fmt.Errorf("aguardar campo (%s): %w", xpath, err)
	}
	if err := el.Input(text); err != nil {
		return fmt.Errorf("preencher campo (%s): %w", xpath, err)
	}
	return nil
}

func (s *Session) waitElementX(ctx context.Context, xpath string, timeout time.Duration) (*rod.Element, error) {
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	p := s.Page.Context(waitCtx)
	el, err := p.ElementX(xpath)
	if err != nil {
		return nil, err
	}
	if err := el.WaitVisible(); err != nil {
		return nil, err
	}
	return el, nil
}

// SaveDebugScreenshot captures a best-effort screenshot when automation fails.
func SaveDebugScreenshot(page *rod.Page, debugDir, prefix string) string {
	if page == nil || strings.TrimSpace(debugDir) == "" {
		return ""
	}
	if err := os.MkdirAll(debugDir, 0o755); err != nil {
		return ""
	}
	data, err := page.Screenshot(true, nil)
	if err != nil {
		return ""
	}
	name := fmt.Sprintf("%s_%s.png", prefix, time.Now().Format("20060102_150405"))
	path := filepath.Join(debugDir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return ""
	}
	return path
}
