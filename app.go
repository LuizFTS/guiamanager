package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/LuizFTS/guiamanager/internal/excel"
	"github.com/LuizFTS/guiamanager/internal/generator"
	"github.com/LuizFTS/guiamanager/internal/generator/mg"
	"github.com/LuizFTS/guiamanager/internal/model"
	"github.com/LuizFTS/guiamanager/internal/rules"
	"github.com/LuizFTS/guiamanager/internal/store"
)

const appVersion = "0.1.0"

// App is the Wails-bound backend facade exposed to the Angular frontend.
type App struct {
	ctx      context.Context
	dataDir  string
	store    *store.Store
	registry *generator.Registry
	runner   *generator.Runner
	initErr  error
}

// NewApp constructs a new App instance.
func NewApp() *App {
	reg := generator.NewRegistry()
	reg.Register("MG", mg.New())
	return &App{registry: reg}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	dataDir, err := store.DefaultDataDir()
	if err != nil {
		a.initErr = err
		return
	}
	a.dataDir = dataDir

	st, err := store.Open(filepath.Join(dataDir, "guiamanager.db"))
	if err != nil {
		a.initErr = err
		return
	}
	a.store = st
	a.runner = generator.NewRunner(st, a.registry, dataDir, func(name string, payload any) {
		wailsruntime.EventsEmit(ctx, name, payload)
	})
}

func (a *App) shutdown(_ context.Context) {
	if a.runner != nil {
		a.runner.Cancel()
		a.runner.Wait()
	}
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) ensureReady() error {
	if a.initErr != nil {
		return fmt.Errorf("erro ao inicializar banco local: %w", a.initErr)
	}
	if a.store == nil {
		return errors.New("aplicação ainda inicializando")
	}
	return nil
}

// GetAppInfo returns application metadata for the frontend shell.
func (a *App) GetAppInfo() model.AppInfo {
	return model.AppInfo{
		Name:            "GuiaManager",
		Version:         appVersion,
		OS:              runtime.GOOS,
		DataDir:         a.dataDir,
		SupportedStates: a.registry.SupportedStates(),
	}
}

// ---------------------------------------------------------------------------
// Guias
// ---------------------------------------------------------------------------

func (a *App) ListGuias(filter model.GuiaFilter) ([]model.Guia, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.store.ListGuias(filter)
}

func (a *App) ListPeriodos() ([]string, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.store.ListDistinctPeriodos()
}

func (a *App) CreateGuia(in model.GuiaInput) (model.Guia, error) {
	if err := a.ensureReady(); err != nil {
		return model.Guia{}, err
	}
	rec, err := a.buildGuiaRecord(in)
	if err != nil {
		return model.Guia{}, err
	}
	return a.store.CreateGuia(rec)
}

func (a *App) UpdateGuia(in model.GuiaInput) (model.Guia, error) {
	if err := a.ensureReady(); err != nil {
		return model.Guia{}, err
	}
	if in.ID <= 0 {
		return model.Guia{}, errors.New("ID da guia inválido")
	}
	rec, err := a.buildGuiaRecord(in)
	if err != nil {
		return model.Guia{}, err
	}
	rec.ID = in.ID
	return a.store.UpdateGuia(rec)
}

func (a *App) DeleteGuias(ids []int64) (int64, error) {
	if err := a.ensureReady(); err != nil {
		return 0, err
	}
	return a.store.DeleteGuias(ids)
}

func (a *App) buildGuiaRecord(in model.GuiaInput) (store.GuiaRecord, error) {
	if in.LojaID <= 0 {
		return store.GuiaRecord{}, errors.New("selecione uma loja")
	}
	periodo, err := rules.NormalizePeriodo(in.Periodo)
	if err != nil {
		return store.GuiaRecord{}, err
	}
	vencimento, err := rules.NormalizeVencimento(in.Vencimento)
	if err != nil {
		return store.GuiaRecord{}, err
	}
	tipo := strings.ToUpper(strings.TrimSpace(in.Tipo))
	if tipo == "" {
		return store.GuiaRecord{}, errors.New("selecione o tipo de guia")
	}
	valor, err := rules.ParseMoney(in.Valor)
	if err != nil {
		return store.GuiaRecord{}, fmt.Errorf("valor inválido: %w", err)
	}
	if valor <= 0 {
		return store.GuiaRecord{}, errors.New("valor deve ser maior que zero")
	}
	fcp, err := rules.ParseMoney(in.FCP)
	if err != nil {
		return store.GuiaRecord{}, fmt.Errorf("FCP inválido: %w", err)
	}
	return store.GuiaRecord{
		LojaID:        in.LojaID,
		Periodo:       periodo,
		Vencimento:    vencimento,
		Tipo:          tipo,
		ValorCentavos: valor,
		FCPCentavos:   fcp,
		Notas:         normalizeStringSlice(in.Notas),
		Fretes:        normalizeStringSlice(in.Fretes),
	}, nil
}

// ---------------------------------------------------------------------------
// Excel import
// ---------------------------------------------------------------------------

func (a *App) SelectExcelFile() (string, error) {
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Selecionar planilha de guias",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Planilhas Excel (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
}

func (a *App) PreviewExcel(path string) (model.ImportPreview, error) {
	if err := a.ensureReady(); err != nil {
		return model.ImportPreview{}, err
	}
	if strings.TrimSpace(path) == "" {
		return model.ImportPreview{}, errors.New("nenhum arquivo selecionado")
	}
	return excel.Preview(path, a.store)
}

func (a *App) CommitExcelImport(rows []model.ImportPreviewRow) (model.ImportCommitResult, error) {
	if err := a.ensureReady(); err != nil {
		return model.ImportCommitResult{}, err
	}
	records := make([]store.GuiaRecord, 0, len(rows))
	for _, r := range rows {
		if r.Status != model.ImportValid || r.LojaID <= 0 {
			continue
		}
		records = append(records, store.GuiaRecord{
			LojaID:        r.LojaID,
			Periodo:       r.Periodo,
			Vencimento:    r.Vencimento,
			Tipo:          r.Tipo,
			ValorCentavos: r.ValorCentavos,
			FCPCentavos:   r.FCPCentavos,
			Notas:         normalizeStringSlice(r.Notas),
			Fretes:        normalizeStringSlice(r.Fretes),
		})
	}
	if len(records) == 0 {
		return model.ImportCommitResult{}, errors.New("nenhuma linha válida para importar")
	}
	return a.store.InsertGuiasBatch(records)
}

// ---------------------------------------------------------------------------
// Generation
// ---------------------------------------------------------------------------

func (a *App) StartGeneration(ids []int64) error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.runner.Start(a.ctx, ids)
}

func (a *App) CancelGeneration() {
	if a.runner != nil {
		a.runner.Cancel()
	}
}

func (a *App) IsGenerating() bool {
	if a.runner == nil {
		return false
	}
	return a.runner.IsRunning()
}

// ---------------------------------------------------------------------------
// Lojas, Portais, Settings & Previews
// ---------------------------------------------------------------------------

func (a *App) ListLojas() ([]model.Loja, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.store.ListLojas()
}

func (a *App) SaveLoja(in model.LojaInput) (model.Loja, error) {
	if err := a.ensureReady(); err != nil {
		return model.Loja{}, err
	}
	return a.store.SaveLoja(in)
}

func (a *App) DeleteLoja(id int64) error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.store.DeleteLoja(id)
}

func (a *App) ListPortals() ([]model.PortalConfig, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.store.ListPortals()
}

func (a *App) SavePortal(in model.PortalConfigInput) (model.PortalConfig, error) {
	if err := a.ensureReady(); err != nil {
		return model.PortalConfig{}, err
	}
	return a.store.SavePortal(in)
}

func (a *App) DeletePortal(id int64) error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.store.DeletePortal(id)
}

func (a *App) GetSettings() (model.AppSettings, error) {
	if err := a.ensureReady(); err != nil {
		return model.AppSettings{}, err
	}
	return a.store.GetSettings()
}

func (a *App) SaveSettings(in model.AppSettings) (model.AppSettings, error) {
	if err := a.ensureReady(); err != nil {
		return model.AppSettings{}, err
	}
	return a.store.SaveSettings(in)
}

// PreviewOutputPath resolves templates against a real guia (when guiaID > 0) or a sample MG guia.
func (a *App) PreviewOutputPath(dirTpl, fileTpl string, guiaID int64) model.PathPreview {
	g := model.Guia{
		Filial:     "05",
		UF:         "MG",
		CNPJ:       "12345678000190",
		IE:         "00123456789",
		Periodo:    "2026-11",
		Vencimento: "2026-12-09",
		Tipo:       "DIFAL",
		Notas:      []string{"12345", "12346"},
	}

	if guiaID > 0 && a.store != nil {
		loaded, err := a.store.GetGuiaByID(guiaID)
		if err != nil {
			return model.PathPreview{Error: err.Error()}
		}
		g = loaded
	}

	if a.store != nil {
		if settings, err := a.store.GetSettings(); err == nil {
			if strings.TrimSpace(dirTpl) == "" {
				dirTpl = settings.OutputDirTemplate
			}
			if strings.TrimSpace(fileTpl) == "" {
				fileTpl = settings.OutputFileTemplate
			}
		}
	}

	dir, name, full, err := rules.ResolveOutputPath(dirTpl, fileTpl, g)
	if err != nil {
		return model.PathPreview{Error: err.Error()}
	}
	obs, obsErr := rules.ObservationText(g.Tipo, g.Periodo, g.UF, g.Notas, g.Fretes)
	out := model.PathPreview{
		Dir:         dir,
		FileName:    name,
		FullPath:    full,
		Observation: obs,
	}
	if obsErr != nil {
		out.Error = obsErr.Error()
	}
	return out
}

// ---------------------------------------------------------------------------
// Logs & OS helpers
// ---------------------------------------------------------------------------

func (a *App) ListLogs(filter model.LogFilter) ([]model.GenerationLog, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.store.ListLogs(filter)
}

func (a *App) OpenPath(path string) error {
	return openWithOS(path)
}

func (a *App) OpenContainingFolder(path string) error {
	return openFolderWithOS(path)
}

func (a *App) SelectFolder() (string, error) {
	return wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Selecionar pasta base para salvar as guias",
	})
}

func (a *App) SelectBrowserBinary() (string, error) {
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Selecionar executável do Chrome ou Edge",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Executáveis (*.exe)", Pattern: "*.exe"},
		},
	})
}

func normalizeStringSlice(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		for _, part := range rules.SplitDocList(item) {
			out = append(out, part)
		}
	}
	return out
}
