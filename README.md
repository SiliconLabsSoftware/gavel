[![Gavel Build](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/gavel.yml/badge.svg)](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/gavel.yml)

# GAVEL - GenAi Validation and Evalution of Lllms

This repo is the implementation following the
[design document on confluence](https://confluence.silabs.com/spaces/WirelessToolsTeam/pages/762994952/Project+GAVEL).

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

## AI Setup

This program is rather useless, unless you have your AI setup.

### Cursor

For Cursor, you need to have `agent` executable setup, which is a Cursor CLI interface.

### GitHub Copilot

For Copilot, you need to have `copilot` executable setup, which is a Copilot CLI interface.

## Repo organization

1. Directory `src/` contains the source code for the main gavel application. All code under this directory is part of the final product.
2. Directory `src-dev/` contains the source code for the development-time scripts and CI entry points for the gavel application. There is no "production code" in this directory, just the logic for building, testing and similar. Code inside this directory does not become part of the final gavel product.
