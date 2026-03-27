/*
Copyright © 2026 Silicon Labs
*/

package agent

import "fmt"

// EnvVarDoc describes an environment variable relevant to using an agent with Gavel.
type EnvVarDoc struct {
	Name        string
	Description string
	// Required means Gavel or the documented integration path expects this variable
	// to be set (for example to complete agent setup). It does not imply the
	// underlying vendor CLI never offers alternatives such as interactive login.
	Required bool
}

// AgentCLIInfo holds printable metadata for the `gavel agent info` command.
type AgentCLIInfo struct {
	RegistryKey string
	DisplayName string
	DocURL      string
	Binary      string
	Enabled     bool
	Summary     string
	EnvVars     []EnvVarDoc
	Notes       string
}

// GetAgentCLIInfo returns descriptive metadata for a registered agent key (e.g. "cursor", "dummy").
func GetAgentCLIInfo(registryKey string) (AgentCLIInfo, error) {
	ca := Agent(registryKey)
	if ca.ActivationFunction == nil {
		return AgentCLIInfo{}, fmt.Errorf("unknown agent: %s", registryKey)
	}
	return AgentCLIInfo{
		RegistryKey: registryKey,
		DisplayName: ca.Name,
		DocURL:      ca.Url,
		Binary:      ca.Binary,
		Enabled:     ca.IsEnabled,
		Summary:     agentSummary(registryKey),
		EnvVars:     agentEnvVarDocs(registryKey),
		Notes:       agentNotes(registryKey),
	}, nil
}

func agentSummary(key string) string {
	switch key {
	case CURSOR:
		return "Invokes the Cursor CLI (`agent` binary) with directory trust and MCP approval flags to run non-interactive prompts against a project directory."
	case COPILOT:
		return "Invokes the GitHub Copilot CLI (`copilot` binary) in non-interactive mode to run prompts in a project directory."
	case CODEX:
		return "Runs OpenAI Codex via `npx codex exec`. Agent setup installs `@openai/codex` with npm in the current directory."
	case CLAUDE:
		return "Integrates with the Anthropic Claude CLI (`claude` binary) for version, setup, and MCP configuration. Prompt execution is not yet wired in Gavel."
	case OPENCODE:
		return "Runs Open Code via `npx opencode run`. Agent setup can install `opencode-ai` and optionally seed auth and provider config using Silicon Labs LiteLLM environment variables."
	case DUMMY:
		return "A built-in test double that returns canned responses without calling an external CLI. Used for CI and local suite runs without AI credentials."
	default:
		return ""
	}
}

func agentEnvVarDocs(key string) []EnvVarDoc {
	switch key {
	case CURSOR:
		return []EnvVarDoc{
			{
				Name:        "CURSOR_API_KEY",
				Required:    true,
				Description: "API key for the Cursor CLI. Gavel does not read this variable in Go code; it must be present in the process environment so the spawned `agent` binary can authenticate (for example in CI).",
			},
		}
	case COPILOT:
		return []EnvVarDoc{
			{
				Name:        "COPILOT_GITHUB_TOKEN",
				Required:    true,
				Description: "GitHub token for the Copilot CLI. Gavel does not read this variable in Go code; it must be present in the process environment so the spawned `copilot` binary can authenticate (for example in CI).",
			},
		}
	case OPENCODE:
		return []EnvVarDoc{
			{
				Name:        "SILABS_LITELLM_TOKEN",
				Required:    false,
				Description: "If set when auth.json is missing, `gavel agent setup` writes it into OpenCode auth.json (silabs-litellm API key). If unset, setup skips that step.",
			},
			{
				Name:        "SILABS_LITELLM_SERVER",
				Required:    false,
				Description: "Together with SILABS_LITELLM_MODEL, used when ~/.config/opencode/opencode.json is missing to write a default LiteLLM/OpenAI-compatible provider block during setup.",
			},
			{
				Name:        "SILABS_LITELLM_MODEL",
				Required:    false,
				Description: "Model id for that default provider block; both SILABS_LITELLM_SERVER and this must be set for the config file to be written. If either is unset, setup skips that step.",
			},
		}
	case CODEX, CLAUDE, DUMMY:
		return nil
	default:
		return nil
	}
}

func agentNotes(key string) string {
	switch key {
	case CURSOR:
		return "Set CURSOR_API_KEY for non-interactive authentication when running through Gavel (for example in CI). Gavel forwards the current environment to the Cursor CLI. Interactive login may still be an option when working locally; see vendor documentation at the URL above."
	case COPILOT:
		return "Set COPILOT_GITHUB_TOKEN for non-interactive authentication when running through Gavel (for example in CI). Gavel forwards the current environment to the Copilot CLI. Interactive GitHub auth may still apply when working locally; see GitHub documentation."
	case CODEX:
		return "Gavel does not read API keys from the environment. Credential handling is performed by the Codex CLI and its configuration; see OpenAI Codex CLI documentation."
	case CLAUDE:
		return "Gavel does not read Claude-specific environment variables. MCP and CLI configuration use ~/.claude.json as implemented in this codebase."
	case OPENCODE:
		return "Gavel only reads these variables during `gavel agent setup`, not during prompts. None are strictly required: setup skips missing pieces. For fully automated Silicon Labs LiteLLM auth and provider defaults, set all three. Otherwise configure OpenCode yourself (for example `opencode auth` and ~/.config/opencode/opencode.json)."
	case DUMMY:
		return "No external tools or credentials are involved."
	default:
		return ""
	}
}
