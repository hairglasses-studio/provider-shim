package providershim

import (
	"sort"
	"sync"
)

// Registry maps providers to their shims. It is safe for concurrent use.
type Registry struct {
	mu    sync.RWMutex
	shims map[Provider]Shim
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{shims: make(map[Provider]Shim)}
}

// Register adds (or replaces) a shim by its Provider().
func (r *Registry) Register(s Shim) {
	if s == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.shims[s.Provider()] = s
}

// Get returns the shim for a provider.
func (r *Registry) Get(p Provider) (Shim, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.shims[p]
	return s, ok
}

// Providers returns the registered provider identities in stable order.
func (r *Registry) Providers() []Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Provider, 0, len(r.shims))
	for p := range r.shims {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// DefaultRegistry returns a registry with the three first-class provider shims
// (claude, codex, gemini) registered.
func DefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(claudeShim{})
	r.Register(codexShim{})
	r.Register(geminiShim{})
	return r
}
