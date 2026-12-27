package main

import (
	"database/sql"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/LuizFTS/guiamanager/internal/model"
	"github.com/LuizFTS/guiamanager/internal/store"
)

type importSummary struct {
	PortalsInserted int
	PortalsUpdated  int
	LojasInserted   int
	LojasUpdated    int
	Warnings        []string
}

func main() {
	fromPath := flag.String("from", "", "Path to legacy Python app_database.db (required)")
	toPath := flag.String("to", "", "Path to new guiamanager.db (default: %APPDATA%\\GuiaManager\\guiamanager.db)")
	dryRun := flag.Bool("dry-run", false, "Validate and report without writing to the target database")
	flag.Parse()

	if strings.TrimSpace(*fromPath) == "" {
		fmt.Fprintln(os.Stderr, "Uso: import-legacy --from <legacy_app_database.db> [--to <guiamanager.db>] [--dry-run]")
		os.Exit(1)
	}

	summary, err := runImport(*fromPath, *toPath, *dryRun, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro na importação: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nResumo:\n")
	fmt.Printf("  Portais: %d inserido(s), %d atualizado(s)\n", summary.PortalsInserted, summary.PortalsUpdated)
	fmt.Printf("  Lojas:   %d inserida(s), %d atualizada(s)\n", summary.LojasInserted, summary.LojasUpdated)
	if len(summary.Warnings) > 0 {
		fmt.Printf("  Avisos (%d):\n", len(summary.Warnings))
		for _, w := range summary.Warnings {
			fmt.Printf("    - %s\n", w)
		}
	}
	if *dryRun {
		fmt.Println("\n(dry-run: nenhuma alteração foi gravada no banco destino)")
	}
}

func runImport(fromPath, toPath string, dryRun bool, out io.Writer) (importSummary, error) {
	var summary importSummary

	absFrom, err := filepath.Abs(fromPath)
	if err != nil {
		return summary, fmt.Errorf("resolve legacy path: %w", err)
	}
	if _, err := os.Stat(absFrom); err != nil {
		return summary, fmt.Errorf("arquivo legado não encontrado %q: %w", absFrom, err)
	}

	legacyDB, err := sql.Open("sqlite", "file:"+filepath.ToSlash(absFrom)+"?mode=ro")
	if err != nil {
		return summary, fmt.Errorf("open legacy db: %w", err)
	}
	defer legacyDB.Close()

	portals, portalWarnings, err := readLegacySites(legacyDB)
	if err != nil {
		return summary, err
	}
	summary.Warnings = append(summary.Warnings, portalWarnings...)

	lojas, lojaWarnings, err := readLegacyLojas(legacyDB)
	if err != nil {
		return summary, err
	}
	summary.Warnings = append(summary.Warnings, lojaWarnings...)

	fmt.Fprintf(out, "Encontrados no banco legado: %d portal(is), %d loja(s).\n", len(portals), len(lojas))

	if dryRun {
		summary.PortalsInserted = len(portals)
		summary.LojasInserted = len(lojas)
		return summary, nil
	}

	targetStore, err := store.Open(toPath)
	if err != nil {
		return summary, fmt.Errorf("open target store: %w", err)
	}
	defer targetStore.Close()
	fmt.Fprintf(out, "Banco destino: %s\n", targetStore.Path())

	for _, p := range portals {
		inserted, err := targetStore.UpsertPortal(p)
		if err != nil {
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("portal %s/%s ignorado: %v", p.UF, p.TipoGuia, err))
			continue
		}
		if inserted {
			summary.PortalsInserted++
		} else {
			summary.PortalsUpdated++
		}
	}

	for _, l := range lojas {
		inserted, err := targetStore.UpsertLojaByFilial(l)
		if err != nil {
			summary.Warnings = append(summary.Warnings, fmt.Sprintf("loja %s ignorada: %v", l.Filial, err))
			continue
		}
		if inserted {
			summary.LojasInserted++
		} else {
			summary.LojasUpdated++
		}
	}

	return summary, nil
}

func tableExists(db *sql.DB, name string) (bool, error) {
	var found string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND LOWER(name)=LOWER(?) LIMIT 1`, name).Scan(&found)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return found != "", nil
}

func readLegacySites(db *sql.DB) ([]model.PortalConfigInput, []string, error) {
	ok, err := tableExists(db, "Sites")
	if err != nil {
		return nil, nil, fmt.Errorf("check Sites table: %w", err)
	}
	if !ok {
		return nil, []string{"tabela Sites não encontrada no banco legado"}, nil
	}

	rows, err := db.Query(`SELECT Uf, Icms, Difal, St, Icau, Fot, Ican FROM Sites`)
	if err != nil {
		return nil, nil, fmt.Errorf("query Sites: %w", err)
	}
	defer rows.Close()

	var portals []model.PortalConfigInput
	var warnings []string
	for rows.Next() {
		var uf, icms, difal, st, icau, fot, ican sql.NullString
		if err := rows.Scan(&uf, &icms, &difal, &st, &icau, &fot, &ican); err != nil {
			return nil, nil, fmt.Errorf("scan Sites: %w", err)
		}
		normUF := strings.ToUpper(strings.TrimSpace(uf.String))
		if len(normUF) != 2 {
			warnings = append(warnings, fmt.Sprintf("UF inválida na tabela Sites: %q", uf.String))
			continue
		}

		entries := []struct {
			tipo string
			url  sql.NullString
		}{
			{model.TipoICMS, icms},
			{model.TipoDIFAL, difal},
			{model.TipoST, st},
			{model.TipoICAU, icau},
			{model.TipoFOT, fot},
			{model.TipoICAN, ican},
		}
		for _, e := range entries {
			u := strings.TrimSpace(e.url.String)
			if u == "" {
				continue
			}
			portals = append(portals, model.PortalConfigInput{
				UF:         normUF,
				TipoGuia:   e.tipo,
				URL:        u,
				ConfigJSON: "{}",
				Active:     true,
			})
		}
	}
	return portals, warnings, rows.Err()
}

func readLegacyLojas(db *sql.DB) ([]model.LojaInput, []string, error) {
	ok, err := tableExists(db, "Lojas")
	if err != nil {
		return nil, nil, fmt.Errorf("check Lojas table: %w", err)
	}
	if !ok {
		return nil, []string{"tabela Lojas não encontrada no banco legado"}, nil
	}

	rows, err := db.Query(`SELECT Filial, Uf, Cnpj, Ie FROM Lojas`)
	if err != nil {
		return nil, nil, fmt.Errorf("query Lojas: %w", err)
	}
	defer rows.Close()

	var lojas []model.LojaInput
	var warnings []string
	for rows.Next() {
		var filial, uf, cnpj, ie sql.NullString
		if err := rows.Scan(&filial, &uf, &cnpj, &ie); err != nil {
			return nil, nil, fmt.Errorf("scan Lojas: %w", err)
		}
		if strings.TrimSpace(filial.String) == "" {
			warnings = append(warnings, "registro de loja sem filial ignorado")
			continue
		}
		lojas = append(lojas, model.LojaInput{
			Filial:     filial.String,
			UF:         uf.String,
			CNPJ:       cnpj.String,
			IE:         ie.String,
			ExtraJSON:  "{}",
			Active:     true,
		})
	}
	return lojas, warnings, rows.Err()
}
