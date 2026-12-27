package store

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/LuizFTS/guiamanager/internal/model"
)

const (
	settingOutputDirTemplate  = "output_dir_template"
	settingOutputFileTemplate = "output_file_template"
	settingBrowserHeadless    = "browser_headless"
	settingBrowserPath        = "browser_path"
	settingMaxConcurrency     = "max_concurrency"
	settingJobTimeoutSeconds  = "job_timeout_seconds"
	settingPaymentCutoffHour  = "payment_cutoff_hour"
)

func (s *Store) seedDefaultSettings() error {
	defaults := model.DefaultSettings()
	pairs := settingsToPairs(defaults)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin seed settings: %w", err)
	}
	for k, v := range pairs {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO app_settings (key, value) VALUES (?, ?)`, k, v); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("seed setting %q: %w", k, err)
		}
	}
	return tx.Commit()
}

// GetSettings loads typed application settings, falling back to defaults for missing keys.
func (s *Store) GetSettings() (model.AppSettings, error) {
	out := model.DefaultSettings()

	rows, err := s.db.Query(`SELECT key, value FROM app_settings`)
	if err != nil {
		return out, fmt.Errorf("query app_settings: %w", err)
	}
	defer rows.Close()

	kv := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return out, fmt.Errorf("scan app_settings: %w", err)
		}
		kv[k] = v
	}
	if err := rows.Err(); err != nil {
		return out, err
	}

	if v, ok := kv[settingOutputDirTemplate]; ok && strings.TrimSpace(v) != "" {
		out.OutputDirTemplate = v
	}
	if v, ok := kv[settingOutputFileTemplate]; ok && strings.TrimSpace(v) != "" {
		out.OutputFileTemplate = v
	}
	if v, ok := kv[settingBrowserHeadless]; ok {
		if parsed, err := strconv.ParseBool(v); err == nil {
			out.BrowserHeadless = parsed
		}
	}
	if v, ok := kv[settingBrowserPath]; ok {
		out.BrowserPath = v
	}
	if v, ok := kv[settingMaxConcurrency]; ok {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 1 && parsed <= 8 {
			out.MaxConcurrency = parsed
		}
	}
	if v, ok := kv[settingJobTimeoutSeconds]; ok {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 30 && parsed <= 900 {
			out.JobTimeoutSeconds = parsed
		}
	}
	if v, ok := kv[settingPaymentCutoffHour]; ok {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 0 && parsed <= 23 {
			out.PaymentCutoffHour = parsed
		}
	}

	return out, nil
}

// SaveSettings validates and persists all application settings atomically.
func (s *Store) SaveSettings(in model.AppSettings) (model.AppSettings, error) {
	in.OutputDirTemplate = strings.TrimSpace(in.OutputDirTemplate)
	in.OutputFileTemplate = strings.TrimSpace(in.OutputFileTemplate)
	in.BrowserPath = strings.TrimSpace(in.BrowserPath)

	if in.OutputDirTemplate == "" {
		return model.AppSettings{}, fmt.Errorf("o template de pasta não pode ser vazio")
	}
	if in.OutputFileTemplate == "" {
		return model.AppSettings{}, fmt.Errorf("o template de nome de arquivo não pode ser vazio")
	}
	if in.MaxConcurrency < 1 || in.MaxConcurrency > 8 {
		return model.AppSettings{}, fmt.Errorf("concorrência deve estar entre 1 e 8")
	}
	if in.JobTimeoutSeconds < 30 || in.JobTimeoutSeconds > 900 {
		return model.AppSettings{}, fmt.Errorf("timeout por guia deve estar entre 30 e 900 segundos")
	}
	if in.PaymentCutoffHour < 0 || in.PaymentCutoffHour > 23 {
		return model.AppSettings{}, fmt.Errorf("hora de corte deve estar entre 0 e 23")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return model.AppSettings{}, fmt.Errorf("begin save settings: %w", err)
	}
	for k, v := range settingsToPairs(in) {
		if _, err := tx.Exec(`
			INSERT INTO app_settings (key, value) VALUES (?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value
		`, k, v); err != nil {
			_ = tx.Rollback()
			return model.AppSettings{}, fmt.Errorf("upsert setting %q: %w", k, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return model.AppSettings{}, fmt.Errorf("commit save settings: %w", err)
	}
	return s.GetSettings()
}

func settingsToPairs(s model.AppSettings) map[string]string {
	return map[string]string{
		settingOutputDirTemplate:  s.OutputDirTemplate,
		settingOutputFileTemplate: s.OutputFileTemplate,
		settingBrowserHeadless:    strconv.FormatBool(s.BrowserHeadless),
		settingBrowserPath:        s.BrowserPath,
		settingMaxConcurrency:     strconv.Itoa(s.MaxConcurrency),
		settingJobTimeoutSeconds:  strconv.Itoa(s.JobTimeoutSeconds),
		settingPaymentCutoffHour:  strconv.Itoa(s.PaymentCutoffHour),
	}
}
