package providershim

// shims.go — the three first-class provider shims. Each is thin: it wraps
// the already-canonical per-provider facts (binary, default model,
// capability matrix, resume convention) behind the Shim interface so callers
// no longer switch on provider. Resume conventions: claude and gemini use
// `--resume <id>`; codex uses `exec resume <id>`.

type claudeShim struct{}

func (claudeShim) Provider() Provider   { return ProviderClaude }
func (claudeShim) Binary() string       { return "claude" }
func (claudeShim) DefaultModel() string { return ProviderDefaults(ProviderClaude) }
func (claudeShim) SupportsResume() bool { return true }
func (claudeShim) ResumeArgs(id string) []string {
	return []string{"--resume", id}
}

func (claudeShim) CapabilityMatrix() (ProviderCapabilityMatrix, bool) {
	return ProviderCapabilityMatrixFor(ProviderClaude)
}

type codexShim struct{}

func (codexShim) Provider() Provider   { return ProviderCodex }
func (codexShim) Binary() string       { return "codex" }
func (codexShim) DefaultModel() string { return ProviderDefaults(ProviderCodex) }
func (codexShim) SupportsResume() bool { return true }
func (codexShim) ResumeArgs(id string) []string {
	return []string{"exec", "resume", id}
}

func (codexShim) CapabilityMatrix() (ProviderCapabilityMatrix, bool) {
	return ProviderCapabilityMatrixFor(ProviderCodex)
}

type geminiShim struct{}

func (geminiShim) Provider() Provider   { return ProviderGemini }
func (geminiShim) Binary() string       { return "gemini" }
func (geminiShim) DefaultModel() string { return ProviderDefaults(ProviderGemini) }
func (geminiShim) SupportsResume() bool { return true }
func (geminiShim) ResumeArgs(id string) []string {
	return []string{"--resume", id}
}

func (geminiShim) CapabilityMatrix() (ProviderCapabilityMatrix, bool) {
	return ProviderCapabilityMatrixFor(ProviderGemini)
}

// Compile-time assertions that each shim satisfies the interface.
var (
	_ Shim = claudeShim{}
	_ Shim = codexShim{}
	_ Shim = geminiShim{}
)
