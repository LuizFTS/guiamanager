package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/LuizFTS/guiamanager/internal/model"
)

var tipoDestinoMap = map[string]string{
	"ICMS":  "ICMS",
	"DIFAL": "DIFAL ENTRADAS",
	"ST":    "S.T",
	"ICAN":  "ICMS Antecipado",
	"ICAU":  "ICAU",
	"FOT":   "FOT",
}

var tipoArquivoMap = map[string]string{
	"ICMS":  "ICMS",
	"DIFAL": "DIFE",
	"ST":    "ICST",
	"ICAN":  "ICAN",
	"ICAU":  "ICAU",
	"FOT":   "FOT",
}

// TipoDestino returns the folder label for a tax slip type.
func TipoDestino(tipo string) string {
	if v, ok := tipoDestinoMap[strings.ToUpper(strings.TrimSpace(tipo))]; ok {
		return v
	}
	return "DESCONHECIDO"
}

// TipoArquivo returns the short filename code for a tax slip type.
func TipoArquivo(tipo string) string {
	if v, ok := tipoArquivoMap[strings.ToUpper(strings.TrimSpace(tipo))]; ok {
		return v
	}
	return "DESCONHECIDO"
}

// ResolveOutputPath evaluates directory and filename templates against a Guia.
// It sanitizes interpolated variable values so they cannot introduce path traversal
// or illegal Windows filename characters.
func ResolveOutputPath(dirTpl, fileTpl string, g model.Guia) (dir, fileName, fullPath string, err error) {
	dirTpl = strings.TrimSpace(dirTpl)
	fileTpl = strings.TrimSpace(fileTpl)
	if dirTpl == "" {
		return "", "", "", fmt.Errorf("template de pasta não pode ser vazio")
	}
	if fileTpl == "" {
		return "", "", "", fmt.Errorf("template de nome de arquivo não pode ser vazio")
	}

	ano, mes, err := PeriodoParts(g.Periodo)
	if err != nil {
		return "", "", "", err
	}
	anoVenc, mesVenc := "", ""
	if normVenc, verr := NormalizeVencimento(g.Vencimento); verr == nil {
		anoVenc = normVenc[0:4]
		mesVenc = normVenc[5:7]
	}

	tipo := strings.ToUpper(strings.TrimSpace(g.Tipo))
	vars := map[string]string{
		"{{filial}}":         sanitizeSegment(g.Filial),
		"{{ano}}":            sanitizeSegment(ano),
		"{{mes}}":            sanitizeSegment(mes),
		"{{ano_vencimento}}": sanitizeSegment(anoVenc),
		"{{mes_vencimento}}": sanitizeSegment(mesVenc),
		"{{tipo}}":           sanitizeSegment(tipo),
		"{{tipo_destino}}":   sanitizeSegment(TipoDestino(tipo)),
		"{{tipo_arquivo}}":   sanitizeSegment(TipoArquivo(tipo)),
		"{{uf}}":             sanitizeSegment(strings.ToUpper(strings.TrimSpace(g.UF))),
		"{{cnpj}}":           sanitizeSegment(g.CNPJ),
		"{{ie}}":             sanitizeSegment(g.IE),
	}

	dir = applyVars(dirTpl, vars)
	fileName = sanitizeSegment(applyVars(fileTpl, vars))
	if !strings.HasSuffix(strings.ToLower(fileName), ".pdf") {
		fileName += ".pdf"
	}

	dir = filepath.Clean(dir)
	fullPath = filepath.Join(dir, fileName)
	return dir, fileName, fullPath, nil
}

// UniqueFilePath appends _1, _2, ... before the extension when fullPath already exists on disk.
func UniqueFilePath(fullPath string) string {
	if _, err := os.Stat(fullPath); err != nil {
		return fullPath
	}
	dir := filepath.Dir(fullPath)
	ext := filepath.Ext(fullPath)
	base := strings.TrimSuffix(filepath.Base(fullPath), ext)

	for i := 1; ; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}

// SplitDocList splits comma/semicolon/newline-separated invoice or freight numbers cleanly.
func SplitDocList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	replacer := strings.NewReplacer(";", ",", "\n", ",", "\r", ",", "\t", ",")
	parts := strings.Split(replacer.Replace(raw), ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func applyVars(tpl string, vars map[string]string) string {
	out := tpl
	for k, v := range vars {
		out = strings.ReplaceAll(out, k, v)
	}
	return out
}

func sanitizeSegment(s string) string {
	s = strings.TrimSpace(s)
	replacer := strings.NewReplacer(
		`<`, "_",
		`>`, "_",
		`:`, "_",
		`"`, "_",
		`/`, "_",
		`\`, "_",
		`|`, "_",
		`?`, "_",
		`*`, "_",
	)
	s = replacer.Replace(s)
	s = strings.ReplaceAll(s, "..", "_")
	return strings.TrimRight(s, " ")
}
