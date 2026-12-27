package store

import (
	"fmt"
	"strings"

	"github.com/LuizFTS/guiamanager/internal/model"
)

// AddGenerationLog records a generation attempt in generation_logs.
func (s *Store) AddGenerationLog(entry model.GenerationLog) error {
	_, err := s.db.Exec(`
		INSERT INTO generation_logs (
			guia_id, started_at, finished_at, duration_ms, status, pdf_path, error_message
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`, entry.GuiaID, entry.StartedAt, entry.FinishedAt, entry.DurationMS,
		entry.Status, entry.PDFPath, entry.ErrorMessage)
	if err != nil {
		return fmt.Errorf("insert generation log: %w", err)
	}
	return nil
}

// ListLogs returns execution logs joined with branch and guia metadata, newest first.
func (s *Store) ListLogs(filter model.LogFilter) ([]model.GenerationLog, error) {
	var where []string
	var args []any

	if filter.GuiaID > 0 {
		where = append(where, "gl.guia_id = ?")
		args = append(args, filter.GuiaID)
	}
	if status := strings.ToLower(strings.TrimSpace(filter.Status)); status != "" {
		where = append(where, "gl.status = ?")
		args = append(args, status)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		where = append(where, "(LOWER(l.filial) LIKE ? OR LOWER(l.uf) LIKE ? OR LOWER(g.tipo) LIKE ? OR LOWER(gl.error_message) LIKE ? OR LOWER(gl.pdf_path) LIKE ?)")
		args = append(args, pattern, pattern, pattern, pattern, pattern)
	}

	limit := filter.Limit
	if limit <= 0 || limit > 1000 {
		limit = 200
	}

	query := `
		SELECT gl.id, gl.guia_id, l.filial, l.uf, g.tipo, g.periodo,
		       gl.started_at, gl.finished_at, gl.duration_ms, gl.status,
		       gl.pdf_path, gl.error_message
		FROM generation_logs gl
		JOIN guias g ON g.id = gl.guia_id
		JOIN lojas l ON l.id = g.loja_id
	`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY gl.id DESC LIMIT ?"
	args = append(args, limit)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list generation logs: %w", err)
	}
	defer rows.Close()

	logs := make([]model.GenerationLog, 0)
	for rows.Next() {
		var item model.GenerationLog
		if err := rows.Scan(
			&item.ID, &item.GuiaID, &item.Filial, &item.UF, &item.Tipo, &item.Periodo,
			&item.StartedAt, &item.FinishedAt, &item.DurationMS, &item.Status,
			&item.PDFPath, &item.ErrorMessage,
		); err != nil {
			return nil, fmt.Errorf("scan generation log: %w", err)
		}
		logs = append(logs, item)
	}
	return logs, rows.Err()
}
