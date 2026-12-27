package generator

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/LuizFTS/guiamanager/internal/model"
	"github.com/LuizFTS/guiamanager/internal/rules"
	"github.com/LuizFTS/guiamanager/internal/store"
)

// Event names emitted to the frontend.
const (
	EventGuiaUpdated   = "guia:updated"
	EventBatchProgress = "batch:progress"
	EventBatchDone     = "batch:done"
)

// EmitFunc delivers runtime progress events (bound to Wails EventsEmit in app.go).
type EmitFunc func(eventName string, payload any)

// Runner coordinates concurrent batch generation with cancellation, DB persistence, and events.
type Runner struct {
	store    *store.Store
	registry *Registry
	debugDir string
	emit     EmitFunc

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

// NewRunner creates a generation batch runner.
func NewRunner(st *store.Store, reg *Registry, dataDir string, emit EmitFunc) *Runner {
	if emit == nil {
		emit = func(string, any) {}
	}
	debugDir := ""
	if dataDir != "" {
		debugDir = filepath.Join(dataDir, "debug")
	}
	return &Runner{
		store:    st,
		registry: reg,
		debugDir: debugDir,
		emit:     emit,
	}
}

// SetEmitter replaces the event emitter callback (e.g. once Wails startup provides ctx).
func (r *Runner) SetEmitter(emit EmitFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if emit != nil {
		r.emit = emit
	}
}

// IsRunning reports whether a batch is currently active.
func (r *Runner) IsRunning() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}

// Cancel requests cancellation of the active batch.
func (r *Runner) Cancel() {
	r.mu.Lock()
	cancel := r.cancel
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Wait blocks until the active batch finishes (useful in shutdown and tests).
func (r *Runner) Wait() {
	r.wg.Wait()
}

// Start launches generation for the specified guia IDs asynchronously.
func (r *Runner) Start(parentCtx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return errors.New("selecione pelo menos uma guia para gerar")
	}

	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return errors.New("já existe uma geração em andamento")
	}

	guias, err := r.store.GetGuiasByIDs(ids)
	if err != nil {
		r.mu.Unlock()
		return err
	}
	if len(guias) == 0 {
		r.mu.Unlock()
		return errors.New("nenhuma guia encontrada para os IDs informados")
	}

	settings, err := r.store.GetSettings()
	if err != nil {
		r.mu.Unlock()
		return err
	}

	batchCtx, cancel := context.WithCancel(parentCtx)
	r.running = true
	r.cancel = cancel
	r.wg.Add(1)
	r.mu.Unlock()

	go r.runBatch(batchCtx, cancel, guias, settings)
	return nil
}

func (r *Runner) runBatch(batchCtx context.Context, cancel context.CancelFunc, guias []model.Guia, settings model.AppSettings) {
	defer func() {
		cancel()
		r.mu.Lock()
		r.running = false
		r.cancel = nil
		r.mu.Unlock()
		r.wg.Done()
	}()

	startTime := time.Now()
	total := len(guias)
	var progMu sync.Mutex
	prog := model.BatchProgress{
		Total:  total,
		Active: true,
	}

	r.safeEmit(EventBatchProgress, prog)

	workers := settings.MaxConcurrency
	if workers < 1 {
		workers = 1
	}
	if workers > total {
		workers = total
	}

	jobTimeout := time.Duration(settings.JobTimeoutSeconds) * time.Second
	if jobTimeout <= 0 {
		jobTimeout = 120 * time.Second
	}

	jobs := make(chan model.Guia, total)
	for _, g := range guias {
		jobs <- g
	}
	close(jobs)

	var workerWG sync.WaitGroup
	for i := 0; i < workers; i++ {
		workerWG.Add(1)
		go func() {
			defer workerWG.Done()
			for g := range jobs {
				ok := r.processOne(batchCtx, g, settings, jobTimeout)

				progMu.Lock()
				prog.Completed++
				if ok {
					prog.Succeeded++
				} else {
					prog.Failed++
				}
				prog.Cancelled = batchCtx.Err() != nil
				prog.ElapsedMS = time.Since(startTime).Milliseconds()
				snapshot := prog
				progMu.Unlock()

				r.safeEmit(EventBatchProgress, snapshot)
			}
		}()
	}

	workerWG.Wait()

	progMu.Lock()
	prog.Active = false
	prog.Cancelled = batchCtx.Err() != nil
	prog.ElapsedMS = time.Since(startTime).Milliseconds()
	final := prog
	progMu.Unlock()

	r.safeEmit(EventBatchDone, final)
}

func (r *Runner) processOne(batchCtx context.Context, g model.Guia, settings model.AppSettings, jobTimeout time.Duration) bool {
	started := time.Now()
	startedISO := started.UTC().Format(time.RFC3339)

	emitState := func(status model.GuiaStatus, step, pdfPath, errMsg string) {
		r.safeEmit(EventGuiaUpdated, model.GenerationEvent{
			GuiaID:    g.ID,
			Status:    status,
			Step:      step,
			PDFPath:   pdfPath,
			Error:     errMsg,
			UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		})
	}

	finish := func(status model.GuiaStatus, pdfPath, errMsg, logStatus string) bool {
		finished := time.Now()
		finishedISO := finished.UTC().Format(time.RFC3339)
		genAt := ""
		if status == model.StatusSuccess {
			genAt = finishedISO
		}
		_ = r.store.SetGuiaStatus(g.ID, status, pdfPath, errMsg, genAt)
		_ = r.store.AddGenerationLog(model.GenerationLog{
			GuiaID:       g.ID,
			StartedAt:    startedISO,
			FinishedAt:   finishedISO,
			DurationMS:   finished.Sub(started).Milliseconds(),
			Status:       logStatus,
			PDFPath:      pdfPath,
			ErrorMessage: errMsg,
		})
		emitState(status, "", pdfPath, errMsg)
		return status == model.StatusSuccess
	}

	if batchCtx.Err() != nil {
		return finish(model.StatusError, "", "Cancelado pelo usuário", "cancelled")
	}

	_ = r.store.SetGuiaStatus(g.ID, model.StatusRunning, "", "", "")
	emitState(model.StatusRunning, "Preparando geração", "", "")

	gen, err := r.registry.Get(g.UF)
	if err != nil {
		return finish(model.StatusError, "", err.Error(), string(model.StatusError))
	}

	portal, err := r.store.GetPortal(g.UF, g.Tipo)
	if errors.Is(err, sql.ErrNoRows) {
		return finish(model.StatusError, "", fmt.Sprintf("portal não configurado para %s/%s", g.UF, g.Tipo), string(model.StatusError))
	}
	if err != nil {
		return finish(model.StatusError, "", err.Error(), string(model.StatusError))
	}

	obs, err := rules.ObservationText(g.Tipo, g.Periodo, g.UF, g.Notas, g.Fretes)
	if err != nil {
		return finish(model.StatusError, "", err.Error(), string(model.StatusError))
	}

	payDate, err := rules.PaymentDate(g.Vencimento, time.Now(), settings.PaymentCutoffHour)
	if err != nil {
		return finish(model.StatusError, "", err.Error(), string(model.StatusError))
	}

	_, _, outPath, err := rules.ResolveOutputPath(settings.OutputDirTemplate, settings.OutputFileTemplate, g)
	if err != nil {
		return finish(model.StatusError, "", err.Error(), string(model.StatusError))
	}

	jobCtx, cancel := context.WithTimeout(batchCtx, jobTimeout)
	defer cancel()

	req := Request{
		Guia:        g,
		Portal:      portal,
		Settings:    settings,
		OutputPath:  outPath,
		Observation: obs,
		PaymentDate: payDate,
		DebugDir:    r.debugDir,
	}

	pdfPath, err := gen.Generate(jobCtx, req, func(step string) {
		emitState(model.StatusRunning, step, "", "")
	})
	if err != nil {
		logStatus := string(model.StatusError)
		msg := err.Error()
		if errors.Is(batchCtx.Err(), context.Canceled) {
			logStatus = "cancelled"
			msg = "Cancelado pelo usuário"
		}
		return finish(model.StatusError, "", msg, logStatus)
	}

	return finish(model.StatusSuccess, pdfPath, "", string(model.StatusSuccess))
}

func (r *Runner) safeEmit(name string, payload any) {
	r.mu.Lock()
	emit := r.emit
	r.mu.Unlock()
	if emit != nil {
		emit(name, payload)
	}
}
