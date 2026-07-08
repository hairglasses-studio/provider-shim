// Package providershim normalizes Claude, Codex, and Gemini CLI behavior
// behind one Shim interface plus a concurrent-safe Registry, replacing
// scattered switch-on-provider dispatch at call sites that need to launch,
// resume, or introspect one of several agent CLIs.
package providershim

// Shim is the per-provider abstraction. Each provider (claude, codex, gemini)
// implements it so callers dispatch through one interface instead of a switch.
type Shim interface {
	// Provider returns the canonical provider identity.
	Provider() Provider
	// Binary is the CLI executable name.
	Binary() string
	// DefaultModel is the provider's default model id.
	DefaultModel() string
	// SupportsResume reports whether the provider can resume a prior session.
	SupportsResume() bool
	// ResumeArgs returns the CLI args that resume the given session id.
	ResumeArgs(sessionID string) []string
	// CapabilityMatrix returns the provider's capability summary, if known.
	CapabilityMatrix() (ProviderCapabilityMatrix, bool)
}
