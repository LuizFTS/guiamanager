package generator

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/LuizFTS/guiamanager/internal/model"
)

// Request carries an immutable snapshot of everything a state generator needs.
type Request struct {
	Guia        model.Guia
	Portal      model.PortalConfig
	Settings    model.AppSettings
	OutputPath  string // resolved target path before collision suffix
	Observation string
	PaymentDate string // DD/MM/YYYY
	DebugDir    string // optional directory for error screenshots
}

// Generator emits a single state tax slip and returns the final saved PDF path.
type Generator interface {
	Generate(ctx context.Context, req Request, onStep func(step string)) (pdfPath string, err error)
}

// Registry maps Brazilian state codes (UF) to their concrete Generator implementation.
type Registry struct {
	mu         sync.RWMutex
	generators map[string]Generator
}

// NewRegistry returns an empty state generator registry.
func NewRegistry() *Registry {
	return &Registry{
		generators: make(map[string]Generator),
	}
}

// Register binds a generator to a UF code (case-insensitive).
func (r *Registry) Register(uf string, g Generator) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.generators[strings.ToUpper(strings.TrimSpace(uf))] = g
}

// Get returns the generator registered for uf, or an error if unsupported.
func (r *Registry) Get(uf string) (Generator, error) {
	key := strings.ToUpper(strings.TrimSpace(uf))
	r.mu.RLock()
	g, ok := r.generators[key]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("gerador ainda não implementado para a UF %s", key)
	}
	return g, nil
}

// SupportedStates returns registered UFs in sorted order.
func (r *Registry) SupportedStates() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	states := make([]string, 0, len(r.generators))
	for uf := range r.generators {
		states = append(states, uf)
	}
	sort.Strings(states)
	return states
}
