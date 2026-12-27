package generator

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/LuizFTS/guiamanager/internal/model"
	"github.com/LuizFTS/guiamanager/internal/store"
)

type mockGenerator struct {
	fn func(ctx context.Context, req Request, onStep func(string)) (string, error)
}

func (m mockGenerator) Generate(ctx context.Context, req Request, onStep func(string)) (string, error) {
	return m.fn(ctx, req, onStep)
}

func TestRunnerSuccessErrorAndCancel(t *testing.T) {
	tmp := t.TempDir()
	st, err := store.Open(filepath.Join(tmp, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	loja, err := st.SaveLoja(model.LojaInput{
		Filial: "01",
		UF:     "MG",
		CNPJ:   "12345678000190",
		IE:     "00123456789",
		Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	gOK, err := st.CreateGuia(store.GuiaRecord{
		LojaID: loja.ID, Periodo: "2026-11", Vencimento: "2026-12-09", Tipo: "ICMS", ValorCentavos: 10000,
	})
	if err != nil {
		t.Fatal(err)
	}
	gFail, err := st.CreateGuia(store.GuiaRecord{
		LojaID: loja.ID, Periodo: "2026-11", Vencimento: "2026-12-09", Tipo: "DIFAL", ValorCentavos: 20000, Notas: []string{"123"},
	})
	if err != nil {
		t.Fatal(err)
	}

	reg := NewRegistry()
	reg.Register("MG", mockGenerator{
		fn: func(_ context.Context, req Request, onStep func(string)) (string, error) {
			onStep("Executando mock")
			if req.Guia.Tipo == "DIFAL" {
				return "", errors.New("portal indisponível")
			}
			return req.OutputPath, nil
		},
	})

	var mu sync.Mutex
	var events []string
	runner := NewRunner(st, reg, tmp, func(name string, _ any) {
		mu.Lock()
		events = append(events, name)
		mu.Unlock()
	})

	if err := runner.Start(context.Background(), []int64{gOK.ID, gFail.ID}); err != nil {
		t.Fatalf("Start: %v", err)
	}
	runner.Wait()

	gotOK, err := st.GetGuiaByID(gOK.ID)
	if err != nil || gotOK.Status != model.StatusSuccess || gotOK.PDFPath == "" {
		t.Fatalf("expected success guia, got %+v (err=%v)", gotOK, err)
	}
	gotFail, err := st.GetGuiaByID(gFail.ID)
	if err != nil || gotFail.Status != model.StatusError || gotFail.LastError != "portal indisponível" {
		t.Fatalf("expected error guia, got %+v (err=%v)", gotFail, err)
	}

	logs, err := st.ListLogs(model.LogFilter{})
	if err != nil || len(logs) != 2 {
		t.Fatalf("expected 2 logs, got %d (err=%v)", len(logs), err)
	}

	// Verify cancellation path.
	reg.Register("MG", mockGenerator{
		fn: func(ctx context.Context, _ Request, _ func(string)) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		},
	})
	if err := runner.Start(context.Background(), []int64{gOK.ID}); err != nil {
		t.Fatalf("Start cancel batch: %v", err)
	}
	time.Sleep(30 * time.Millisecond)
	runner.Cancel()
	runner.Wait()

	logs, err = st.ListLogs(model.LogFilter{Limit: 10})
	if err != nil || len(logs) != 3 || logs[0].Status != "cancelled" {
		t.Fatalf("expected latest log to be cancelled, got %+v (err=%v)", logs, err)
	}
}
