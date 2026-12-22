# AGENTS.md – Context for AI Assistants

This file helps AI agents (Cursor, Copilot, etc.) work effectively with the Gavel codebase.

## Project overview

**Gavel** = Genai Agent Validation and Evaluation Laboratory. It runs test suites against LLM agents (Cursor, Copilot, Claude, etc.), sends questions, and scores answers.

## Repo layout

| Path          | Purpose                                                                         |
| ------------- | ------------------------------------------------------------------------------- |
| `/` (root)    | Main Gavel application (`main.go`, `cmd/`, `benchmark/`, `go.mod`, `VERSION`).   |
| `src-dev/`    | Dev/CI scripts and entry points (e.g. `./g`). Not included in the final binary. |
| `test/`       | Test suites (JSON). Example: `test/basic-q-and-a-suite.json`.                   |
| `dist/`       | Build output (zips + site/distro JSON).                                         |
| `release-assets/` | Copy of `dist/` artifacts for GitHub release uploads (from `./g dist`).     |
| `VERSION`     | Semver `X.Y.Z` (no `v` prefix); must match git tags `vX.Y.Z`                     |

## Go dependencies (ai-go, util-go)

The application imports **`github.com/SiliconLabsSoftware/ai-go`** and **`github.com/SiliconLabsSoftware/util-go`** (see root `go.mod`). Use those modules from GitHub as declared, or add a **`go.work`** file so a local clone of **ai-go** or **util-go** replaces the remote module during development (`go work use` with paths to this repo and the libraries). See the [Go workspace tutorial](https://go.dev/doc/tutorial/workspaces). If **`go.work`** is present, then feel free to make modifications to the ai-go and util-go locally, on the hard drive when modifying code.

## Key conventions

- **Language:** Go. Use the project’s existing Go style and patterns.
- **Entry point:** Prefer the `./g` script over raw `go` commands when building/running or running tests.
- **Main app:** From repo root, `go build` / `go run .`, or `./g run` / `./g build` (binary also under `dist/`).
- **Module path:** `github.com/SiliconLabsSoftware/gavel` (and `…/gavel-dev` for `src-dev`).

## Commands to know

```bash
# Help
./g --help
./g run --help

# Run Gavel (from repo root)
./g run

# Or build/run the main module directly
go build
./gavel

# Run tests with the unthinking agent (no AI setup required)
./g run -- test --suite ./test/basic-q-and-a-suite.json --agent unthinking

# Build only (output in dist/)
./g build
```

## Test suites

- Stored as JSON under `test/`.
- Structure: `q-and-a` (questions + expected answers) and `project-directory` tests.
- Use `--suite <path>` to point at a suite file and `--agent <name>` to choose the agent (e.g. `unthinking`, `cursor`, `copilot`).

## When editing

- **Product behavior:** Change code at the repo root (`main.go`, `cmd/`, `benchmark/`). Keep `src-dev/` for tooling/CI only.
- **Tests:** Add or adjust suite JSON in `test/` and use `./g run -- test ...` to validate.
- **New dependencies:** Add them in the appropriate `go.mod` (main app: root `go.mod`). To work against local clones of **ai-go** or **util-go**, prefer a **`go.work`** file (see [Go dependencies](#go-dependencies-ai-go-util-go)) instead of committing `replace` lines.

## VERSION bump policy (required for agent work)

Every new unit of work that **starts from `main`** must bump the **patch** level in [`VERSION`](./VERSION) (e.g. `0.0.14` → `0.0.15`).

When an AI agent authors changes in this repo:

1. Check the current git branch.
2. If the work is based on / started from **`main`**, verify whether `VERSION` has already been increased on the current branch relative to `origin/main` (or the merge-base with `main`).
3. **If `VERSION` has not yet been increased** for this line of work, increment the patch component automatically as part of the change set.
4. **If `VERSION` is already higher than on `main`** (bump already done on this branch), **do not bump again**.

Do not bump for drive-by reads, docs-only exploration with no repo edits, or when explicitly told not to. Releases still require tagging `vX.Y.Z` to match `VERSION` (see `.github/workflows/gavel-release.yml`).

### How to check

```bash
git branch --show-current
git show origin/main:VERSION 2>/dev/null || git show main:VERSION
cat VERSION
```

Bump only the patch segment unless the user asks for a minor/major bump.

## References

- Main README: [README.md](./README.md)
- Developer setup and AI setup (Cursor/Copilot): see README.md
- CLI reference: [doc/usage.md](./doc/usage.md)

## General activity

- When writing scripts or programs to execute a user request, prefer using Go over python. Use the same version as the one that this project itself uses.
- When modifying action.yml, always check the content in "Use as a Github action" section of the README.md file to ensure that the changes are compatible with the expected usage of the action.
- When writing code, follow the existing style and patterns in the Gavel codebase. This includes naming conventions, error handling, and overall structure. If you need to introduce a new pattern, make sure it is consistent with the existing code and is well-documented.

## Interaction with user

- Be concise and clear. Assume basic familiarity with Go and AI agents but not with Gavel specifics.
- Ask for clarification when needed without overwhelming the user.
- Prefer direct technical feedback over fluff.
