[![Gavel Build](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/gavel.yml/badge.svg)](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/gavel.yml)

# GAVEL - GenAi Validation and Evalution of Lllms

This repo is the implementation following the
[design document on confluence](https://confluence.silabs.com/spaces/WirelessToolsTeam/pages/762994952/Project+GAVEL).

## Table of contents

- [GAVEL - GenAi Validation and Evalution of Lllms](#gavel---genai-validation-and-evalution-of-lllms)
- [Developer setup](#developer-setup)
- [Repo organization](#repo-organization)
- [Use as a Github action](#use-as-a-github-action)
  - [What it does](#what-it-does)
  - [Inputs](#inputs)
  - [Minimal example](#minimal-example)
  - [Permissions](#permissions)
  - [Skipping the download (cache or pre-seeded binary)](#skipping-the-download-cache-or-pre-seeded-binary)
  - [Runner prerequisites summary](#runner-prerequisites-summary)
  - [Limitations](#limitations)

## Developer setup

1. You need go toolchain installed. Please follow the [public instructions](https://go.dev/doc/install) on how to do that.
2. You need to be able to run `./g` script. Example: `./g --help`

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

3. If you wish to build and run main gavel application directly, without the `./g` script, you can do `cd src` and then run `go run .`:

```
[~/git/gavel (main)]$ cd src
[~/git/gavel/src (main)]$ go run .
Gavel.
```

4. Without AI setup, all you can run is a "dummy" agent, which is there for testing only. You can run example via:

```
[~/git/gavel (main)]$ ./g run -- test --suite ./test/basic-q-and-a-suite.json  --agent dummy
🛠️  Building 'gavel' in ../src for local platform => /home/timotej/git/gavel/dist/gavel-0.0.1
Running /home/timotej/git/gavel/dist/gavel-0.0.1, in directory /home/timotej/git/gavel with args: [test --suite ./test/basic-q-and-a-suite.json --agent dummy]
📖 Loading suite from ./test/basic-q-and-a-suite.json
🔎 Running test 1 of 5
👉 Sending a question to agent 'Dummy':
🤖 <<< START OF CONTENT SENT TO LLM >>> 🤖
  🔸Are you a real human being?
🛸 <<< END OF CONTENT SENT TO LLM >>> 🛸
👈 Received an answer from agent 'Dummy':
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

The action ensures a Gavel release binary is available in the **current working directory** of the step, then executes it **with no command-line arguments**.

1. **Presence check (skip download).** Before touching the network, the script looks for an existing binary in the step’s working directory:
   - On Windows runners: `gavel.exe`
   - On Linux and macOS runners: `gavel`
     If that file exists, the action prints `Gavel is already present.` and does not download or extract anything.

2. **Download (only when the binary is missing).** If the binary is not present:
   - The runner must have the [GitHub CLI](https://cli.github.com/) (`gh`) on `PATH`. GitHub-hosted runners include it; self-hosted runners must install it for this path.
   - The action maps `RUNNER_OS` and `RUNNER_ARCH` to a release zip asset on **`SiliconLabsSoftware/gavel`** (the action always pulls releases from that repository, not from the workflow’s caller repository).
   - It runs `gh release download` with a pattern `gavel-*-<platform>.zip`, expects exactly one matching file, extracts it into the current directory, and deletes the zip.

3. **Run.** The action runs `./gavel.exe` on Windows if `gavel.exe` exists; otherwise it runs `chmod +x gavel` and `./gavel`. With no arguments, the Gavel binary prints its banner and a pointer to `gavel --help`; it does not run a test suite by itself. To pass subcommands or flags (for example `test`), call the binary from your own workflow step after checkout or cache restore instead of relying on this action alone, or fork and extend the action.

Supported runner combinations match the published release assets: Linux x64/ARM64, Windows x64/ARM64 (same Windows zip), macOS x64/ARM64. Other `RUNNER_OS`/`RUNNER_ARCH` pairs cause the step to fail with an explicit error.

### Inputs

| Input      | Required | Description                                                                                                                                                                                                                                                                                                                                                 |
| ---------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `gh_token` | Yes      | Token passed to `gh` as `GH_TOKEN`. Must allow reading release assets from `SiliconLabsSoftware/gavel` when a download is performed. In many workflows, `${{ secrets.GITHUB_TOKEN }}` is sufficient for **public** releases on github.com. Private releases or enterprise setups may need a token with `contents: read` (or equivalent) on that repository. |

The input is declared required so callers always pass a token; if the binary is already present, `gh` is not invoked and the token is unused for that run.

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

- **No arguments:** The action always invokes the binary with zero arguments. Use a separate `run:` step if you need `gavel test …` or other subcommands.
- **Working directory:** The presence check and extraction both use the composite step’s current directory. Set `defaults.run.working-directory` or the step’s `working-directory` if your layout requires it.
- **Release source:** Assets always come from `SiliconLabsSoftware/gavel` on GitHub, not from the repository that hosts the workflow.
