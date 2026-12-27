package rules

import (
	"fmt"
	"strings"
)

var tipoDescricao = map[string]string{
	"DIFAL": "diferencial de aliquotas",
	"ST":    "substituicao tributaria",
	"ICMS":  "ICMS apurado",
	"ICAU":  "ICMS dos fretes autonomos apurado",
	"ICAN":  "ICMS antecipado apurado",
	"FOT":   "FOT apurado",
}

var tipoArtigo = map[string]string{
	"DIFAL": "ao",
	"ST":    "a",
	"ICMS":  "ao",
	"ICAU":  "ao",
	"ICAN":  "ao",
	"FOT":   "ao",
}

// ObservationText builds the standardized Portuguese complementary information text
// (without accents) required by SEFAZ portals.
func ObservationText(tipo, periodo, uf string, notas, fretes []string) (string, error) {
	t := strings.ToUpper(strings.TrimSpace(tipo))
	u := strings.ToUpper(strings.TrimSpace(uf))
	p := FormatPeriodoBR(periodo)

	desc, ok := tipoDescricao[t]
	if !ok {
		return "", fmt.Errorf("tipo de guia inválido para observação: %q", tipo)
	}

	if u == "BA" && (t == "DIFAL" || t == "ST") {
		return fmt.Sprintf("Referente %s %s do periodo %s.", tipoArtigo[t], desc, p), nil
	}
	if t == "ICMS" || t == "ICAU" || t == "ICAN" || t == "FOT" {
		return fmt.Sprintf("Referente %s %s no periodo %s.", tipoArtigo[t], desc, p), nil
	}

	cleanNotas := cleanStrings(notas)
	cleanFretes := cleanStrings(fretes)

	var partes []string
	if len(cleanNotas) > 0 {
		prefixo := "nota fiscal"
		if len(cleanNotas) > 1 {
			prefixo = "notas fiscais"
		}
		partes = append(partes, fmt.Sprintf("%s %s", prefixo, strings.Join(cleanNotas, ", ")))
	}
	if len(cleanFretes) > 0 {
		prefixo := "conhecimento de transporte"
		if len(cleanFretes) > 1 {
			prefixo = "conhecimentos de transporte"
		}
		partes = append(partes, fmt.Sprintf("%s %s", prefixo, strings.Join(cleanFretes, ", ")))
	}

	if len(partes) == 0 {
		return "", fmt.Errorf("nenhuma nota ou frete informado para observação de %s", t)
	}

	textoPartes := partes[0]
	if len(partes) == 2 {
		textoPartes = partes[0] + " e " + partes[1]
	}

	return fmt.Sprintf("Referente %s %s %s %s do periodo %s.",
		tipoArtigo[t], desc, artigoParaParte(partes[0]), textoPartes, p), nil
}

func artigoParaParte(parte string) string {
	switch {
	case strings.HasPrefix(parte, "notas fiscais"):
		return "das"
	case strings.HasPrefix(parte, "nota fiscal"):
		return "da"
	case strings.HasPrefix(parte, "conhecimentos de transporte"):
		return "dos"
	default:
		return "do"
	}
}

func cleanStrings(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
