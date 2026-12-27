package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/LuizFTS/guiamanager/internal/model"
)

// ListPortals returns all portal configurations ordered by UF and tax type.
func (s *Store) ListPortals() ([]model.PortalConfig, error) {
	rows, err := s.db.Query(`
		SELECT id, uf, tipo_guia, url, config_json, active, updated_at
		FROM portal_configs
		ORDER BY uf, tipo_guia
	`)
	if err != nil {
		return nil, fmt.Errorf("list portals: %w", err)
	}
	defer rows.Close()

	portals := make([]model.PortalConfig, 0)
	for rows.Next() {
		p, err := scanPortal(rows)
		if err != nil {
			return nil, fmt.Errorf("scan portal: %w", err)
		}
		portals = append(portals, p)
	}
	return portals, rows.Err()
}

// GetPortal loads a portal configuration by UF and tax type.
func (s *Store) GetPortal(uf, tipoGuia string) (model.PortalConfig, error) {
	row := s.db.QueryRow(`
		SELECT id, uf, tipo_guia, url, config_json, active, updated_at
		FROM portal_configs
		WHERE uf = ? AND tipo_guia = ?
	`, strings.ToUpper(strings.TrimSpace(uf)), strings.ToUpper(strings.TrimSpace(tipoGuia)))
	p, err := scanPortal(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.PortalConfig{}, sql.ErrNoRows
	}
	if err != nil {
		return model.PortalConfig{}, fmt.Errorf("get portal %s/%s: %w", uf, tipoGuia, err)
	}
	return p, nil
}

// GetPortalByID loads a portal configuration by primary key.
func (s *Store) GetPortalByID(id int64) (model.PortalConfig, error) {
	row := s.db.QueryRow(`
		SELECT id, uf, tipo_guia, url, config_json, active, updated_at
		FROM portal_configs
		WHERE id = ?
	`, id)
	p, err := scanPortal(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.PortalConfig{}, fmt.Errorf("portal id %d não encontrado", id)
	}
	if err != nil {
		return model.PortalConfig{}, fmt.Errorf("get portal %d: %w", id, err)
	}
	return p, nil
}

// SavePortal creates or updates a portal configuration.
func (s *Store) SavePortal(input model.PortalConfigInput) (model.PortalConfig, error) {
	in, err := normalizeAndValidatePortal(input)
	if err != nil {
		return model.PortalConfig{}, err
	}
	ts := nowUTC()

	if in.ID == 0 {
		res, err := s.db.Exec(`
			INSERT INTO portal_configs (uf, tipo_guia, url, config_json, active, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)
		`, in.UF, in.TipoGuia, in.URL, in.ConfigJSON, boolToInt(in.Active), ts)
		if err != nil {
			if isUniqueViolation(err) {
				return model.PortalConfig{}, fmt.Errorf("já existe portal cadastrado para %s / %s", in.UF, in.TipoGuia)
			}
			return model.PortalConfig{}, fmt.Errorf("insert portal: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return model.PortalConfig{}, fmt.Errorf("last insert id portal: %w", err)
		}
		return s.GetPortalByID(id)
	}

	res, err := s.db.Exec(`
		UPDATE portal_configs
		SET uf = ?, tipo_guia = ?, url = ?, config_json = ?, active = ?, updated_at = ?
		WHERE id = ?
	`, in.UF, in.TipoGuia, in.URL, in.ConfigJSON, boolToInt(in.Active), ts, in.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return model.PortalConfig{}, fmt.Errorf("já existe outro portal cadastrado para %s / %s", in.UF, in.TipoGuia)
		}
		return model.PortalConfig{}, fmt.Errorf("update portal %d: %w", in.ID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return model.PortalConfig{}, fmt.Errorf("rows affected portal %d: %w", in.ID, err)
	}
	if affected == 0 {
		return model.PortalConfig{}, fmt.Errorf("portal id %d não encontrado", in.ID)
	}
	return s.GetPortalByID(in.ID)
}

// UpsertPortal inserts or updates a portal configuration by (uf, tipo_guia).
func (s *Store) UpsertPortal(input model.PortalConfigInput) (inserted bool, err error) {
	in, err := normalizeAndValidatePortal(input)
	if err != nil {
		return false, err
	}
	existing, err := s.GetPortal(in.UF, in.TipoGuia)
	if errors.Is(err, sql.ErrNoRows) {
		in.ID = 0
		if _, err := s.SavePortal(in); err != nil {
			return false, err
		}
		return true, nil
	}
	if err != nil {
		return false, err
	}

	// Preserve existing config_json if the caller passed an empty object and the DB already has custom config.
	if in.ConfigJSON == "{}" && existing.ConfigJSON != "" && existing.ConfigJSON != "{}" {
		in.ConfigJSON = existing.ConfigJSON
	}
	in.ID = existing.ID
	if _, err := s.SavePortal(in); err != nil {
		return false, err
	}
	return false, nil
}

// DeletePortal deletes a portal configuration by ID.
func (s *Store) DeletePortal(id int64) error {
	res, err := s.db.Exec(`DELETE FROM portal_configs WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete portal %d: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected delete portal %d: %w", id, err)
	}
	if affected == 0 {
		return fmt.Errorf("portal id %d não encontrado", id)
	}
	return nil
}

func normalizeAndValidatePortal(in model.PortalConfigInput) (model.PortalConfigInput, error) {
	in.UF = strings.ToUpper(strings.TrimSpace(in.UF))
	in.TipoGuia = strings.ToUpper(strings.TrimSpace(in.TipoGuia))
	in.URL = strings.TrimSpace(in.URL)
	in.ConfigJSON = strings.TrimSpace(in.ConfigJSON)
	if in.ConfigJSON == "" {
		in.ConfigJSON = "{}"
	}

	if len(in.UF) != 2 {
		return in, errors.New("UF deve ter exatamente 2 caracteres")
	}
	if in.TipoGuia == "" {
		return in, errors.New("tipo de guia é obrigatório")
	}
	if !json.Valid([]byte(in.ConfigJSON)) {
		return in, errors.New("Config JSON inválido")
	}
	return in, nil
}

func scanPortal(r rowScanner) (model.PortalConfig, error) {
	var p model.PortalConfig
	var active int
	err := r.Scan(&p.ID, &p.UF, &p.TipoGuia, &p.URL, &p.ConfigJSON, &active, &p.UpdatedAt)
	p.Active = active != 0
	return p, err
}
