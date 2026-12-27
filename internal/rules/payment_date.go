package rules

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

var mesesPT = [...]string{
	"",
	"Janeiro",
	"Fevereiro",
	"Março",
	"Abril",
	"Maio",
	"Junho",
	"Julho",
	"Agosto",
	"Setembro",
	"Outubro",
	"Novembro",
	"Dezembro",
}

// NormalizePeriodo converts common period representations (YYYY-MM, MM/YYYY, MMYYYY,
// YYYY-MM-DD, DD/MM/YYYY, YYYY-MM-DD HH:MM:SS) into canonical "YYYY-MM".
func NormalizePeriodo(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("período é obrigatório")
	}

	// Strip time component if present (e.g. from Excel / Python datetime strings).
	if i := strings.IndexAny(s, " T"); i > 0 {
		s = s[:i]
	}

	layouts := []string{
		"2006-01",
		"01/2006",
		"012006",
		"2006-01-02",
		"02/01/2006",
		"2006/01/02",
		"2006/01",
		"01-2006",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01"), nil
		}
	}
	return "", fmt.Errorf("período inválido %q (use MM/AAAA ou AAAA-MM)", raw)
}

// NormalizeVencimento converts common date representations into canonical "YYYY-MM-DD".
func NormalizeVencimento(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("vencimento é obrigatório")
	}

	if i := strings.IndexAny(s, " T"); i > 0 {
		s = s[:i]
	}

	layouts := []string{
		"2006-01-02",
		"02/01/2006",
		"02012006",
		"2006/01/02",
		"02-01-2006",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02"), nil
		}
	}
	return "", fmt.Errorf("vencimento inválido %q (use DD/MM/AAAA ou AAAA-MM-DD)", raw)
}

// FormatPeriodoBR formats "YYYY-MM" as "MM/YYYY". Returns input unchanged if already unparsed.
func FormatPeriodoBR(periodo string) string {
	if t, err := time.Parse("2006-01", strings.TrimSpace(periodo)); err == nil {
		return t.Format("01/2006")
	}
	return strings.TrimSpace(periodo)
}

// FormatDateBR formats "YYYY-MM-DD" as "DD/MM/YYYY".
func FormatDateBR(dateStr string) string {
	if t, err := time.Parse("2006-01-02", strings.TrimSpace(dateStr)); err == nil {
		return t.Format("02/01/2006")
	}
	return strings.TrimSpace(dateStr)
}

// PeriodoMonthNamePT returns the capitalized Portuguese month name without OS locale calls.
func PeriodoMonthNamePT(periodo string) (string, error) {
	norm, err := NormalizePeriodo(periodo)
	if err != nil {
		return "", err
	}
	month, err := strconv.Atoi(norm[5:7])
	if err != nil || month < 1 || month > 12 {
		return "", fmt.Errorf("mês inválido em período %q", periodo)
	}
	return mesesPT[month], nil
}

// PeriodoParts returns (year, month2Digit) from a period string.
func PeriodoParts(periodo string) (year, month string, err error) {
	norm, err := NormalizePeriodo(periodo)
	if err != nil {
		return "", "", err
	}
	return norm[0:4], norm[5:7], nil
}

// PaymentDate returns the payment date in "DD/MM/YYYY".
// If due date is after today, returns due date.
// Otherwise, if now.Hour() >= cutoffHour, rolls forward to the next weekday (Mon-Fri).
func PaymentDate(vencimento string, now time.Time, cutoffHour int) (string, error) {
	norm, err := NormalizeVencimento(vencimento)
	if err != nil {
		return "", err
	}
	due, err := time.ParseInLocation("2006-01-02", norm, now.Location())
	if err != nil {
		return "", err
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if due.After(today) {
		return due.Format("02/01/2006"), nil
	}

	pay := today
	if now.Hour() >= cutoffHour {
		pay = pay.AddDate(0, 0, 1)
		for pay.Weekday() == time.Saturday || pay.Weekday() == time.Sunday {
			pay = pay.AddDate(0, 0, 1)
		}
	}
	return pay.Format("02/01/2006"), nil
}
