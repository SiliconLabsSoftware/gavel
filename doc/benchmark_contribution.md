# Contributing benchmark suites (JSON)

Gavel runs **benchmark suites** described as a single JSON document. The loader turns that file into a list of tests: every entry under **`q-and-a`** becomes a question-and-answer benchmark, and every entry under **`project-directory`** becomes a task rooted in a subdirectory next to the suite file. This guide explains how to author those JSON files and how to execute them from the command line.

## Where suite files live

You may place suite JSON anywhere on disk. In this repository, example suites live under **`test/`** (for example `test/basic-q-and-a-suite.json`). When Gavel loads a suite, it records the **directory containing the JSON file** as the suite **root path**. Relative paths inside the suite—especially the `directory` field for project-directory tests—are resolved from that root.

## Top-level suite object

Every suite file is one JSON object. The following top-level keys are supported:

| Key | Required | Meaning |
|-----|----------|---------|
| **`id`** | Recommended | Short identifier for the suite (stored in result metadata and logs). |
| **`description`** | Optional | Human-readable summary of what the suite exercises. |
| **`reuse_session`** | Optional | Boolean. When **`true`**, Gavel asks the configured agent to **reuse one backend session** across the main prompts of successive tests in that suite, starting from the **second** test (the first test always starts a fresh session so agents like Copilot do not inherit a stale working directory from an unrelated prior run). Each Q&A scoring step still uses a **fresh** session so grading stays isolated. When omitted or **`false`**, each test’s main prompt starts a **new** agent session. |
| **`q-and-a`** | Optional* | Array of Q&A test objects (see below). |
| **`project-directory`** | Optional* | Array of project-directory test objects (see below). |
| **`assertions`** | Optional | Array of pass/fail checks run **after** all benchmarks (see [Assertions](#assertions)). |

\*At least one of **`q-and-a`** or **`project-directory`** should be non-empty so the suite actually runs graded tests. Assertion-only suites are also valid. You may include **both** graded arrays in the same file; Gavel runs **all** `q-and-a` entries first, in order, then **all** `project-directory` entries, in order, then **all** `assertions`.

## Q&A suites (`q-and-a`)

Use **`q-and-a`** when you want the agent to answer factual or open-ended questions and have Gavel **score** each answer automatically against a reference string.

Each element of the **`q-and-a`** array is an object with:

| Field | Required | Meaning |
|-------|----------|---------|
| **`label`** | Yes | Stable name for the test (used in logs and result files). |
| **`question`** | Yes | The prompt sent to the agent for that row. |
| **`expected`** | Yes | Reference answer text. The scorer compares the agent’s answer to this; it does not need to match verbatim, but should describe the outcome you want. |

**Execution flow (conceptually):** Gavel sends the **`question`** to the agent, receives an answer, then sends a separate **grading** prompt (built by Gavel) so the agent returns a numeric score. Your JSON only supplies the question and expected text; you do not author the scoring prompt yourself.

### Minimal `q-and-a` example

```json
{
  "id": "my-knowledge-suite",
  "description": "Smoke checks for general knowledge.",
  "reuse_session": false,
  "q-and-a": [
    {
      "label": "capital-france",
      "question": "What is the capital of France?",
      "expected": "Paris"
    }
  ]
}
```

## Project-directory suites (`project-directory`)

Use **`project-directory`** when the agent should work **inside a concrete folder** next to the suite file (for example a small sample project you ship beside the JSON). The runner sends a single task prompt that tells the agent to inspect the **current working directory** (set to `root / directory` from the JSON).

Each element of the **`project-directory`** array is an object with:

| Field | Required | Meaning |
|-------|----------|---------|
| **`label`** | Yes | Stable name for the test. |
| **`directory`** | Yes | Path relative to the suite file’s directory (the suite root). The agent process uses this folder as its working directory for that test. |
| **`question`** | Yes | Instructions for what the agent should do in that directory. |
| **`expected`** | Yes | Array of expectation objects (see below). After the agent finishes, Gavel reads each file and asks the grading agent to score how well the contents match the expectations. |

Each object inside **`expected`** has:

| Field | Required | Meaning |
|-------|----------|---------|
| **`file`** | Yes | Path to a file under the test `directory` (often a relative path) that the change should touch. |
| **`changes`** | Yes | Natural-language description of what should change or hold true for that file. |

### Minimal `project-directory` example

Assume the suite file is `test/my-suite.json` and a folder `test/demo-app/` exists with source files inside it.

```json
{
  "id": "my-repo-task",
  "description": "Fix the sample app next to this suite file.",
  "reuse_session": true,
  "project-directory": [
    {
      "label": "fix-readme",
      "directory": "demo-app",
      "question": "Update README.md so it mentions Gavel.",
      "expected": [
        {
          "file": "README.md",
          "changes": "README should mention Gavel in the introduction."
        }
      ]
    }
  ]
}
```

## Combining both kinds in one file

A single JSON document may list **`q-and-a`** and **`project-directory`** together. Execution order is deterministic: **all Q&A rows first**, then **all project-directory rows**, each block in array order, then **all assertions**.

## Assertions

Assertions are **binary pass/fail** checks that run **after** every graded benchmark in the suite. They do not produce a 1–10 score. Failed assertions are recorded in the suite result JSON. With **`--stop-on-error`**, a failed assertion stops the suite (low LLM grades alone do not).

Each element of the **`assertions`** array is an object with a **`type`**, a **`label`**, and type-specific fields.

### `file-exists`

| Field | Required | Meaning |
|-------|----------|---------|
| **`type`** | Yes | `"file-exists"` |
| **`label`** | Yes | Stable name for the assertion. |
| **`file`** | Yes | Path relative to the suite root. Passes if the path exists and is a regular file (not a directory). |

### `execute-success`

| Field | Required | Meaning |
|-------|----------|---------|
| **`type`** | Yes | `"execute-success"` |
| **`label`** | Yes | Stable name for the assertion. |
| **`directory`** | Yes | Working directory relative to the suite root. |
| **`command`** | Yes | Shell command (`sh -c`). Passes if the exit code is 0. |

### `file-contains`

Checks that a file (or glob match) contains — or does **not** contain — a substring or regular expression. Useful for proving an agent invoked a CLI by grepping an invocation log written by a PATH shim.

| Field | Required | Meaning |
|-------|----------|---------|
| **`type`** | Yes | `"file-contains"` |
| **`label`** | Yes | Stable name for the assertion. |
| **`file`** | Yes | Path relative to the suite root, an absolute path, or a filepath glob. Environment variables are expanded (`os.ExpandEnv`), so `$NI_INVOCATION_LOG` works. |
| **`contains`** | Exactly one of `contains` / `regex` | Literal substring that must appear in at least one matched file. |
| **`regex`** | Exactly one of `contains` / `regex` | Go regexp that must match at least one matched file. |
| **`absent`** | Optional | When **`true`**, inverts only the **content** check: the assertion passes if the substring/regex is **not** found. A missing file or zero glob matches is always a failure (including with `absent`), so a broken harness cannot silently pass. |

```json
{
  "assertions": [
    {
      "type": "file-contains",
      "label": "ni-cli-was-invoked",
      "file": "$NI_INVOCATION_LOG",
      "contains": "network-intelligence-cli"
    },
    {
      "type": "file-contains",
      "label": "ni-analysis-subcommands-used",
      "file": "$NI_INVOCATION_LOG",
      "regex": "network-intelligence-cli (ask|decode|embed)"
    },
    {
      "type": "file-contains",
      "label": "no-hardware-subcommands",
      "file": "$NI_INVOCATION_LOG",
      "regex": "network-intelligence-cli (sniffer|sdm|debug capture)",
      "absent": true
    }
  ]
}
```

## Running a suite from the command line

From a checkout of this repository, the usual entry point is the **`./g`** helper (see **`README.md`** → Developer setup). Run the **`test`** subcommand and pass **`--suite`** with the path to your JSON file, and **`--agent`** with the agent name (`unthinking` works without external AI credentials).

```bash
./g run -- test --suite ./test/basic-q-and-a-suite.json --agent unthinking
```

If you already built the binary (for example under `dist/`), you can invoke Gavel directly from the repository root with the same flags (the exact binary name may include a version suffix):

```bash
./dist/gavel-0.0.1 test --suite ./test/basic-q-and-a-suite.json --agent unthinking
```

**Flags to remember:**

- **`--suite`** (required for `test`): path to the suite JSON file.
- **`--agent`** / **`-a`** (often set globally on `gavel`): which installed agent backs the prompts (`unthinking`, `cursor`, `copilot`, and others—see `gavel --help`).

After a successful run, Gavel writes a **suite result JSON** file in the current working directory (by default). Inspect that output when you tune labels, questions, or `reuse_session`.

## Checklist before you open a pull request

1. Validate JSON syntax (your editor or `jq` can help).
2. Run the suite locally with **`unthinking`** at least once so CI-style execution is sane.
3. If the suite uses **`project-directory`**, commit the **fixture directory** next to the JSON and keep **`directory`** paths correct relative to the suite file.
4. Choose **`reuse_session`** deliberately: **`true`** keeps conversational context between tests; **`false`** isolates each test for reproducibility.

For repository layout and where product code lives, see the main **[README.md](../README.md)**.
