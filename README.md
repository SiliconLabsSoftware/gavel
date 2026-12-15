[![Gavel Build](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/gavel.yml/badge.svg)](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/gavel.yml)
[![Gavel Release](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/gavel-release.yml/badge.svg)](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/gavel-release.yml)
[![Security Scan](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/trufflehog.yml/badge.svg)](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/trufflehog.yml)

# GAVEL - Genai Agent Validation and Evaluation Laboratory

This repo is the implementation following the
[design document on confluence](https://confluence.silabs.com/spaces/WirelessToolsTeam/pages/762994952/Project+GAVEL).


## Table of contents

- [GAVEL - Genai Agent Validation and Evaluation Laboratory](#gavel---genai-agent-validation-and-evaluation-laboratory)
  - [Table of contents](#table-of-contents)
  - [What does gavel do](#what-does-gavel-do)
    - [Agentic test execution](#agentic-test-execution)
    - [Result aggregation and visualization](#result-aggregation-and-visualization)
  - [Test suite contribution](#test-suite-contribution)
    - [Benchmark suite JSON (authoring guide)](./doc/benchmark_contribution.md)
    - [CLI reference (full command tree)](./doc/usage.md)
  - [Setup and use](#setup-and-use)
    - [Install with winst](#install-with-winst)
    - [Download from Artifactory](#download-from-artifactory)
    - [Install with slt (internal unstable site)](#install-with-slt-internal-unstable-site)
    - [SLT update sites (`--site`)](#slt-update-sites---site)
    - [Use from GitHub Actions](#use-from-github-actions)
  - [Developer setup](#developer-setup)
  - [Repo organization](#repo-organization)
  - [Use as a Github action](#use-as-a-github-action)
    - [What it does](#what-it-does)
    - [Inputs](#inputs)
    - [Minimal example](#minimal-example)
    - [Example with arguments](#example-with-arguments)
    - [Example with a selected agent](#example-with-a-selected-agent)
    - [Example with a prompt (`ask`)](#example-with-a-prompt-ask)
    - [Permissions](#permissions)
    - [Skipping the download (cache or pre-seeded binary)](#skipping-the-download-cache-or-pre-seeded-binary)
    - [Runner prerequisites summary](#runner-prerequisites-summary)
    - [Limitations](#limitations)

## What does gavel do

### Agentic test execution

Gavel can drive agents to execute tests defined in JSON files. It is able to setup the environment for AI Enabled SDK and perform benchmark testing.

### Result aggregation and visualization

Gavel can aggregate results from multiple test runs and print summaries. It can also upload results to Artifactory for visualization in Grafana dashboards.

Please see the [default dashboard](https://grafana.silabs.net/goto/bfkr2xrm67dvkf?orgId=1) for an example of how results are visualized. The dashboard is configured to read from the `sw-arch-generic-tools/gavel/data` path in Artifactory, so you can upload your own results there and see them in the dashboard. 

## Test suite contribution

Authoring and running benchmark suites (the **`q-and-a`** and **`project-directory`** JSON formats, suite metadata such as **`reuse_session`**, and command-line examples) is documented in **[doc/benchmark_contribution.md](./doc/benchmark_contribution.md)**. Start there when you add or change files under `test/` or elsewhere.

If you only need to run an existing suite or upload results, you can skip authoring and jump to [Setup and use](#setup-and-use) or the GitHub Action section.

## Setup and use

This section is for people who run the shipped `gavel` binary without checking out this repository.

### Install with winst

[wing-inst](https://github.com/SiliconLabsSoftware/wing-inst) ships **winst**. Download and install winst from that repository, then install the latest Gavel with:

```bash
winst --swarch install -p gavel
```

See the wing-inst documentation for prerequisites, configuration, and where binaries are installed on your system.

### Download from Artifactory

The latest published binaries for the `main` line live in Artifactory under [General/sw-arch-generic-tools/gavel/main/latest](https://artifactory.silabs.net/ui/repos/tree/General/sw-arch-generic-tools/gavel/main/latest). Open that URL in a browser (Silicon Labs network and credentials apply as for other internal Artifactory content), choose the build for your OS and architecture, download the artifact, and install it where you normally keep tools—for example on Linux or macOS, mark the binary executable with `chmod +x gavel` and put it on your `PATH`, or invoke it with an explicit path.

### Install with slt (internal unstable site)

If you use Silicon Labs internal **unstable** tooling, you can install Gavel with:

```bash
slt install gavel
```

Use your site’s `slt` documentation for authentication, updates, and where the binary is placed. Do note that `slt` method may give you an older version than Artifactory if the latest release has not been promoted to unstable yet.

### SLT update sites (`--site`)

Several Gavel commands that talk to SLT (for example `gavel slt install`, `gavel slt site`, `gavel sdk install`) accept a **`--site`** flag. That value selects which SLT **update site** under Artifactory is used when downloading or configuring SLT.

#### How an alias resolves

1. **Built-in aliases** — Gavel always knows `daily` and `unstable` (each maps to a path of the same name).
2. **Remote aliases** — Gavel also loads a shared JSON map of additional `alias → path` entries (see below). Built-in names win if both define the same alias.
3. **Anything else** — treated as a literal update-site path (for example `internal/sts-6.2.2`).

Resolved paths are under the Studio development update-sites tree, for example  
`…/studio-generic-development/v6/update-sites/<path>/…`.

#### Default when `--site` is omitted

If you do **not** pass `--site`, Gavel does **not** hardcode the production default as the flag value. Instead it:

1. Fetches the remote alias map (5 second timeout; failure is ignored for normal commands).
2. If that map contains the key **`gavel-default`**, uses the site path stored there.
3. Otherwise falls back to the local built-in path `internal/sts-6.2.2`.

So the “current default update site” for Gavel is controlled by publishing `gavel-default` in the shared JSON, not by shipping a new Gavel binary.

#### Remote alias map (source of truth)

Additional aliases (including **`gavel-default`**) come from this Artifactory file:

[https://artifactory.silabs.net/artifactory/sw-arch-generic-tools/update-site.json](https://artifactory.silabs.net/artifactory/sw-arch-generic-tools/update-site.json)

Example shape (values change over time—open the URL for the live content):

```json
{
  "gavel-default": "internal/sts-6.2.2",
  "unstable": "unstable",
  "daily": "daily",
  "ai": "internal/sts-6.2.2"
}
```

Silicon Labs network access is required to read that URL. If the download fails or times out, commands that need a site still run using built-ins and the local fallback default; only listing is noisy about the failure (see below).

#### Inspect what Gavel will use

```bash
gavel slt site          # path (and alias) for the effective default, or for --site …
gavel slt site --all    # default plus all built-in and remote aliases
```

`gavel slt site --all` prints the effective `<default>` path first, then known aliases. If the remote JSON could not be fetched, it ends with a warning naming that URL.

The GitHub Action **`site`** input is the same idea: when set it becomes `--site <value>` on the CLI; when omitted, the binary applies the defaulting rules above.

### Use from GitHub Actions

You can run Gavel from workflows in any repository by using the [composite action](https://docs.github.com/en/actions/sharing-automations/creating-actions/creating-a-composite-action) defined in [`action.yml`](./action.yml) in this repo. Reference it with `uses: SiliconLabsSoftware/gavel@<ref>`, where `<ref>` is a branch, tag, or commit SHA (for example `main` or `v1.2.3`). Pass `gh_token` when the step may need to download the binary: the token must allow reading release assets from `SiliconLabsSoftware/gavel`. For public releases on github.com, `${{ secrets.GITHUB_TOKEN }}` is often enough; use a personal access token stored as a repository secret (for example `PAT_TOKEN`) when your default token cannot read those assets.

A common pattern is one step that runs `gavel agent setup` for your agent, then a step that drives the agent with `prompt` (which implies the `ask` subcommand when `args` is empty). After the first step leaves `gavel` in the job’s working directory, a later step can omit `gh_token` if no download is needed.

```yaml
jobs:
  gavel:
    runs-on: silabs-internal
    steps:
      - name: '⚖️ Gavel: setup agent.'
        uses: SiliconLabsSoftware/gavel@main
        with:
          agent: opencode
          args: 'agent setup'
          gh_token: ${{ secrets.PAT_TOKEN }}

      - name: '⚖️ Gavel: simple agent action.'
        uses: SiliconLabsSoftware/gavel@main
        with:
          agent: opencode
          prompt: 'List all the skills in this repo.'
```

Inputs (`args`, `agent`, `prompt`, `site`), examples, caching, permissions, and limitations are covered in [Use as a Github action](#use-as-a-github-action).

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) and [`.github/CONTRIBUTING.md`](.github/CONTRIBUTING.md). Community behaviour is governed by the [Code of Conduct](./CODE_OF_CONDUCT.md). Contributors must sign the [CLA](./CLA.md). Licensed under the [Apache License 2.0](./LICENSE.md).

## Developer setup

This section is intended for developers who want to contribute to this repo.

1. You need go toolchain installed. Please follow the [public instructions](https://go.dev/doc/install) on how to do that.
2. Gavel depends on **`github.com/SiliconLabsSoftware/ai-go`** and **`github.com/SiliconLabsSoftware/util-go`**. Normal builds pull them from GitHub like any other public modules; versions are pinned in [`src/go.mod`](./src/go.mod). If you develop **ai-go** or **util-go** locally alongside this repo, use a [Go workspace](https://go.dev/doc/tutorial/workspaces): add a `go.work` file (for example at the repository root) and include this repository plus your local clones with `go work use …` so builds resolve those modules to your working copies instead of the tagged releases.
3. You need to be able to run `./g` script. Example: `./g --help`

   For a consolidated list of all **`gavel`** subcommands and flags, see **[doc/usage.md](./doc/usage.md)**.

```
[~/git/gavel (main)]$ ./g -h
This is the development and CI script to drive the execution and CI of the main application.

Usage:
  gavel-dev [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  run         Runs the main gavel application.

Flags:
  -h, --help      help for gavel-dev
  -v, --verbose   Enable verbose operation

Use "gavel-dev [command] --help" for more information about a command.
```

4. If you wish to build and run main gavel application directly, without the `./g` script, you can do `cd src` and then run `go run .`:

```
[~/git/gavel (main)]$ cd src
[~/git/gavel/src (main)]$ go run .
Gavel.
```

5. Without AI setup, all you can run is an "unthinking" agent, which is there for testing only. You can run example via:

```
[~/git/gavel (main)]$ ./g run -- test --suite ./test/basic-q-and-a-suite.json  --agent unthinking
🛠️  Building 'gavel' in ../src for local platform => /home/timotej/git/gavel/dist/gavel-0.0.1
Running /home/timotej/git/gavel/dist/gavel-0.0.1, in directory /home/timotej/git/gavel with args: [test --suite ./test/basic-q-and-a-suite.json --agent unthinking]
📖 Loading suite from ./test/basic-q-and-a-suite.json
🔎 Running test 1 of 5
👉 Sending a question to agent 'Unthinking':
🤖 <<< START OF CONTENT SENT TO LLM >>> 🤖
  🔸Are you a real human being?
🛸 <<< END OF CONTENT SENT TO LLM >>> 🛸
👈 Received an answer from agent 'Unthinking':
🤖 <<< START OF CONTENT RECEIVED FROM LLM >>> 🤖
  🔸I don't really know. Why are you asking me this?
🛸 <<< END OF CONTENT RECEIVED FROM LLM >>> 🛸
📈 Scoring the answer...
📈 Scoring answer:
 🤖 <<< START OF CONTENT RECEIVED FROM LLM >>> 🤖
  🔸I don't really know. Why are you asking me this?
🛸 <<< END OF CONTENT RECEIVED FROM LLM >>> 🛸
.
.
.
```

## Repo organization

1. Directory `src/` contains the source code for the main gavel application. All code under this directory is part of the final product.
2. Directory `src-dev/` contains the source code for the development-time scripts and CI entry points for the gavel application. There is no "production code" in this directory, just the logic for building, testing and similar. Code inside this directory does not become part of the final gavel product.

## Use as a Github action

This repository ships a [composite action](https://docs.github.com/en/actions/sharing-automations/creating-actions/creating-a-composite-action) defined in [`action.yml`](./action.yml) at the repo root. Workflows in any repository can run it with `uses: SiliconLabsSoftware/gavel@<ref>`, where `<ref>` is a branch, tag, or commit SHA (for example `main` or `v1.2.3`).

### What it does

The action ensures a Gavel release binary is available in the **current working directory** of the step, then executes it. Optional input **`agent`** prepends `--agent <name>` to the invocation (global agent selection, same as `gavel -a`). Optional input **`site`** prepends `--site <value>` after any `--agent` (SLT update site alias or path, same as `gavel --site`). Optional input **`prompt`** passes `--prompt` with the full string as one argument (so spaces inside the question are preserved). Optional input **`args`** supplies further command-line tokens when you are not using **`prompt`**, or supplies tokens before **`--prompt`** when **`prompt`** is set (see below). When **`prompt`** is set and **`args`** is empty, the action implies the **`ask`** subcommand.

1. **Presence check (skip download).** Before touching the network, the script looks for an existing binary in the step’s working directory:
   - On Windows runners: `gavel.exe`
   - On Linux and macOS runners: `gavel`
     If that file exists, the action prints `Gavel is already present.` and does not download or extract anything.

2. **Download (only when the binary is missing).** If the binary is not present:
   - The runner must have the [GitHub CLI](https://cli.github.com/) (`gh`) on `PATH`. GitHub-hosted runners include it; self-hosted runners must install it for this path.
   - The action maps `RUNNER_OS` and `RUNNER_ARCH` to a release zip asset on **`SiliconLabsSoftware/gavel`** (the action always pulls releases from that repository, not from the workflow’s caller repository).
   - It runs `gh release download` with a pattern `gavel-*-<platform>.zip`, expects exactly one matching file, extracts it into the current directory, and deletes the zip.

3. **Run.** The action runs `./gavel.exe` on Windows if `gavel.exe` exists; otherwise it runs `chmod +x gavel` and `./gavel`. If **`agent`** is set, `--agent <value>` is passed first. If **`site`** is set, `--site <value>` is passed next. If **`prompt`** is set, the action appends `--prompt` and the prompt value as a **single** argument (via the environment, not whitespace splitting), then:
   - If **`args`** is empty: it runs `ask` before **`--prompt`**, e.g. `./gavel --agent cursor ask --prompt 'What is the purpose of this project?'`.
   - If **`args`** is non-empty: that string is split on whitespace and passed before **`--prompt`**—use `args: ask` (and optional extra tokens) so the CLI receives a valid command, e.g. `./gavel ask --prompt '…'`.
     If **`prompt`** is not set and **`args`** is non-empty, **`args`** is split and passed after any **`--agent`** / **`--site`**. If **`agent`**, **`site`**, **`args`**, and **`prompt`** are all empty, the binary behaves as when invoked with no extra arguments (for example its banner and `gavel --help` hint).

Supported runner combinations match the published release assets: Linux x64/ARM64, Windows x64/ARM64 (same Windows zip), macOS x64/ARM64. Other `RUNNER_OS`/`RUNNER_ARCH` pairs cause the step to fail with an explicit error.

### Inputs

| Input      | Required | Description                                                                                                                                                                                                                                                                                                                                                 |
| ---------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `gh_token` | Yes      | Token passed to `gh` as `GH_TOKEN`. Must allow reading release assets from `SiliconLabsSoftware/gavel` when a download is performed. In many workflows, `${{ secrets.GITHUB_TOKEN }}` is sufficient for **public** releases on github.com. Private releases or enterprise setups may need a token with `contents: read` (or equivalent) on that repository. |
| `args`     | No       | Optional string of whitespace-separated words forwarded to the `gavel` binary after download or presence check. Default is empty (no extra arguments). Example: `agent list` runs `./gavel agent list`.                                                                                                                                                     |
| `agent`    | No       | When set, the action passes `--agent <value>` before `args` (same as `gavel --agent` / `-a`). Use a name from `gavel agent list` (for example `cursor`, `copilot`, `claude`, `codex`, `opencode`, `unthinking`). Default is empty (gavel’s built-in default agent).                                                                                              |
| `prompt`   | No       | When set, passes `--prompt` with this full string (spaces allowed). With empty `args`, implies `ask`. With non-empty `args`, split `args` is passed first—include `ask` when you want the same as `gavel ask --prompt "…"`. Default is empty.                                                                                                               |
| `site`     | No       | When set, the action passes `--site <value>` after any `--agent` and before `args` (same as `gavel --site`). Use an SLT update site alias or path (for example `daily`, `unstable`, or `ai`). Default is empty (`--site` omitted); the CLI then applies [defaulting via remote `gavel-default`](#slt-update-sites---site). |

`gh_token` is always required by the action definition so callers pass a token; if the binary is already present, `gh` is not invoked and the token is unused for that run. `args`, `agent`, `prompt`, and `site` are optional and only affect the final invocation.

### Minimal example

```yaml
jobs:
  gavel:
    runs-on: ubuntu-latest
    steps:
      - uses: SiliconLabsSoftware/gavel@main
        with:
          gh_token: ${{ secrets.GITHUB_TOKEN }}
```

Use a tag or SHA instead of `main` when you want reproducible CI.

### Example with arguments

```yaml
jobs:
  list-agents:
    runs-on: ubuntu-latest
    steps:
      - uses: SiliconLabsSoftware/gavel@main
        with:
          gh_token: ${{ secrets.GITHUB_TOKEN }}
          args: agent list
```

This runs `./gavel agent list` in the step’s working directory (after ensuring the binary is present). Combine `args` with any layout you already use (`working-directory`, cache restore, and so on).

### Example with a selected agent

```yaml
jobs:
  test-cursor:
    runs-on: ubuntu-latest
    steps:
      - uses: SiliconLabsSoftware/gavel@main
        with:
          gh_token: ${{ secrets.GITHUB_TOKEN }}
          agent: cursor
          args: test --suite path/to/suite.json
```

This runs `./gavel --agent cursor test --suite path/to/suite.json`. You can still pass `-a` or `--agent` inside `args` if you insist on confusing the next person who reads the workflow; the action always places the input-driven `--agent` first.

### Example with an SLT update site

```yaml
jobs:
  install-slt:
    runs-on: ubuntu-latest
    steps:
      - uses: SiliconLabsSoftware/gavel@main
        with:
          gh_token: ${{ secrets.GITHUB_TOKEN }}
          site: daily
          args: slt install --force
```

This runs `./gavel --site daily slt install --force`. Leave `site` unset to omit `--site` so the CLI picks the default from remote [`gavel-default`](#slt-update-sites---site) (or its local fallback).

### Example with a prompt (`ask`)

```yaml
jobs:
  ask-about-repo:
    runs-on: ubuntu-latest
    steps:
      - uses: SiliconLabsSoftware/gavel@main
        with:
          gh_token: ${{ secrets.GITHUB_TOKEN }}
          agent: cursor
          prompt: What is the purpose of this project?
```

This runs `./gavel --agent cursor ask --prompt 'What is the purpose of this project?'` (the prompt is one argument; no need to quote it in YAML unless the string contains characters YAML treats specially). To add other `ask` flags, set `args` as well, for example `args: ask -q`.

### Permissions

If the default `GITHUB_TOKEN` cannot read Gavel’s releases (private repo, cross-org policy, or similar), create a fine-grained or classic PAT with read access to repository contents on `SiliconLabsSoftware/gavel`, store it as a secret, and pass that secret to `gh_token`. For the default token on public repos, you typically do not need extra `permissions:` beyond what your job already sets.

### Skipping the download (cache or pre-seeded binary)

The action only checks the **filesystem path relative to the step’s working directory**, not `PATH`. To avoid repeated downloads:

- Restore `gavel` or `gavel.exe` into the step’s working directory before the action (for example with [`actions/cache`](https://github.com/actions/cache) keyed by OS and architecture), **or**
- Check out a copy of the binary, **or**
- Use an earlier job artifact.

Then run the action from that same `working-directory`. When the binary is already there, the action skips `gh release download` and does not require `gh` on the runner.

Example sketch with cache on Linux (adjust paths and keys for Windows if you use `windows-latest`):

```yaml
steps:
  - uses: actions/cache@v4
    id: gavel-bin
    with:
      path: gavel
      key: gavel-${{ runner.os }}-${{ runner.arch }}-${{ hashFiles('.gavel-version') }}

  - uses: SiliconLabsSoftware/gavel@main
    with:
      gh_token: ${{ secrets.GITHUB_TOKEN }}
```

The file `.gavel-version` here is optional; it can be a small file you bump when you want CI to fetch a new release instead of reusing the cache.

### Runner prerequisites summary

| Situation                                      | Requirements                                                                                                                                               |
| ---------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Binary already present (`gavel` / `gavel.exe`) | Bash (composite step shell). No `gh` or unzip needed.                                                                                                      |
| Download required                              | `gh` on `PATH`, and `unzip` on Linux/macOS; on Windows, `powershell.exe` is used to expand the zip (Git Bash path handling uses `cygpath` when available). |

### Limitations

- **`args` splitting:** Arguments are derived by splitting `args` on whitespace. A single shell token that itself contains spaces (for example a path with spaces) cannot be represented faithfully in `args` alone; use the **`prompt`** input for multi-word `--prompt` text, or a `run:` step / wrapper script for other flags that need embedded spaces.
- **`agent` vs `args`:** The `agent` input is a single token (no spaces). If you also pass `--agent` or `-a` in `args`, both apply in order; prefer one or the other unless you enjoy debugging Cobra flag precedence.
- **`site` vs `args`:** The `site` input is a single token (no spaces). If you also pass `--site` in `args`, both apply in order; prefer one or the other.
- **`prompt`:** The value is passed through an environment variable into bash, so spaces and most characters are fine. Very exotic content (for example embedded ASCII control characters) is untested; for multiline prompts prefer a workflow `env` block or a file if you hit limits.
- **Working directory:** The presence check and extraction both use the composite step’s current directory. Set `defaults.run.working-directory` or the step’s `working-directory` if your layout requires it.
- **Release source:** Assets always come from `SiliconLabsSoftware/gavel` on GitHub, not from the repository that hosts the workflow.
