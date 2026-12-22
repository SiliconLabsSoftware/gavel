# Contributing to Gavel

Thank you for taking the time to improve this project.

Full Silicon Labs open-source contribution rules (signed commits, CLA, branch naming, PR expectations) are in [`.github/CONTRIBUTING.md`](.github/CONTRIBUTING.md). See also [LICENSE.md](./LICENSE.md), [CLA.md](./CLA.md), and [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md).

## How to contribute
**Fork this repository and open pull requests when your changes are ready.**  
We do not accept direct pushes from outside maintainers. The usual flow is:

1. **Fork** the repo on GitHub into your account.
2. **Clone** your fork and add this repo as `upstream` if you want to sync often:
   ```bash
   git remote add upstream https://github.com/SiliconLabsSoftware/gavel.git
   ```
3. **Create a branch** from the default branch (for example `main`) with a short, descriptive name.
4. **Make your changes** in focused commits; keep each pull request scoped to one logical change when possible.
5. **Run checks locally** (build and tests—see below) so CI is more likely to stay green on the first try.
6. **Open a pull request** from your fork’s branch into this repository’s default branch. Describe what you changed and why. Link any related issue if there is one.
7. **Respond to review feedback** with additional commits or amendments as needed.

Maintainers will review and merge when the change looks good and checks pass.

## Before you start coding

- For larger or ambiguous work, consider **opening an issue first** to agree on direction and avoid throwaway effort.
- Read **[README.md](./README.md)** (especially **Developer setup** and **Repo organization**).
- If you use AI tooling on this codebase, **[AGENTS.md](./AGENTS.md)** summarizes layout, commands, and conventions we expect contributions to follow.

## Local development

- Install [Go](https://go.dev/doc/install) as described in the README.
- Prefer the **`./g`** script from the repository root for build and test flows (see README examples).
- A minimal check without configuring a real agent:
  ```bash
  ./g run -- test --suite ./test/basic-q-and-a-suite.json --agent unthinking
  ```

## Pull request guidelines

- **Product behavior** belongs in the repo-root module; **`src-dev/`** is for dev/CI tooling only.
- Match existing **style, error handling, and structure** in the files you touch.
- If you change **[`action.yml`](./action.yml)**, verify it still matches the **“Use as a Github action”** section in the README.
- **Do not** commit secrets, large generated artifacts, or unrelated refactors.

## Licensing your contribution

Contributions are under the [Zlib License](./LICENSE.md). New contributors must sign the Silicon Labs [Contributor License Agreement](https://github.com/SiliconLabsSoftware/agreements-and-guidelines/blob/main/contributor_license_agreement.md) (see [CLA.md](./CLA.md)).
