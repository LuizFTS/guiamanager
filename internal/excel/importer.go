package excel

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/xuri/excelize/v2"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"github.com/LuizFTS/guiamanager/internal/model"
	"github.com/LuizFTS/guiamanager/internal/rules"
	"github.com/LuizFTS/guiamanager/internal/store"
)

var validTipos = map[string]bool{
	model.TipoICMS:  true,
	model.TipoDIFAL: true,
	model.TipoST:    true,
	model.TipoICAN:  true,
	model.TipoICAU:  true,
	model.TipoFOT:   true,
}

// Preview reads an .xlsx/.xls-compatible workbook and validates every row against
// registered branches and existing guias without mutating the database.
func Preview(filePath string, st *store.Store) (model.ImportPreview, error) {
	preview := model.ImportPreview{
		FilePath: filePath,
		Rows:     make([]model.ImportPreviewRow, 0),
	}

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return preview, fmt.Errorf("não foi possível abrir a planilha: %w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return preview, fmt.Errorf("a planilha não possui abas")
	}
	sheet := sheets[0]

	rows, err := f.GetRows(sheet, excelize.Options{RawCellValue: true})
	if err != nil {
		return preview, fmt.Errorf("erro ao ler linhas da aba %q: %w", sheet, err)
	}
	if len(rows) < 2 {
		return preview, fmt.Errorf("a planilha precisa ter cabeçalho e pelo menos uma linha de dados")
	}

	colIndex := buildHeaderIndex(rows[0])
	required := []string{"FILIAL", "TIPO", "PERIODO", "VENCIMENTO", "VALOR"}
	var missing []string
	for _, col := range required {
		if _, ok := colIndex[col]; !ok {
			missing = append(missing, col)
		}
	}
	if len(missing) > 0 {
		return preview, fmt.Errorf("colunas obrigatórias ausentes: %s", strings.Join(missing, ", "))
	}

	lojas, err := st.ListLojas()
	if err != nil {
		return preview, fmt.Errorf("erro ao carregar lojas: %w", err)
	}
	lojaByFilial := make(map[string]model.Loja, len(lojas))
	for _, l := range lojas {
		lojaByFilial[l.Filial] = l
	}

	seenInFile := make(map[string]bool)

	for i := 1; i < len(rows); i++ {
		raw := rows[i]
		if isEmptyRow(raw) {
			continue
		}

		item := model.ImportPreviewRow{
			RowNumber: i + 1,
			Status:    model.ImportValid,
			Notas:     []string{},
			Fretes:    []string{},
		}

		var errs []string
		filialRaw := cellAt(raw, colIndex, "FILIAL")
		filial := normalizeFilial(filialRaw)
		item.Filial = filial

		loja, foundLoja := lojaByFilial[filial]
		if filial == "" {
			errs = append(errs, "filial vazia")
		} else if !foundLoja {
			errs = append(errs, fmt.Sprintf("filial %s não cadastrada em Configurações > Lojas", filial))
		} else {
			item.LojaID = loja.ID
			item.UF = loja.UF
		}

		tipo := strings.ToUpper(strings.TrimSpace(cellAt(raw, colIndex, "TIPO")))
		item.Tipo = tipo
		if !validTipos[tipo] {
			errs = append(errs, fmt.Sprintf("tipo inválido %q", tipo))
		}

		periodo, perr := parseExcelPeriodo(cellAt(raw, colIndex, "PERIODO"))
		if perr != nil {
			errs = append(errs, perr.Error())
		} else {
			item.Periodo = periodo
		}

		vencimento, verr := parseExcelDate(cellAt(raw, colIndex, "VENCIMENTO"))
		if verr != nil {
			errs = append(errs, verr.Error())
		} else {
			item.Vencimento = vencimento
		}

		valor, merr := parseExcelMoney(cellAt(raw, colIndex, "VALOR"))
		if merr != nil {
			errs = append(errs, "valor: "+merr.Error())
		} else if valor <= 0 {
			errs = append(errs, "valor deve ser maior que zero")
		} else {
			item.ValorCentavos = valor
		}

		fcpRaw := cellAt(raw, colIndex, "FCP")
		if strings.TrimSpace(fcpRaw) != "" {
			fcp, ferr := parseExcelMoney(fcpRaw)
			if ferr != nil {
				errs = append(errs, "FCP: "+ferr.Error())
			} else {
				item.FCPCentavos = fcp
			}
		}

		if tipo == model.TipoDIFAL || tipo == model.TipoST || tipo == model.TipoICAN {
			item.Notas = rules.SplitDocList(cellAt(raw, colIndex, "NOTAS"))
		}
		if tipo == model.TipoDIFAL || tipo == model.TipoST {
			item.Fretes = rules.SplitDocList(cellAt(raw, colIndex, "FRETES"))
		}

		if len(errs) > 0 {
			item.Status = model.ImportError
			item.Error = strings.Join(errs, "; ")
			preview.ErrorCount++
		} else {
			dupKey := fmt.Sprintf("%d|%s|%s", item.LojaID, item.Periodo, item.Tipo)
			dupInDB, err := st.HasDuplicateGuia(item.LojaID, item.Periodo, item.Tipo, 0)
			if err != nil {
				return preview, fmt.Errorf("erro ao verificar duplicidade: %w", err)
			}
			if dupInDB {
				item.Status = model.ImportDuplicate
				item.Error = "já cadastrada no banco para essa filial/período/tipo"
				preview.DuplicateCount++
			} else if seenInFile[dupKey] {
				item.Status = model.ImportDuplicate
				item.Error = "linha duplicada dentro da própria planilha"
				preview.DuplicateCount++
			} else {
				seenInFile[dupKey] = true
				preview.ValidCount++
			}
		}

		preview.TotalRows++
		preview.Rows = append(preview.Rows, item)
	}

	return preview, nil
}

func buildHeaderIndex(header []string) map[string]int {
	index := make(map[string]int, len(header))
	for i, h := range header {
		key := normalizeHeader(h)
		if key != "" {
			index[key] = i
		}
	}
	return index
}

func normalizeHeader(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	cleaned, _, err := transform.String(t, s)
	if err != nil {
		cleaned = s
	}
	return strings.ToUpper(strings.TrimSpace(cleaned))
}

func cellAt(row []string, colIndex map[string]int, col string) string {
	idx, ok := colIndex[col]
	if !ok || idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func isEmptyRow(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func normalizeFilial(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	// Excel sometimes formats integer branch numbers as "5.0".
	if strings.Contains(s, ".") {
		if v, err := strconv.ParseFloat(s, 64); err == nil && math.Trunc(v) == v && v >= 0 {
			s = strconv.FormatInt(int64(v), 10)
		}
	}
	allDigits := true
	for _, r := range s {
		if r < '0' || r > '9' {
			allDigits = false
			break
		}
	}
	if allDigits && len(s) == 1 {
		return "0" + s
	}
	return s
}

func parseExcelPeriodo(raw string) (string, error) {
	if t, ok := tryExcelSerialDate(raw); ok {
		return t.Format("2006-01"), nil
	}
	return rules.NormalizePeriodo(raw)
}

func parseExcelDate(raw string) (string, error) {
	if t, ok := tryExcelSerialDate(raw); ok {
		return t.Format("2006-01-02"), nil
	}
	return rules.NormalizeVencimento(raw)
}

func tryExcelSerialDate(raw string) (interface{ Format(string) string }, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.ContainsAny(s, "/-") {
		return nil, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 20000 || v > 80000 {
		return nil, false
	}
	t, err := excelize.ExcelDateToTime(v, false)
	if err != nil {
		return nil, false
	}
	return t, true
}

func parseExcelMoney(raw string) (int64, error) {
	cents, err := rules.ParseMoney(raw)
	if err == nil {
		return cents, nil
	}
	// Handle IEEE float noise from Excel XML (e.g. "123.45000000000002").
	s := strings.TrimSpace(raw)
	if !strings.Contains(s, ",") && strings.Count(s, ".") == 1 {
		if v, ferr := strconv.ParseFloat(s, 64); ferr == nil && v >= 0 {
			scaled := v * 100
			rounded := math.Round(scaled)
			if math.Abs(scaled-rounded) < 1e-5 {
				return int64(rounded), nil
			}
		}
	}
	return 0, err
}
