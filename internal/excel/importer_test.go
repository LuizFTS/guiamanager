package excel

import (
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/LuizFTS/guiamanager/internal/model"
	"github.com/LuizFTS/guiamanager/internal/store"
)

func TestPreviewValidDuplicateAndErrorRows(t *testing.T) {
	tmp := t.TempDir()
	st, err := store.Open(filepath.Join(tmp, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	loja, err := st.SaveLoja(model.LojaInput{
		Filial: "05",
		UF:     "MG",
		CNPJ:   "12345678000190",
		IE:     "00123456789",
		Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := st.CreateGuia(store.GuiaRecord{
		LojaID:        loja.ID,
		Periodo:       "2026-10",
		Vencimento:    "2026-11-09",
		Tipo:          "ICMS",
		ValorCentavos: 50000,
	}); err != nil {
		t.Fatal(err)
	}

	xlsxPath := filepath.Join(tmp, "guias.xlsx")
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	rows := [][]any{
		{"FILIAL", "TIPO", "PERÍODO", "VENCIMENTO", "VALOR", "FCP", "NOTAS", "FRETES"},
		// Valid DIFAL with Excel float noise and multiple notas
		{5, "DIFAL", "11/2026", "09/12/2026", 1234.5000000000002, "", "100, 200", "300"},
		// Duplicate of existing DB row
		{"05", "ICMS", "2026-10", "2026-11-09", "500,00", "0", "", ""},
		// Duplicate inside the same file
		{"05", "DIFAL", "2026-11", "09/12/2026", "999,99", "", "101", ""},
		// Error: unknown branch & invalid value
		{"99", "ST", "11/2026", "09/12/2026", "-10", "", "", ""},
	}
	for i, r := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow(sheet, cell, &r); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.SaveAs(xlsxPath); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	preview, err := Preview(xlsxPath, st)
	if err != nil {
		t.Fatalf("Preview failed: %v", err)
	}
	if preview.TotalRows != 4 || preview.ValidCount != 1 || preview.DuplicateCount != 2 || preview.ErrorCount != 1 {
		t.Fatalf("unexpected preview counts: %+v", preview)
	}

	first := preview.Rows[0]
	if first.Status != model.ImportValid || first.ValorCentavos != 123450 || len(first.Notas) != 2 || len(first.Fretes) != 1 {
		t.Fatalf("unexpected first parsed row: %+v", first)
	}
}
