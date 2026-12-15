# Gavel CLI reference

This document summarizes the **Gavel** command-line interface as implemented today. The authoritative text for your installed binary is always `gavel --help` and `gavel <command> --help` (or `./g run -- --help` when you drive the built binary via the `./g` script from a checkout).

**Binary name:** examples below use `gavel`. When developing from this repository, you typically run `./g run -- …` so the built artifact (for example `dist/gavel-<version>`) receives the same arguments after `--`.

---

## Global flags (root)

These flags apply to **every** subcommand (they are registered on the root command).

| Flag | Shorthand | Default | Description |
|------|-----------|---------|-------------|
| `--agent` | `-a` | `unthinking` | Agent to use: `claude`, `codex`, `copilot`, `cursor`, `unthinking`, `opencode`. |
| `--local` | — | `false` | Use only `~/.silabs/gavel/ai-configuration.json`; do not fetch from Artifactory. |
| `--no-emoji` | `-n` | `false` | Disable emoji in feedback output. |
| `--quiet` | `-q` | `false` | Quiet mode: only essential output. |
| `--help` | `-h` | — | Help for the current command. |

**Root usage (no subcommand):** running `gavel` with no arguments prints the banner and a hint to use `--help`.

---

## Top-level commands

```
gavel [flags]
gavel [command]
```

| Command | Description |
|---------|-------------|
| `agent` | Agent setup, listing, info, and version. |
| `ask` | Single prompt to the configured agent (Gavel-native). |
| `completion` | Shell completion scripts (`bash`, `zsh`, `fish`, `powershell`). |
| `help` | Cobra help. |
| `mcp` | MCP server list / add / built-in catalog. |
| `raw` | LLM utilities without git or local embedding caches (uses LiteLLM-style server flags). |
| `result` | Summarize or upload suite result JSON files. |
| `selfcheck` | Environment validation entry point. |
| `server` | Query configured LLM server (models, API, etc.). |
| `sdk` | Toplevel command for running various SDK operations. |
| `slc` | Toplevel command for running various slc operations. |
| `slt` | Silicon Labs Tool (`slt`) helpers. |
| `test` | Run a benchmark suite from a JSON file. |
| `version` | Print embedded Gavel version. |

---

## `gavel agent`

Commands for the agent selected with global `--agent` (or `-a`).

```
gavel agent [command]
```

**Agent subcommand flag:** `--all` — use all agents when applicable (see each subcommand).

### `gavel agent info`

```
Prints a short description of the agent integration and lists environment
variables that Gavel documents as required or optional for that agent.

Usage:
  gavel agent info [flags]
```

### `gavel agent list`

```
Lists all the agents that integrate with gavel.

Usage:
  gavel agent list [flags]
```

### `gavel agent setup`

```
This executes an agent specific setup, whatever that means for each agent.

Usage:
  gavel agent setup [flags]

Flags:
      --force   Force the setup of the agent
```

### `gavel agent version`

```
Running this command will show the version of the agent.

Usage:
  gavel agent version [flags]
```

---

## `gavel ask`

Send one prompt through the **Gavel** agent integration (not the `raw` LLM stack).

```
Send a single prompt to the configured agent and print the response.

Optional session control:
  --continue-session   Ask the agent backend to continue the previous session when supported.
  --session <id>       Resume or attach to a specific session id when supported (see agent CLI docs).

Usage:
  gavel ask [flags]

Flags:
      --continue-session   Continue the agent's previous session when the backend supports it.
      --no-stats           Do not print agent statistics after the response.
      --prompt string      Prompt sent to the agent. (required)
      --session string     Explicit backend session id to resume or attach to when supported.
```

---

## `gavel completion`

```
Generate the autocompletion script for gavel for the specified shell.
See each sub-command's help for details on how to use the generated script.

Usage:
  gavel completion [command]

Available Commands:
  bash        Generate the autocompletion script for bash
  fish        Generate the autocompletion script for fish
  powershell  Generate the autocompletion script for powershell
  zsh         Generate the autocompletion script for zsh
```

---

## `gavel mcp`

```
Commands for listing and inspecting MCP servers: agent config (list, add) and the built-in well-known catalog (built-in).

Usage:
  gavel mcp [command]

Available Commands:
  add         Add an MCP server for the selected agent
  built-in    List well-known MCP servers shipped with Gavel
  list        List MCP servers for the selected agent
```

### `gavel mcp add`

```
Adds an MCP server to the selected agent's config (e.g. ~/.cursor/mcp.json for Cursor). Use --type http with --url, or --type stdin with --command.

Usage:
  gavel mcp add [flags]

Flags:
      --api-token string          API token sent as Bearer auth header (HTTP only)
      --command string            Command for type=stdin
      --http-header stringArray   HTTP header in header_name:header_content format (can be specified multiple times)
      --name string               Name of the MCP server (config key)
      --type string               Transport type: http or stdin
      --url string                URL for type=http
```

### `gavel mcp built-in`

```
Prints the hardcoded catalog of suggested MCP servers (ai_agent.WellKnownMcpServers). These are not read from agent config.

Usage:
  gavel mcp built-in [flags]
```

### `gavel mcp list`

```
Lists MCP servers configured for the selected agent (e.g. from ~/.cursor/mcp.json for Cursor).

Usage:
  gavel mcp list [flags]
```

---

## `gavel raw`

Raw commands do **not** use git boundaries or repository-local embedding caches. They talk to the LLM stack using **persistent flags on `raw`** (inherited by subcommands):

| Flag | Default | Description |
|------|---------|-------------|
| `--server` | first configured server name (e.g. `litellm`) | Backend server alias or name. |
| `--llm` | server default | Language model id. |
| `--emb` | server default | Embedding model id. |
| `--timeout` | `600` | HTTP timeout in seconds. |

```
Usage:
  gavel raw [command]

Available Commands:
  ask         Ask a simple question
  change      Change the files according to instruction.
  describe    Describes a file
  distance    Computes a distance between two concepts.
  embeddings  Create embeddings from an embeddings model.
```

### `gavel raw ask`

```
Takes a question and asks it.

Usage:
  gavel raw ask [flags]

Flags:
      --question string   Specify a question to ask. (required)
```

### `gavel raw change`

Modifies files **in place**. Pass one or more **file paths as positional arguments** after flags (the Cobra usage line may not list them; the command requires at least one file).

```
Usage:
  gavel raw change [flags] <file> [<file> ...]

Flags:
  -i, --instruction string   Instructions for how to change the file (required)
```

### `gavel raw describe`

```
Look at the file content passed as an argument, and describe the contents.

Usage:
  gavel raw describe [flags]

Flags:
  -f, --file string   File to describe (required)
```

### `gavel raw distance`

```
Taking in two context, it calculates the distance between their embeddings vectors.

Usage:
  gavel raw distance [flags]

Flags:
  -x, --first string    First concept to compare. (required)
  -y, --second string   Second concept to compare. (required)
```

### `gavel raw embeddings`

Exactly one of `--question` or `--file` is required (mutually exclusive).

```
Usage:
  gavel raw embeddings [flags]

Flags:
  -f, --file string       File whose contents to embed
      --question string   Text to embed.
```

---

## `gavel result`

```
Subcommands list or upload suite result files produced by test runs.

Usage:
  gavel result [command]

Available Commands:
  list        Aggregate and print totals from all result JSON files in a directory.
  upload      Upload all files in the local result directory to Artifactory via jf.
```

### `gavel result list`

```
Reads all JSON result files in the result directory, combines totals, and prints total duration, total number of tests, and average grade.

Usage:
  gavel result list [flags]

Flags:
  -d, --result-dir string   Local directory containing result files to summarize (default "result")
```

### `gavel result upload`

Requires **`jf`** (JFrog CLI) configured. The **positional argument** is the Artifactory target path (repo/path prefix, typically ending with `/`).

```
Uploads every file in the local result directory (default ./result) to the given Artifactory path using jf rt upload (see util-go w_dev.UploadDirectory). Requires the jf CLI configured for your environment.

The artifactory-directory argument is the target path in Artifactory (for example a repo/path/prefix ending with /).

Usage:
  gavel result upload [flags] <artifactory-directory>

Flags:
  -d, --result-dir string   Local directory containing result files to upload (default "result")
      --rt-dir string       Default Artifactory path (within the repo) to upload results to (used as suffix in target path if not included there) (default "gavel/data/test")
      --rt-repo string      Default Artifactory repo to upload results to (used as prefix in target path if not included there) (default "sw-arch-generic-tools")
```

---

## `gavel selfcheck`

```
Various check commands can be used to validate environment in which gavel runs.

Usage:
  gavel selfcheck [flags]
```

---

## `gavel server`

Uses the same **`--server`**, **`--llm`**, **`--emb`**, and **`--timeout`** persistent flags as `gavel raw` (scoped under `server`, not shared with `raw` in the same process, but same semantics).

```
Usage:
  gavel server [command]

Available Commands:
  api         Raw API call
  groups      List model groups
  key         Displays key info on a given server
  list        List all available servers
  models      List all models on a server
```

### `gavel server api`

```
Use this for the raw API call.

Usage:
  gavel server api [flags]

Flags:
  -i, --input string    Input to send.
  -m, --method string   Method to use. (default "GET")
  -u, --uri string      URI to use. (default "/models", required)
```

### `gavel server groups` / `gavel server key` / `gavel server list`

Each is a no-flag subcommand beyond global and server persistent flags; see `gavel server <cmd> --help`.

### `gavel server models` and `gavel server models info`

```
gavel server models [flags]
gavel server models [command]

Available Commands under models:
  info        More information about models
```

`gavel server models info` calls the `/model/info` style endpoint (see `gavel server models info --help`).

---

## `gavel slc`

```
Toplevel command for running various slc operations.

Usage:
  gavel slc [command]
```

---

## `gavel slt`

```
Use these commands to interact with the SLT.

Usage:
  gavel slt [command]

Available Commands:
  defaults    Prints the slt_default.ini content for an update site.
  install     Installs the SLT binary.
  locate      Locates the SLT binary.
  recipe      Prints a recipe from the SLT install.
```

### `gavel slt install`

```
Downloads SLT from artifactory and installs it to ~/.silabs/.slt/

Usage:
  gavel slt install [flags]

Flags:
  -f, --force          Force installation even if SLT is already installed.
      --site string    SLT update site alias (e.g. ai, daily, unstable, or a custom path). (default "ai")
```

### `gavel slt defaults`

```
Prints the content of slt_default.ini as produced for a given SLT update site.

Usage:
  gavel slt defaults [flags]

Flags:
      --site string    SLT update site alias (e.g. ai, daily, unstable, or a custom path). (default "ai")
```

### `gavel slt recipe`

```
Prints gui/recipes/<recipe>.toml from the local SLT installation directory. Defaults to full-install. With --all, prints the names of all files in gui/recipes.

Usage:
  gavel slt recipe [flags]

Flags:
      --all              Print the names of all recipe files in gui/recipes.
      --recipe string    Recipe name to print (loads gui/recipes/<recipe>.toml). (default "full-install")
```

### `gavel slt locate`

No additional flags beyond globals; see `--help` for each.

---

## `gavel sdk`

```
Toplevel command for running various SDK operations.

Usage:
  gavel sdk [command]

Available Commands:
  install     Installs SDK packages using the local full-install recipe via SLT.
```

### `gavel sdk install`

```
Reads gui/recipes/full-install.toml from the local SLT install, writes it to ai-sdk-install-temp.toml, configures SLT for the selected update site, and installs via SLT.

Usage:
  gavel sdk install [flags]

Flags:
      --site string    SLT update site alias (e.g. ai, daily, unstable, or a custom path). (default "ai")
```

---

## `gavel test`

```
Passing in a test suite JSON file, this operation will exeute the suite and report the results.

Usage:
  gavel test [flags]

Flags:
      --suite string   The test suite JSON file to execute. (required)
```

---

## `gavel version`

```
Print the Gavel release version embedded in this binary.

Usage:
  gavel version [flags]
```

---

## Related documentation

- **[README.md](../README.md)** — project overview, `./g` script, GitHub Action, developer setup.
- **[doc/benchmark_contribution.md](./benchmark_contribution.md)** — authoring suite JSON files.
