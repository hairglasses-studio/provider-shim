# provider-shim

> **Maintenance has ended.** The source and documentation remain available for existing Go imports and reference. No further releases or fixes are planned.

[![ci](https://github.com/hairglasses-studio/provider-shim/actions/workflows/ci.yml/badge.svg)](https://github.com/hairglasses-studio/provider-shim/actions/workflows/ci.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/hairglasses-studio/provider-shim.svg)](https://pkg.go.dev/github.com/hairglasses-studio/provider-shim) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Normalizes Claude, Codex, and Gemini CLI behavior behind one `Shim`
interface, so code that launches or introspects one of several agent CLIs
stops switching on provider name at every call site.

## The problem

Once you're driving more than one agent CLI (`claude`, `codex`, `gemini`,
...) from the same codebase, `switch provider { case "claude": ... case
"codex": ... }` tends to sprout at every place that needs a binary name, a
default model, a resume flag, or a capability check. Each switch is another
place to update when a fourth provider shows up, and another place a typo
silently falls through to a wrong default.

## The shape

```go
type Shim interface {
	Provider() Provider
	Binary() string
	DefaultModel() string
	SupportsResume() bool
	ResumeArgs(sessionID string) []string
	CapabilityMatrix() (ProviderCapabilityMatrix, bool)
}
```

Three thin implementations (`claudeShim`, `codexShim`, `geminiShim`) wrap
the already-canonical per-provider facts behind that interface, and a
concurrent-safe `Registry` maps `Provider -> Shim` so callers look shims up
by identity instead of re-deriving them:

```go
registry := providershim.DefaultRegistry() // claude, codex, gemini registered

shim, ok := registry.Get(providershim.ProviderCodex)
shim.Binary()          // "codex"
shim.DefaultModel()     // "gpt-5.5"
shim.ResumeArgs("abc") // []string{"exec", "resume", "abc"}
```

## Capability matrix

Each shim also exposes a `ProviderCapabilityMatrix` — which features a
provider supports natively vs. emulates vs. lacks entirely (budget limits,
max turns, resume, permission modes, MCP client/server, hooks, and more),
plus where it reads project instructions and agent/subagent config from.
This is useful for feature-gating: check `CapabilityMatrix().Capabilities["resume"].Support`
before offering a resume flow instead of hard-coding which providers support it.

## Install

```sh
go get github.com/hairglasses-studio/provider-shim
```

## Usage

```go
package main

import (
	"fmt"

	providershim "github.com/hairglasses-studio/provider-shim"
)

func main() {
	registry := providershim.DefaultRegistry()

	for _, p := range registry.Providers() {
		shim, _ := registry.Get(p)
		fmt.Println(shim.Provider(), shim.Binary(), shim.DefaultModel())
	}
}
```

See [`example/main.go`](example/main.go) for a runnable demo that also
prints capability matrix entries (`go run ./example`).

## Registering your own shim

`Registry` isn't limited to the three built-in shims — register any type
that implements `Shim`:

```go
type myShim struct{}

func (myShim) Provider() providershim.Provider      { return "my-provider" }
func (myShim) Binary() string                        { return "my-cli" }
func (myShim) DefaultModel() string                  { return "my-model" }
func (myShim) SupportsResume() bool                  { return false }
func (myShim) ResumeArgs(id string) []string         { return nil }
func (myShim) CapabilityMatrix() (providershim.ProviderCapabilityMatrix, bool) {
	return providershim.ProviderCapabilityMatrix{}, false
}

registry := providershim.NewRegistry()
registry.Register(myShim{})
```

`ProviderCapabilityMatrixFor` only resolves claude/codex/gemini out of the
box; a custom provider can return its own matrix (or `false`) directly from
`CapabilityMatrix()`.

## Status

No tagged releases yet. The API may change before v1.0.

## Related

Part of a set of small Go packages for running fleets of coding agents:

- [mcp-gateway](https://github.com/hairglasses-studio/mcp-gateway): JSON-RPC reverse proxy for MCP servers
- [hook-runner](https://github.com/hairglasses-studio/hook-runner): governed hook execution for agent tool use
- [agent-patterns](https://github.com/hairglasses-studio/agent-patterns): multi-agent coordination primitives
- [durable-recovery](https://github.com/hairglasses-studio/durable-recovery): crash recovery and resume for agent sessions
- [leasequeue](https://github.com/hairglasses-studio/leasequeue): crash-safe work leases with fencing tokens
- [worktree-isolate](https://github.com/hairglasses-studio/worktree-isolate): git worktrees for parallel agents
- [agentloop](https://github.com/hairglasses-studio/agentloop): guarded control loop with budget enforcement
- [agent-consensus](https://github.com/hairglasses-studio/agent-consensus): quorum before an agent acts
- [provider-quota](https://github.com/hairglasses-studio/provider-quota): LLM rate-limit headroom signal
- [browserctl](https://github.com/hairglasses-studio/browserctl): Chrome DevTools Protocol reliability facade
- [syspressure](https://github.com/hairglasses-studio/syspressure): system pressure classifier

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report security issues as described in [SECURITY.md](SECURITY.md).

## License

MIT — see [LICENSE](LICENSE).
