package main

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/LuizFTS/guiamanager/internal/store"
)

func createLegacyFixture(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	schema := `
		CREATE TABLE Sites (
			"Id" INTEGER PRIMARY KEY AUTOINCREMENT,
			"Uf" TEXT, "Icms" TEXT, "Difal" TEXT, "St" TEXT, "Icau" TEXT, "Fot" TEXT, "Ican" TEXT,
			"Created_At" TEXT DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE Lojas (
			"Id" INTEGER PRIMARY KEY AUTOINCREMENT,
			"Filial" TEXT NOT NULL, "Uf" TEXT NOT NULL, "Cnpj" TEXT UNIQUE NOT NULL, "Ie" TEXT UNIQUE NOT NULL,
			"Site_Id" INTEGER NOT NULL, "Created_At" TEXT DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO Sites (Uf, Icms, Difal, St, Icau, Fot, Ican)
		VALUES ('MG', 'https://example.mg/icms', 'https://example.mg/difal', '', '', '', '');
		INSERT INTO Lojas (Filial, Uf, Cnpj, Ie, Site_Id)
		VALUES ('7', 'mg', '12345678000190', '00123456789', 1);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
}

func TestRunImportDryRunAndReal(t *testing.T) {
	tmp := t.TempDir()
	legacyPath := filepath.Join(tmp, "legacy.db")
	targetPath := filepath.Join(tmp, "new.db")
	createLegacyFixture(t, legacyPath)

	var buf bytes.Buffer
	summary, err := runImport(legacyPath, targetPath, true, &buf)
	if err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if summary.PortalsInserted != 2 || summary.LojasInserted != 1 {
		t.Fatalf("unexpected dry-run summary: %+v", summary)
	}
	if _, err := os.Stat(targetPath); !os.IsNotExist(err) {
		t.Fatal("dry-run must not create target db")
	}

	buf.Reset()
	summary, err = runImport(legacyPath, targetPath, false, &buf)
	if err != nil {
		t.Fatalf("real import failed: %v", err)
	}
	if summary.PortalsUpdated != 2 || summary.LojasInserted != 1 {
		t.Fatalf("expected 2 seeded MG portals updated and 1 loja inserted, got %+v", summary)
	}

	s, err := store.Open(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	lojas, err := s.ListLojas()
	if err != nil || len(lojas) != 1 || lojas[0].Filial != "07" || lojas[0].UF != "MG" {
		t.Fatalf("unexpected imported lojas: %+v (err=%v)", lojas, err)
	}
	portal, err := s.GetPortal("MG", "ICMS")
	if err != nil || portal.URL != "https://example.mg/icms" || portal.ConfigJSON == "{}" {
		t.Fatalf("expected URL updated while preserving seeded MG configJson, got %+v (err=%v)", portal, err)
	}
}
