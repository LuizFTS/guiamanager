package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LuizFTS/guiamanager/internal/model"
)

func TestParseAndFormatMoney(t *testing.T) {
	cases := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{"", 0, false},
		{"0", 0, false},
		{"100", 10000, false},
		{"1234,56", 123456, false},
		{"1.234,56", 123456, false},
		{"R$ 12.345,67", 1234567, false},
		{"1234.56", 123456, false},
		{"1,234.56", 123456, false},
		{"10,5", 1050, false},
		{"-5,00", 0, true},
		{"10,123", 0, true},
		{"1234.5000000000002", 0, true},
		{"abc", 0, true},
	}

	for _, tc := range cases {
		got, err := ParseMoney(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseMoney(%q) err=%v, wantErr=%v", tc.in, err, tc.wantErr)
			continue
		}
		if !tc.wantErr && got != tc.want {
			t.Errorf("ParseMoney(%q)=%d, want %d", tc.in, got, tc.want)
		}
	}

	if got := FormatMoneyPlain(123456); got != "1234,56" {
		t.Errorf("FormatMoneyPlain(123456)=%q", got)
	}
	if got := FormatMoneyBRL(1234567); got != "R$ 12.345,67" {
		t.Errorf("FormatMoneyBRL(1234567)=%q", got)
	}
}

func TestObservationText(t *testing.T) {
	cases := []struct {
		name    string
		tipo    string
		periodo string
		uf      string
		notas   []string
		fretes  []string
		want    string
		wantErr bool
	}{
		{
			name:    "MG ICMS",
			tipo:    "ICMS",
			periodo: "2026-11",
			uf:      "MG",
			want:    "Referente ao ICMS apurado no periodo 11/2026.",
		},
		{
			name:    "MG DIFAL single nota",
			tipo:    "DIFAL",
			periodo: "2026-11",
			uf:      "MG",
			notas:   []string{"1234"},
			want:    "Referente ao diferencial de aliquotas da nota fiscal 1234 do periodo 11/2026.",
		},
		{
			name:    "MG ST notas and fretes",
			tipo:    "ST",
			periodo: "11/2026",
			uf:      "MG",
			notas:   []string{"10", "20"},
			fretes:  []string{"99"},
			want:    "Referente a substituicao tributaria das notas fiscais 10, 20 e conhecimento de transporte 99 do periodo 11/2026.",
		},
		{
			name:    "BA DIFAL special case",
			tipo:    "DIFAL",
			periodo: "2026-11",
			uf:      "BA",
			want:    "Referente ao diferencial de aliquotas do periodo 11/2026.",
		},
		{
			name:    "MG DIFAL missing docs",
			tipo:    "DIFAL",
			periodo: "2026-11",
			uf:      "MG",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ObservationText(tc.tipo, tc.periodo, tc.uf, tc.notas, tc.fretes)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v, wantErr=%v", err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.want {
				t.Fatalf("got=%q, want=%q", got, tc.want)
			}
		})
	}
}

func TestPaymentDateAndPeriodo(t *testing.T) {
	loc := time.FixedZone("BRT", -3*3600)

	// Future due date stays unchanged.
	got, err := PaymentDate("2026-12-20", time.Date(2026, 12, 10, 14, 0, 0, 0, loc), 9)
	if err != nil || got != "20/12/2026" {
		t.Fatalf("future due date: got=%q err=%v", got, err)
	}

	// Overdue on Friday before cutoff -> today.
	friBefore := time.Date(2026, 12, 11, 8, 59, 0, 0, loc)
	got, err = PaymentDate("2026-12-09", friBefore, 9)
	if err != nil || got != "11/12/2026" {
		t.Fatalf("friday before cutoff: got=%q err=%v", got, err)
	}

	// Overdue on Friday at/after cutoff -> Monday.
	friAfter := time.Date(2026, 12, 11, 9, 0, 0, 0, loc)
	got, err = PaymentDate("2026-12-09", friAfter, 9)
	if err != nil || got != "14/12/2026" {
		t.Fatalf("friday after cutoff: got=%q err=%v", got, err)
	}

	monthName, err := PeriodoMonthNamePT("2026-03")
	if err != nil || monthName != "Março" {
		t.Fatalf("month name: got=%q err=%v", monthName, err)
	}
}

func TestResolveOutputPathAndCollision(t *testing.T) {
	tmp := t.TempDir()
	g := model.Guia{
		Filial:     "05",
		UF:         "MG",
		CNPJ:       "12345678000190",
		IE:         "00123456789",
		Periodo:    "2026-11",
		Vencimento: "2026-12-09",
		Tipo:       "DIFAL",
	}

	dir, name, full, err := ResolveOutputPath(
		filepath.Join(tmp, `Loja {{filial}}`, `{{ano}}`, `{{tipo_destino}}`),
		`Lj{{filial}}_{{tipo_arquivo}}_{{mes}}{{ano}}`,
		g,
	)
	if err != nil {
		t.Fatalf("ResolveOutputPath: %v", err)
	}
	if name != "Lj05_DIFE_112026.pdf" {
		t.Fatalf("unexpected filename: %q", name)
	}
	if !strings.Contains(dir, "DIFAL ENTRADAS") {
		t.Fatalf("unexpected dir: %q", dir)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("pdf"), 0o644); err != nil {
		t.Fatal(err)
	}

	unique := UniqueFilePath(full)
	if filepath.Base(unique) != "Lj05_DIFE_112026_1.pdf" {
		t.Fatalf("expected _1 suffix, got %q", unique)
	}
}
