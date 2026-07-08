package providershim

// Provider identifies which LLM CLI backend a Shim wraps. This package
// scopes Provider to the three first-class CLI providers with shims below;
// add a new constant here plus a case in ProviderCapabilityMatrixFor and
// ProviderDefaults to support another provider.
type Provider string

const (
	ProviderClaude Provider = "claude"
	ProviderCodex  Provider = "codex"
	ProviderGemini Provider = "gemini"
)

// CapabilitySupport describes how well a provider's CLI satisfies a given
// feature natively, versus emulating or lacking it entirely.
type CapabilitySupport string

const (
	CapabilityNative           CapabilitySupport = "native"
	CapabilityEmulated         CapabilitySupport = "emulated"
	CapabilityInstallDependent CapabilitySupport = "install_dependent"
	CapabilityUnsupported      CapabilitySupport = "unsupported"
)

// Capability keys used in ProviderCapabilityMatrix.Capabilities.
const (
	CapabilityBudgetUSD           = "budget_usd"
	CapabilityMaxTurns            = "max_turns"
	CapabilityAgent               = "agent"
	CapabilityAllowedTools        = "allowed_tools"
	CapabilitySystemPrompt        = "system_prompt"
	CapabilityResume              = "resume"
	CapabilityWorktree            = "worktree"
	CapabilityPermissionMode      = "permission_mode"
	CapabilityOutputSchema        = "output_schema"
	CapabilitySandboxImage        = "sandbox_image"
	CapabilityProjectInstructions = "project_instructions"
	CapabilityMCPClient           = "mcp_client"
	CapabilityMCPServer           = "mcp_server"
	CapabilitySkills              = "skills"
	CapabilityPlugins             = "plugins"
	CapabilitySubagents           = "subagents"
	CapabilityHooks               = "hooks"
)

// ProviderCapability describes one feature for a provider: whether it's
// natively supported, emulated by the caller, dependent on the installed
// CLI version, or not supported at all.
type ProviderCapability struct {
	Support          CapabilitySupport `json:"support"`
	Detail           string            `json:"detail,omitempty"`
	Values           []string          `json:"values,omitempty"`
	RuntimeAvailable *bool             `json:"runtime_available,omitempty"`
}

// ProviderCapabilityMatrix is the provider-facing capability summary: what
// binary/model a provider defaults to, where it reads project instructions
// and agent/subagent config from, and a feature-by-feature support table.
type ProviderCapabilityMatrix struct {
	Provider            Provider                      `json:"provider"`
	Binary              string                        `json:"binary"`
	DefaultModel        string                        `json:"default_model"`
	ExecutionModel      string                        `json:"execution_model,omitempty"`
	ProjectInstructions string                        `json:"project_instructions"`
	RepoConfigPath      string                        `json:"repo_config_path,omitempty"`
	AgentConfigPath     string                        `json:"agent_config_path,omitempty"`
	Capabilities        map[string]ProviderCapability `json:"capabilities"`
}

// ProviderDefaults returns the default model id for a provider.
func ProviderDefaults(p Provider) string {
	switch p {
	case ProviderCodex:
		return "gpt-5.5"
	case ProviderGemini:
		return "gemini-3.1-pro"
	default:
		return "sonnet" // claude, and the fallback for any unrecognized provider
	}
}

// ProviderCapabilityMatrixFor returns the capability matrix for claude,
// codex, or gemini. Any other Provider value returns ok=false.
func ProviderCapabilityMatrixFor(provider Provider) (ProviderCapabilityMatrix, bool) {
	switch provider {
	case ProviderCodex:
		return ProviderCapabilityMatrix{
			Provider:            ProviderCodex,
			Binary:              "codex",
			DefaultModel:        ProviderDefaults(ProviderCodex),
			ExecutionModel:      "streaming_cli",
			ProjectInstructions: "AGENTS.md",
			RepoConfigPath:      ".codex/config.toml",
			AgentConfigPath:     ".codex/agents/*.toml",
			Capabilities: map[string]ProviderCapability{
				CapabilityBudgetUSD: {
					Support: CapabilityEmulated,
					Detail:  "Caller must enforce budget limits externally; Codex exec has no budget flag.",
				},
				CapabilityMaxTurns: {
					Support: CapabilityUnsupported,
					Detail:  "Codex exec has no max-turns flag.",
				},
				CapabilityAgent: {
					Support: CapabilityEmulated,
					Detail:  "Fold .codex/agents/*.toml instructions into the exec prompt; Codex exec has no agent flag.",
				},
				CapabilityAllowedTools: {
					Support: CapabilityUnsupported,
					Detail:  "Codex exec does not expose an allowed-tools flag.",
				},
				CapabilitySystemPrompt: {
					Support: CapabilityEmulated,
					Detail:  "Fold system instructions into the exec prompt; Codex exec has no system-prompt flag.",
				},
				CapabilityResume: {
					// The upstream monolith checks the installed CLI version at
					// runtime (some older Codex builds lack `exec resume`); this
					// trimmed capability matrix assumes a current CLI. Override
					// RuntimeAvailable yourself if you need to probe the binary.
					Support:          CapabilityInstallDependent,
					Detail:           "Codex resume depends on the installed CLI exposing `codex exec resume`.",
					RuntimeAvailable: boolPtr(true),
				},
				CapabilityWorktree: {
					Support: CapabilityUnsupported,
					Detail:  "Codex CLI has no --worktree flag.",
				},
				CapabilityPermissionMode: {
					Support: CapabilityEmulated,
					Detail:  "Map generic permission modes onto Codex approval and sandbox policies.",
					Values:  []string{"plan->read-only", "default/auto->workspace-write", "bypassPermissions->--dangerously-bypass-approvals-and-sandbox"},
				},
				CapabilityOutputSchema: {
					Support: CapabilityNative,
					Detail:  "Codex exec exposes --output-schema.",
				},
				CapabilitySandboxImage: {
					Support: CapabilityUnsupported,
					Detail:  "Codex CLI supports sandbox modes, not Docker image selection.",
				},
				CapabilityProjectInstructions: {
					Support: CapabilityNative,
					Detail:  "Codex reads AGENTS.md automatically.",
				},
				CapabilityMCPClient: {
					Support: CapabilityNative,
					Detail:  "Codex reads MCP servers from .codex/config.toml.",
				},
				CapabilityMCPServer: {
					Support: CapabilityNative,
					Detail:  "Codex exposes `codex mcp-server`.",
				},
				CapabilitySkills: {
					Support: CapabilityNative,
					Detail:  "Codex supports project skills.",
				},
				CapabilityPlugins: {
					Support: CapabilityNative,
					Detail:  "Codex supports plugins and plugin manifests.",
				},
				CapabilitySubagents: {
					Support: CapabilityNative,
					Detail:  "Codex project subagents live in .codex/agents/*.toml.",
				},
				CapabilityHooks: {
					Support: CapabilityNative,
					Detail:  "Codex discovers command hooks from .codex/hooks.json and inline [hooks] tables in .codex/config.toml.",
					Values:  []string{"SessionStart", "PreToolUse", "PermissionRequest", "PostToolUse", "UserPromptSubmit", "Stop"},
				},
			},
		}, true
	case ProviderClaude:
		return ProviderCapabilityMatrix{
			Provider:            ProviderClaude,
			Binary:              "claude",
			DefaultModel:        ProviderDefaults(ProviderClaude),
			ExecutionModel:      "streaming_cli",
			ProjectInstructions: "CLAUDE.md",
			RepoConfigPath:      ".claude/settings.json",
			AgentConfigPath:     ".claude/agents/*.md",
			Capabilities: map[string]ProviderCapability{
				CapabilityBudgetUSD: {
					Support: CapabilityNative,
					Detail:  "Claude exposes --max-budget-usd.",
				},
				CapabilityMaxTurns: {
					Support: CapabilityNative,
					Detail:  "Claude exposes --max-turns.",
				},
				CapabilityAgent: {
					Support: CapabilityNative,
					Detail:  "Claude exposes --agent and project subagents in .claude/agents/*.md.",
				},
				CapabilityAllowedTools: {
					Support: CapabilityNative,
					Detail:  "Claude exposes --allowedTools / --allowed-tools.",
				},
				CapabilitySystemPrompt: {
					Support: CapabilityNative,
					Detail:  "Claude exposes --append-system-prompt and --system-prompt.",
				},
				CapabilityResume: {
					Support: CapabilityNative,
					Detail:  "Claude exposes --resume.",
				},
				CapabilityWorktree: {
					Support: CapabilityNative,
					Detail:  "Claude exposes --worktree.",
				},
				CapabilityPermissionMode: {
					Support: CapabilityNative,
					Detail:  "Claude exposes --permission-mode.",
				},
				CapabilityOutputSchema: {
					Support: CapabilityNative,
					Detail:  "Claude exposes --json-schema.",
				},
				CapabilitySandboxImage: {
					Support: CapabilityUnsupported,
					Detail:  "Claude CLI does not accept a Docker sandbox image override.",
				},
				CapabilityProjectInstructions: {
					Support: CapabilityNative,
					Detail:  "Claude reads CLAUDE.md by default.",
				},
				CapabilityMCPClient: {
					Support: CapabilityNative,
					Detail:  "Claude can load MCP servers via .mcp.json or --mcp-config.",
				},
				CapabilityMCPServer: {
					Support: CapabilityUnsupported,
					Detail:  "Claude acts as an MCP client, not an MCP server.",
				},
				CapabilitySkills: {
					Support: CapabilityNative,
					Detail:  "Claude supports project skills.",
				},
				CapabilityPlugins: {
					Support: CapabilityNative,
					Detail:  "Claude supports plugins and --plugin-dir.",
				},
				CapabilitySubagents: {
					Support: CapabilityNative,
					Detail:  "Claude project subagents live in .claude/agents/*.md.",
				},
				CapabilityHooks: {
					Support: CapabilityNative,
					Detail:  "Claude supports hooks through settings.json.",
				},
			},
		}, true
	case ProviderGemini:
		return ProviderCapabilityMatrix{
			Provider:            ProviderGemini,
			Binary:              "gemini",
			DefaultModel:        ProviderDefaults(ProviderGemini),
			ExecutionModel:      "streaming_cli",
			ProjectInstructions: "GEMINI.md",
			RepoConfigPath:      ".gemini/settings.json",
			AgentConfigPath:     ".gemini/agents/*.md",
			Capabilities: map[string]ProviderCapability{
				CapabilityBudgetUSD: {
					Support: CapabilityEmulated,
					Detail:  "Caller must track and enforce budget externally; Gemini CLI has no budget flag.",
				},
				CapabilityMaxTurns: {
					Support: CapabilityEmulated,
					Detail:  "Emulated by passing a max-turns value to a template in .gemini/settings.json.",
				},
				CapabilityAgent: {
					Support: CapabilityUnsupported,
					Detail:  "Gemini has no `--agent` flag, but supports native `.gemini/agents/*.md` roles and prompt-level `@agent-name` routing.",
				},
				CapabilityAllowedTools: {
					Support: CapabilityNative,
					Detail:  "Gemini exposes --allowed-tools, though it is deprecated in favor of policy files.",
				},
				CapabilitySystemPrompt: {
					Support: CapabilityEmulated,
					Detail:  "Emulated via dynamic agent commands in .gemini/commands/.",
				},
				CapabilityResume: {
					Support: CapabilityNative,
					Detail:  "Gemini exposes --resume.",
				},
				CapabilityWorktree: {
					Support: CapabilityNative,
					Detail:  "Gemini exposes --worktree.",
				},
				CapabilityPermissionMode: {
					Support: CapabilityNative,
					Detail:  "Gemini exposes --approval-mode.",
					Values:  []string{"default", "auto_edit", "yolo", "plan"},
				},
				CapabilityOutputSchema: {
					Support: CapabilityUnsupported,
					Detail:  "Gemini CLI has no output-schema flag.",
				},
				CapabilitySandboxImage: {
					Support: CapabilityUnsupported,
					Detail:  "Gemini supports sandbox mode, not Docker image selection.",
				},
				CapabilityProjectInstructions: {
					Support: CapabilityNative,
					Detail:  "Gemini reads GEMINI.md, project .gemini/settings.json, and native .gemini/agents/*.md role surfaces.",
				},
				CapabilityMCPClient: {
					Support: CapabilityNative,
					Detail:  "Gemini supports MCP via settings.json and `gemini mcp`.",
				},
				CapabilityMCPServer: {
					Support: CapabilityUnsupported,
					Detail:  "Gemini CLI acts as an MCP client, not an MCP server.",
				},
				CapabilitySkills: {
					Support: CapabilityNative,
					Detail:  "Gemini supports agent skills plus extension-bundled skills.",
				},
				CapabilityPlugins: {
					Support: CapabilityNative,
					Detail:  "Gemini exposes extensions as its plugin surface.",
				},
				CapabilitySubagents: {
					Support: CapabilityNative,
					Detail:  "Gemini supports local `.gemini/agents/*.md` subagents, remote A2A agents, and extension-bundled subagents.",
				},
				CapabilityHooks: {
					Support: CapabilityNative,
					Detail:  "Gemini exposes `gemini hooks`.",
				},
			},
		}, true
	default:
		return ProviderCapabilityMatrix{}, false
	}
}

func boolPtr(v bool) *bool {
	return &v
}
