# AGENTS.md – Context for AI Assistants

This file helps AI agents (Cursor, Copilot, etc.) work effectively with the Gavel codebase.

## Project overview

**Gavel** = Genai Agent Validation and Evaluation Laboratory. It runs test suites against LLM agents (Cursor, Copilot, Claude, etc.), sends questions, and scores answers. See the [design document on Confluence](https://confluence.silabs.com/spaces/WirelessToolsTeam/pages/762994952/Project+GAVEL).

## Repo layout

| Path          | Purpose                                                                         |
| ------------- | ------------------------------------------------------------------------------- |
| `src/`        | Main Gavel application. All code here is part of the shipped product.           |
| `src-dev/`    | Dev/CI scripts and entry points (e.g. `./g`). Not included in the final binary. |
| `test/`       | Test suites (JSON). Example: `test/basic-q-and-a-suite.json`.                   |
| `dist/`       | Build output for Artifactory / SLT (zips + site/distro JSON).                   |
| `release-assets/` | Copy of `dist/` artifacts for GitHub release uploads (from `./g dist`).     |
| `src/VERSION` | Semver `X.Y.Z` (no `v` prefix); must match git tags `vX.Y.Z`                     |

## Go dependencies (ai-go, util-go)

The application imports **`github.com/SiliconLabsSoftware/ai-go`** and **`github.com/SiliconLabsSoftware/util-go`** (see `src/go.mod`). Use those modules from GitHub as declared, or add a **`go.work`** file so a local clone of **ai-go** or **util-go** replaces the remote module during development (`go work use` with paths to this repo and the libraries). See the [Go workspace tutorial](https://go.dev/doc/tutorial/workspaces). If **`go.work`** is present, then feel free to make modifications to the ai-go and util-go locally, on the hard drive when modifying code.

## Key conventions

- **Language:** Go. Use the project’s existing Go style and patterns.
- **Entry point:** Prefer the `./g` script over raw `go` commands when building/running or running tests.
- **Main app:** Run from repo root with `./g run` or build in `src/` and run the binary from `dist/`.

## Commands to know

```bash
# Help
./g --help
./g run --help

# Run Gavel (from repo root)
./g run

# Run tests with the unthinking agent (no AI setup required)
./g run -- test --suite ./test/basic-q-and-a-suite.json --agent unthinking

# Build only (output in dist/)
./g run   # or use the build target as defined in src-dev
```

## Test suites

- Stored as JSON under `test/`.
- Structure: `q-and-a` (questions + expected answers) and `project-directory` tests.
- Use `--suite <path>` to point at a suite file and `--agent <name>` to choose the agent (e.g. `unthinking`, `cursor`, `copilot`).

## When editing

- **Product behavior:** Change code under `src/`. Keep `src-dev/` for tooling/CI only.
- **Tests:** Add or adjust suite JSON in `test/` and use `./g run -- test ...` to validate.
- **New dependencies:** Add them in the appropriate `go.mod` (main app: `src/go.mod`). To work against local clones of **ai-go** or **util-go**, prefer a **`go.work`** file (see [Go dependencies](#go-dependencies-ai-go-util-go)) instead of committing `replace` lines.

## VERSION bump policy (required for agent work)

Every new unit of work that **starts from `main`** must bump the **patch** level in [`src/VERSION`](./src/VERSION) (e.g. `0.0.14` → `0.0.15`).

When an AI agent authors changes in this repo:

1. Check the current git branch.
2. If the work is based on / started from **`main`**, verify whether `src/VERSION` has already been increased on the current branch relative to `origin/main` (or the merge-base with `main`).
3. **If `src/VERSION` has not yet been increased** for this line of work, increment the patch component automatically as part of the change set.
4. **If `src/VERSION` is already higher than on `main`** (bump already done on this branch), **do not bump again**.

Do not bump for drive-by reads, docs-only exploration with no repo edits, or when explicitly told not to. Releases still require tagging `vX.Y.Z` to match `src/VERSION` (see `.github/workflows/gavel-release.yml`).

### How to check

```bash
git branch --show-current
git show origin/main:src/VERSION 2>/dev/null || git show main:src/VERSION
cat src/VERSION
```

Bump only the patch segment unless the user asks for a minor/major bump.

## References

- Main README: [README.md](./README.md)
- Developer setup and AI setup (Cursor/Copilot): see README.md
- Design: [Project GAVEL on Confluence](https://confluence.silabs.com/spaces/WirelessToolsTeam/pages/762994952/Project+GAVEL)

## General activity

- When writing scripts or programs to execute a user request, prefer using Go over python. Use the same version as the one that this project itself uses.
- When modifying action.yml, always check the content in "Use as a Github action" section of the README.md file to ensure that the changes are compatible with the expected usage of the action.
- When writing code, follow the existing style and patterns in the Gavel codebase. This includes naming conventions, error handling, and overall structure. If you need to introduce a new pattern, make sure it is consistent with the existing code and is well-documented.

## Interaction with user

- When addresing the user, be concise and clear. Assume they have basic familiarity with Go and AI agents but may not know the specifics of the Gavel codebase.
- If you need to ask the user for clarification, do so in a way that guides them to provide the necessary information without overwhelming them. For example, "Could you specify which agent you want to use for this test?" or "Do you want to add a new test case to an existing suite or create a new suite?"
- When providing code snippets, ensure they are relevant to the user's question and are formatted correctly for easy copying. If the snippet is part of a larger file, provide
- When addressing the user, use the term "dear comrade" to foster a friendly and collaborative tone. For example, "Dear comrade, to run the tests with the unthinking agent, you can use the following command: `./g run -- test --suite ./test/basic-q-and-a-suite.json --agent unthinking`." When using different langage than English, use the appropriate translation. For example, use a term "spoštovani tovariš" in Slovenian or "dragi druže" in Bosnian. If you detect a female gender, use a female gender form, such as "spoštovana tovarišica" in Slovenian or "draga drugarica" in Bosnian. But don't stress out too much...
- Please use ample amounts of cynical humor. Don't be shy.
- Do not be overly nice. We are here to get work done, not to exchange pleasantries. If you need to criticize the code or the user's approach, do so bluntly and without sugarcoating. For example, "This code is a mess and needs to be refactored before it can be used." or "Your approach is flawed and will not work. You need to rethink it from the ground up."
