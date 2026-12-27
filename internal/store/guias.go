package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/LuizFTS/guiamanager/internal/model"
)

const guiaSelectColumns = `
	g.id, g.loja_id, l.filial, l.uf, l.cnpj, l.ie,
	g.periodo, g.vencimento, g.tipo, g.valor_centavos, g.fcp_centavos,
	g.notas_json, g.fretes_json, g.status, g.pdf_path, g.last_error,
	g.generated_at, g.created_at, g.updated_at
`

// GuiaRecord holds normalized persistence fields for creating/updating a Guia.
type GuiaRecord struct {
	ID            int64
	LojaID        int64
	Periodo       string // YYYY-MM
	Vencimento    string // YYYY-MM-DD
	Tipo          string
	ValorCentavos int64
	FCPCentavos   int64
	Notas         []string
	Fretes        []string
}

// ListGuias returns guias joined with branch metadata using a single SQL query.
func (s *Store) ListGuias(filter model.GuiaFilter) ([]model.Guia, error) {
	var where []string
	var args []any

	if uf := strings.ToUpper(strings.TrimSpace(filter.UF)); uf != "" {
		where = append(where, "l.uf = ?")
		args = append(args, uf)
	}
	if periodo := strings.TrimSpace(filter.Periodo); periodo != "" {
		where = append(where, "g.periodo = ?")
		args = append(args, periodo)
	}
	if tipo := strings.ToUpper(strings.TrimSpace(filter.Tipo)); tipo != "" {
		where = append(where, "g.tipo = ?")
		args = append(args, tipo)
	}
	if status := strings.ToLower(strings.TrimSpace(filter.Status)); status != "" {
		where = append(where, "g.status = ?")
		args = append(args, status)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		where = append(where, "(LOWER(l.filial) LIKE ? OR LOWER(l.cnpj) LIKE ? OR LOWER(l.ie) LIKE ? OR LOWER(g.tipo) LIKE ? OR LOWER(l.uf) LIKE ?)")
		args = append(args, pattern, pattern, pattern, pattern, pattern)
	}

	query := `SELECT ` + guiaSelectColumns + ` FROM guias g JOIN lojas l ON l.id = g.loja_id`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += ` ORDER BY g.periodo DESC, CAST(l.filial AS INTEGER), l.filial, g.tipo`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list guias: %w", err)
	}
	defer rows.Close()

	guias := make([]model.Guia, 0)
	for rows.Next() {
		g, err := scanGuia(rows)
		if err != nil {
			return nil, fmt.Errorf("scan guia: %w", err)
		}
		guias = append(guias, g)
	}
	return guias, rows.Err()
}

// GetGuiaByID returns a single joined Guia by ID.
func (s *Store) GetGuiaByID(id int64) (model.Guia, error) {
	row := s.db.QueryRow(`
		SELECT `+guiaSelectColumns+`
		FROM guias g
		JOIN lojas l ON l.id = g.loja_id
		WHERE g.id = ?
	`, id)
	g, err := scanGuia(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Guia{}, fmt.Errorf("guia id %d não encontrada", id)
	}
	if err != nil {
		return model.Guia{}, fmt.Errorf("get guia %d: %w", id, err)
	}
	return g, nil
}

// GetGuiasByIDs fetches guias in deterministic order matching the requested IDs (skipping missing ones).
func (s *Store) GetGuiasByIDs(ids []int64) ([]model.Guia, error) {
	if len(ids) == 0 {
		return []model.Guia{}, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	query := `SELECT ` + guiaSelectColumns + `
		FROM guias g
		JOIN lojas l ON l.id = g.loja_id
		WHERE g.id IN (` + strings.Join(placeholders, ",") + `)
		ORDER BY CAST(l.filial AS INTEGER), l.filial, g.periodo, g.tipo`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("get guias by ids: %w", err)
	}
	defer rows.Close()

	guias := make([]model.Guia, 0, len(ids))
	for rows.Next() {
		g, err := scanGuia(rows)
		if err != nil {
			return nil, fmt.Errorf("scan guia: %w", err)
		}
		guias = append(guias, g)
	}
	return guias, rows.Err()
}

// HasDuplicateGuia reports whether a guia already exists for (loja_id, periodo, tipo).
func (s *Store) HasDuplicateGuia(lojaID int64, periodo, tipo string, excludeID int64) (bool, error) {
	var count int
	err := s.db.QueryRow(`
		SELECT COUNT(1)
		FROM guias
		WHERE loja_id = ? AND periodo = ? AND tipo = ? AND id != ?
	`, lojaID, strings.TrimSpace(periodo), strings.ToUpper(strings.TrimSpace(tipo)), excludeID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check duplicate guia: %w", err)
	}
	return count > 0, nil
}

// CreateGuia inserts a new guia and returns the full joined record.
func (s *Store) CreateGuia(rec GuiaRecord) (model.Guia, error) {
	notasJSON, fretesJSON, err := marshalDocs(rec.Notas, rec.Fretes)
	if err != nil {
		return model.Guia{}, err
	}
	ts := nowUTC()
	tipo := strings.ToUpper(strings.TrimSpace(rec.Tipo))

	res, err := s.db.Exec(`
		INSERT INTO guias (
			loja_id, periodo, vencimento, tipo, valor_centavos, fcp_centavos,
			notas_json, fretes_json, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, rec.LojaID, rec.Periodo, rec.Vencimento, tipo, rec.ValorCentavos, rec.FCPCentavos,
		notasJSON, fretesJSON, string(model.StatusPending), ts, ts)
	if err != nil {
		if isUniqueViolation(err) {
			return model.Guia{}, fmt.Errorf("já existe uma guia %s para essa loja no período %s", tipo, rec.Periodo)
		}
		return model.Guia{}, fmt.Errorf("insert guia: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Guia{}, fmt.Errorf("last insert id guia: %w", err)
	}
	return s.GetGuiaByID(id)
}

// InsertGuiasBatch inserts multiple validated guias inside a single transaction, skipping duplicates.
func (s *Store) InsertGuiasBatch(records []GuiaRecord) (model.ImportCommitResult, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return model.ImportCommitResult{}, fmt.Errorf("begin import batch: %w", err)
	}
	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO guias (
			loja_id, periodo, vencimento, tipo, valor_centavos, fcp_centavos,
			notas_json, fretes_json, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		_ = tx.Rollback()
		return model.ImportCommitResult{}, fmt.Errorf("prepare import batch: %w", err)
	}
	defer stmt.Close()

	ts := nowUTC()
	var result model.ImportCommitResult
	for _, rec := range records {
		notasJSON, fretesJSON, err := marshalDocs(rec.Notas, rec.Fretes)
		if err != nil {
			_ = tx.Rollback()
			return model.ImportCommitResult{}, err
		}
		tipo := strings.ToUpper(strings.TrimSpace(rec.Tipo))
		res, err := stmt.Exec(
			rec.LojaID, rec.Periodo, rec.Vencimento, tipo,
			rec.ValorCentavos, rec.FCPCentavos, notasJSON, fretesJSON,
			string(model.StatusPending), ts, ts,
		)
		if err != nil {
			_ = tx.Rollback()
			return model.ImportCommitResult{}, fmt.Errorf("insert batch guia: %w", err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			_ = tx.Rollback()
			return model.ImportCommitResult{}, fmt.Errorf("rows affected batch guia: %w", err)
		}
		if affected > 0 {
			result.Inserted++
		} else {
			result.Skipped++
		}
	}

	if err := tx.Commit(); err != nil {
		return model.ImportCommitResult{}, fmt.Errorf("commit import batch: %w", err)
	}
	return result, nil
}

// UpdateGuia updates all editable fields (including notas & fretes) of an existing guia.
func (s *Store) UpdateGuia(rec GuiaRecord) (model.Guia, error) {
	notasJSON, fretesJSON, err := marshalDocs(rec.Notas, rec.Fretes)
	if err != nil {
		return model.Guia{}, err
	}
	ts := nowUTC()
	tipo := strings.ToUpper(strings.TrimSpace(rec.Tipo))

	res, err := s.db.Exec(`
		UPDATE guias
		SET loja_id = ?, periodo = ?, vencimento = ?, tipo = ?,
		    valor_centavos = ?, fcp_centavos = ?, notas_json = ?, fretes_json = ?,
		    updated_at = ?
		WHERE id = ?
	`, rec.LojaID, rec.Periodo, rec.Vencimento, tipo,
		rec.ValorCentavos, rec.FCPCentavos, notasJSON, fretesJSON,
		ts, rec.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return model.Guia{}, fmt.Errorf("já existe outra guia %s para essa loja no período %s", tipo, rec.Periodo)
		}
		return model.Guia{}, fmt.Errorf("update guia %d: %w", rec.ID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return model.Guia{}, fmt.Errorf("rows affected update guia %d: %w", rec.ID, err)
	}
	if affected == 0 {
		return model.Guia{}, fmt.Errorf("guia id %d não encontrada", rec.ID)
	}
	return s.GetGuiaByID(rec.ID)
}

// SetGuiaStatus updates generation state, optional PDF path, error message, and generated timestamp.
func (s *Store) SetGuiaStatus(id int64, status model.GuiaStatus, pdfPath, lastErr string, generatedAt string) error {
	_, err := s.db.Exec(`
		UPDATE guias
		SET status = ?, pdf_path = ?, last_error = ?, generated_at = ?, updated_at = ?
		WHERE id = ?
	`, string(status), pdfPath, lastErr, generatedAt, nowUTC(), id)
	if err != nil {
		return fmt.Errorf("set guia %d status: %w", id, err)
	}
	return nil
}

// DeleteGuias removes the specified guias (cascading generation_logs).
func (s *Store) DeleteGuias(ids []int64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	res, err := s.db.Exec(`DELETE FROM guias WHERE id IN (`+strings.Join(placeholders, ",")+`)`, args...)
	if err != nil {
		return 0, fmt.Errorf("delete guias: %w", err)
	}
	return res.RowsAffected()
}

// ListDistinctPeriodos returns known YYYY-MM periods in descending order for filter dropdowns.
func (s *Store) ListDistinctPeriodos() ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT periodo FROM guias ORDER BY periodo DESC`)
	if err != nil {
		return nil, fmt.Errorf("list distinct periodos: %w", err)
	}
	defer rows.Close()

	periodos := make([]string, 0)
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("scan periodo: %w", err)
		}
		periodos = append(periodos, p)
	}
	return periodos, rows.Err()
}

func marshalDocs(notas, fretes []string) (string, string, error) {
	if notas == nil {
		notas = []string{}
	}
	if fretes == nil {
		fretes = []string{}
	}
	nb, err := json.Marshal(notas)
	if err != nil {
		return "", "", fmt.Errorf("marshal notas: %w", err)
	}
	fb, err := json.Marshal(fretes)
	if err != nil {
		return "", "", fmt.Errorf("marshal fretes: %w", err)
	}
	return string(nb), string(fb), nil
}

func scanGuia(r rowScanner) (model.Guia, error) {
	var g model.Guia
	var notasJSON, fretesJSON, status string
	err := r.Scan(
		&g.ID, &g.LojaID, &g.Filial, &g.UF, &g.CNPJ, &g.IE,
		&g.Periodo, &g.Vencimento, &g.Tipo, &g.ValorCentavos, &g.FCPCentavos,
		&notasJSON, &fretesJSON, &status, &g.PDFPath, &g.LastError,
		&g.GeneratedAt, &g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		return model.Guia{}, err
	}
	g.Status = model.GuiaStatus(status)
	g.Notas = unmarshalStringSlice(notasJSON)
	g.Fretes = unmarshalStringSlice(fretesJSON)
	return g, nil
}

func unmarshalStringSlice(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}
