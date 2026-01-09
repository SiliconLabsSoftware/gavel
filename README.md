[![Gavel Core Build](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/gavel.yml/badge.svg)](https://github.com/SiliconLabsSoftware/gavel/actions/workflows/gavel.yml)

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

## Repo organization

1. Directory `src/` contains the source code for the main gavel application. All code under this directory is part of the final product.
2. Directory `src-dev/` contains the source code for the development-time scripts and CI entry points for the gavel application. There is no "production code" in this directory, just the logic for building, testing and similar. Code inside this directory does not become part of the final gavel product.
