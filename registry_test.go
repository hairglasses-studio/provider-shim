package providershim

import "testing"

func TestDefaultRegistry_HasThreeProviders(t *testing.T) {
	t.Parallel()
	r := DefaultRegistry()
	provs := r.Providers()
	if len(provs) != 3 {
		t.Fatalf("expected 3 providers, got %d (%v)", len(provs), provs)
	}
	for _, p := range []Provider{ProviderClaude, ProviderCodex, ProviderGemini} {
		s, ok := r.Get(p)
		if !ok {
			t.Fatalf("provider %s not registered", p)
		}
		if s.Provider() != p {
			t.Fatalf("shim for %s reports provider %s", p, s.Provider())
		}
		if s.Binary() == "" || s.DefaultModel() == "" {
			t.Errorf("%s shim missing binary/model: bin=%q model=%q", p, s.Binary(), s.DefaultModel())
		}
		if !s.SupportsResume() || len(s.ResumeArgs("sess-1")) == 0 {
			t.Errorf("%s shim should support resume with args", p)
		}
	}
}

func TestShims_ResumeConventions(t *testing.T) {
	t.Parallel()
	r := DefaultRegistry()
	cases := map[Provider][]string{
		ProviderClaude: {"--resume", "X"},
		ProviderCodex:  {"exec", "resume", "X"},
		ProviderGemini: {"--resume", "X"},
	}
	for p, want := range cases {
		s, _ := r.Get(p)
		got := s.ResumeArgs("X")
		if len(got) != len(want) {
			t.Fatalf("%s resume args = %v, want %v", p, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s resume args = %v, want %v", p, got, want)
			}
		}
	}
}

func TestRegistry_RegisterAndGet(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	if _, ok := r.Get(ProviderClaude); ok {
		t.Fatal("empty registry should not have claude")
	}
	r.Register(claudeShim{})
	if _, ok := r.Get(ProviderClaude); !ok {
		t.Fatal("claude should be registered after Register")
	}
	r.Register(nil) // must not panic
}

func TestShims_CapabilityMatrixResolves(t *testing.T) {
	t.Parallel()
	r := DefaultRegistry()
	for _, p := range r.Providers() {
		s, _ := r.Get(p)
		m, ok := s.CapabilityMatrix()
		if !ok {
			t.Errorf("%s capability matrix did not resolve", p)
			continue
		}
		if m.Binary == "" {
			t.Errorf("%s capability matrix has empty binary", p)
		}
	}
}
