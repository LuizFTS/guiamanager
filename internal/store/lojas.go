package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/LuizFTS/guiamanager/internal/model"
)

// ListLojas returns all branches ordered by numeric/lexical filial and UF.
func (s *Store) ListLojas() ([]model.Loja, error) {
	rows, err := s.db.Query(`
		SELECT id, filial, uf, cnpj, ie, municipio_codigo, extra_json, active, created_at, updated_at
		FROM lojas
		ORDER BY CAST(filial AS INTEGER), filial, uf
	`)
	if err != nil {
		return nil, fmt.Errorf("list lojas: %w", err)
	}
	defer rows.Close()

	lojas := make([]model.Loja, 0)
	for rows.Next() {
		l, err := scanLoja(rows)
		if err != nil {
			return nil, fmt.Errorf("scan loja: %w", err)
		}
		lojas = append(lojas, l)
	}
	return lojas, rows.Err()
}

// GetLojaByID loads a single branch by primary key.
func (s *Store) GetLojaByID(id int64) (model.Loja, error) {
	row := s.db.QueryRow(`
		SELECT id, filial, uf, cnpj, ie, municipio_codigo, extra_json, active, created_at, updated_at
		FROM lojas
		WHERE id = ?
	`, id)
	l, err := scanLoja(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Loja{}, fmt.Errorf("loja id %d não encontrada", id)
	}
	if err != nil {
		return model.Loja{}, fmt.Errorf("get loja %d: %w", id, err)
	}
	return l, nil
}

// GetLojaByFilial loads a branch by normalized filial code.
func (s *Store) GetLojaByFilial(filial string) (model.Loja, error) {
	norm := normalizeFilial(filial)
	row := s.db.QueryRow(`
		SELECT id, filial, uf, cnpj, ie, municipio_codigo, extra_json, active, created_at, updated_at
		FROM lojas
		WHERE filial = ?
	`, norm)
	l, err := scanLoja(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Loja{}, sql.ErrNoRows
	}
	if err != nil {
		return model.Loja{}, fmt.Errorf("get loja by filial %q: %w", norm, err)
	}
	return l, nil
}

// SaveLoja creates a new branch (when ID == 0) or updates an existing one.
func (s *Store) SaveLoja(input model.LojaInput) (model.Loja, error) {
	in, err := normalizeAndValidateLoja(input)
	if err != nil {
		return model.Loja{}, err
	}

	ts := nowUTC()
	if in.ID == 0 {
		res, err := s.db.Exec(`
			INSERT INTO lojas (filial, uf, cnpj, ie, municipio_codigo, extra_json, active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, in.Filial, in.UF, in.CNPJ, in.IE, in.MunicipioCodigo, in.ExtraJSON, boolToInt(in.Active), ts, ts)
		if err != nil {
			if isUniqueViolation(err) {
				return model.Loja{}, fmt.Errorf("já existe uma loja com a filial %s ou CNPJ %s", in.Filial, in.CNPJ)
			}
			return model.Loja{}, fmt.Errorf("insert loja: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return model.Loja{}, fmt.Errorf("last insert id loja: %w", err)
		}
		return s.GetLojaByID(id)
	}

	res, err := s.db.Exec(`
		UPDATE lojas
		SET filial = ?, uf = ?, cnpj = ?, ie = ?, municipio_codigo = ?, extra_json = ?, active = ?, updated_at = ?
		WHERE id = ?
	`, in.Filial, in.UF, in.CNPJ, in.IE, in.MunicipioCodigo, in.ExtraJSON, boolToInt(in.Active), ts, in.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return model.Loja{}, fmt.Errorf("já existe outra loja com a filial %s ou CNPJ %s", in.Filial, in.CNPJ)
		}
		return model.Loja{}, fmt.Errorf("update loja %d: %w", in.ID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return model.Loja{}, fmt.Errorf("rows affected loja %d: %w", in.ID, err)
	}
	if affected == 0 {
		return model.Loja{}, fmt.Errorf("loja id %d não encontrada", in.ID)
	}
	return s.GetLojaByID(in.ID)
}

// UpsertLojaByFilial inserts or updates a branch matched by filial (used by legacy importer).
func (s *Store) UpsertLojaByFilial(input model.LojaInput) (inserted bool, err error) {
	in, err := normalizeAndValidateLoja(input)
	if err != nil {
		return false, err
	}

	existing, err := s.GetLojaByFilial(in.Filial)
	if errors.Is(err, sql.ErrNoRows) {
		in.ID = 0
		if _, err := s.SaveLoja(in); err != nil {
			return false, err
		}
		return true, nil
	}
	if err != nil {
		return false, err
	}

	in.ID = existing.ID
	if _, err := s.SaveLoja(in); err != nil {
		return false, err
	}
	return false, nil
}

// DeleteLoja deletes a branch if it has no associated guias.
func (s *Store) DeleteLoja(id int64) error {
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM guias WHERE loja_id = ?`, id).Scan(&count); err != nil {
		return fmt.Errorf("check loja references: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("não é possível excluir a loja: existem %d guia(s) vinculadas", count)
	}

	res, err := s.db.Exec(`DELETE FROM lojas WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete loja %d: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected delete loja %d: %w", id, err)
	}
	if affected == 0 {
		return fmt.Errorf("loja id %d não encontrada", id)
	}
	return nil
}

func normalizeAndValidateLoja(in model.LojaInput) (model.LojaInput, error) {
	in.Filial = normalizeFilial(in.Filial)
	in.UF = strings.ToUpper(strings.TrimSpace(in.UF))
	in.CNPJ = digitsOnly(in.CNPJ)
	in.IE = digitsOnly(in.IE)
	in.MunicipioCodigo = strings.TrimSpace(in.MunicipioCodigo)
	in.ExtraJSON = strings.TrimSpace(in.ExtraJSON)
	if in.ExtraJSON == "" {
		in.ExtraJSON = "{}"
	}

	if in.Filial == "" {
		return in, errors.New("filial é obrigatória")
	}
	if len(in.UF) != 2 {
		return in, errors.New("UF deve ter exatamente 2 caracteres")
	}
	if len(in.CNPJ) != 14 {
		return in, errors.New("CNPJ deve ter exatamente 14 dígitos numéricos")
	}
	if len(in.IE) < 2 {
		return in, errors.New("Inscrição Estadual inválida")
	}
	if !json.Valid([]byte(in.ExtraJSON)) {
		return in, errors.New("Extra JSON inválido")
	}
	return in, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanLoja(r rowScanner) (model.Loja, error) {
	var l model.Loja
	var active int
	err := r.Scan(
		&l.ID, &l.Filial, &l.UF, &l.CNPJ, &l.IE,
		&l.MunicipioCodigo, &l.ExtraJSON, &active,
		&l.CreatedAt, &l.UpdatedAt,
	)
	l.Active = active != 0
	return l, err
}
