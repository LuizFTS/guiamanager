package store

import (
	"path/filepath"
	"testing"

	"github.com/LuizFTS/guiamanager/internal/model"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open test store: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestStoreMigrationsAndDefaults(t *testing.T) {
	s := openTestStore(t)

	settings, err := s.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if settings.MaxConcurrency != 2 || settings.PaymentCutoffHour != 9 || !settings.BrowserHeadless {
		t.Fatalf("unexpected default settings: %+v", settings)
	}

	portals, err := s.ListPortals()
	if err != nil {
		t.Fatalf("ListPortals: %v", err)
	}
	if len(portals) != 3 {
		t.Fatalf("expected 3 seeded MG portals, got %d", len(portals))
	}
}

func TestLojaAndGuiaLifecycle(t *testing.T) {
	s := openTestStore(t)

	loja, err := s.SaveLoja(model.LojaInput{
		Filial: "5",
		UF:     "mg",
		CNPJ:   "12.345.678/0001-90",
		IE:     "001.234.567-89",
		Active: true,
	})
	if err != nil {
		t.Fatalf("SaveLoja: %v", err)
	}
	if loja.Filial != "05" || loja.UF != "MG" || loja.CNPJ != "12345678000190" || loja.IE != "00123456789" {
		t.Fatalf("unexpected normalized loja: %+v", loja)
	}

	guia, err := s.CreateGuia(GuiaRecord{
		LojaID:        loja.ID,
		Periodo:       "2026-11",
		Vencimento:    "2026-12-09",
		Tipo:          "difal",
		ValorCentavos: 123456,
		FCPCentavos:   0,
		Notas:         []string{"100", "200"},
		Fretes:        []string{"300"},
	})
	if err != nil {
		t.Fatalf("CreateGuia: %v", err)
	}
	if guia.Tipo != "DIFAL" || guia.Filial != "05" || guia.UF != "MG" || len(guia.Notas) != 2 || len(guia.Fretes) != 1 {
		t.Fatalf("unexpected created guia: %+v", guia)
	}

	// Same loja+tipo in a different periodo must succeed.
	if _, err := s.CreateGuia(GuiaRecord{
		LojaID:        loja.ID,
		Periodo:       "2026-12",
		Vencimento:    "2027-01-09",
		Tipo:          "DIFAL",
		ValorCentavos: 50000,
	}); err != nil {
		t.Fatalf("CreateGuia different periodo should succeed: %v", err)
	}

	// Same loja+periodo+tipo must fail.
	if _, err := s.CreateGuia(GuiaRecord{
		LojaID:        loja.ID,
		Periodo:       "2026-11",
		Vencimento:    "2026-12-09",
		Tipo:          "DIFAL",
		ValorCentavos: 100,
	}); err == nil {
		t.Fatal("expected duplicate error for same loja/periodo/tipo")
	}

	// Update must also update notas and fretes.
	updated, err := s.UpdateGuia(GuiaRecord{
		ID:            guia.ID,
		LojaID:        loja.ID,
		Periodo:       "2026-11",
		Vencimento:    "2026-12-10",
		Tipo:          "DIFAL",
		ValorCentavos: 200000,
		Notas:         []string{"999"},
		Fretes:        []string{},
	})
	if err != nil {
		t.Fatalf("UpdateGuia: %v", err)
	}
	if updated.ValorCentavos != 200000 || len(updated.Notas) != 1 || updated.Notas[0] != "999" || len(updated.Fretes) != 0 {
		t.Fatalf("unexpected updated guia: %+v", updated)
	}

	// Deleting a loja with guias must be rejected.
	if err := s.DeleteLoja(loja.ID); err == nil {
		t.Fatal("expected delete loja with existing guias to fail")
	}

	// Record log and filter.
	if err := s.SetGuiaStatus(guia.ID, model.StatusSuccess, `C:\Guias\test.pdf`, "", nowUTC()); err != nil {
		t.Fatalf("SetGuiaStatus: %v", err)
	}
	if err := s.AddGenerationLog(model.GenerationLog{
		GuiaID:     guia.ID,
		StartedAt:  nowUTC(),
		FinishedAt: nowUTC(),
		DurationMS: 1200,
		Status:     string(model.StatusSuccess),
		PDFPath:    `C:\Guias\test.pdf`,
	}); err != nil {
		t.Fatalf("AddGenerationLog: %v", err)
	}

	logs, err := s.ListLogs(model.LogFilter{GuiaID: guia.ID})
	if err != nil || len(logs) != 1 {
		t.Fatalf("expected 1 log, got %d (err=%v)", len(logs), err)
	}

	filtered, err := s.ListGuias(model.GuiaFilter{UF: "MG", Status: "success"})
	if err != nil || len(filtered) != 1 {
		t.Fatalf("expected 1 filtered guia, got %d (err=%v)", len(filtered), err)
	}
}
