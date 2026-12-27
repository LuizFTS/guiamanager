package rules

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseMoney converts BRL ("1.234,56"), US ("1,234.56" / "1234.56"), or empty strings
// into integer centavos without floating-point rounding drift.
func ParseMoney(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "R$")
	s = strings.TrimPrefix(s, "r$")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\u00a0", "")
	if s == "" {
		return 0, nil
	}
	if strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("valor não pode ser negativo: %q", raw)
	}
	s = strings.TrimPrefix(s, "+")

	// Determine decimal separator based on the last occurrence of ',' or '.'.
	lastComma := strings.LastIndexByte(s, ',')
	lastDot := strings.LastIndexByte(s, '.')

	var intPart, fracPart string
	switch {
	case lastComma >= 0 && lastDot >= 0:
		if lastComma > lastDot {
			// BRL: 1.234,56
			intPart = strings.ReplaceAll(s[:lastComma], ".", "")
			fracPart = s[lastComma+1:]
		} else {
			// US: 1,234.56
			intPart = strings.ReplaceAll(s[:lastDot], ",", "")
			fracPart = s[lastDot+1:]
		}
	case lastComma >= 0:
		// Only comma present: treat as decimal separator (e.g. 1234,56 or 12,5).
		intPart = strings.ReplaceAll(s[:lastComma], ",", "")
		fracPart = s[lastComma+1:]
	case lastDot >= 0:
		// Only dot present: if multiple dots exist, treat all as thousands separators.
		if strings.Count(s, ".") > 1 {
			intPart = strings.ReplaceAll(s, ".", "")
		} else {
			after := s[lastDot+1:]
			// Treat single dot with exactly 3 digits after it as a thousands separator (e.g. "1.000");
			// otherwise treat it as a decimal separator so values like "1234.5000000000002" fail validation
			// cleanly instead of being multiplied by 10^13.
			if len(after) == 3 {
				intPart = strings.ReplaceAll(s, ".", "")
			} else {
				intPart = s[:lastDot]
				fracPart = after
			}
		}
	default:
		intPart = s
	}

	if intPart == "" {
		intPart = "0"
	}
	if !isAllDigits(intPart) || !isAllDigits(fracPart) {
		return 0, fmt.Errorf("valor monetário inválido: %q", raw)
	}

	if len(fracPart) > 2 {
		return 0, fmt.Errorf("valor deve ter no máximo 2 casas decimais: %q", raw)
	}
	for len(fracPart) < 2 {
		fracPart += "0"
	}

	reais, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor fora do limite: %q", raw)
	}
	cents, err := strconv.ParseInt(fracPart, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("centavos inválidos: %q", raw)
	}
	return reais*100 + cents, nil
}

// FormatMoneyPlain formats centavos as "1234,56" for SEFAZ portal inputs.
func FormatMoneyPlain(centavos int64) string {
	sign := ""
	if centavos < 0 {
		sign = "-"
		centavos = -centavos
	}
	return fmt.Sprintf("%s%d,%02d", sign, centavos/100, centavos%100)
}

// FormatMoneyBRL formats centavos as "R$ 1.234,56" for UI display.
func FormatMoneyBRL(centavos int64) string {
	sign := ""
	if centavos < 0 {
		sign = "-"
		centavos = -centavos
	}
	reais := strconv.FormatInt(centavos/100, 10)
	var grouped strings.Builder
	for i, r := range reais {
		if i > 0 && (len(reais)-i)%3 == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteRune(r)
	}
	return fmt.Sprintf("%sR$ %s,%02d", sign, grouped.String(), centavos%100)
}

func isAllDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
