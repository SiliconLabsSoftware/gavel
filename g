#!/bin/bash
#
# This is just an entry script that passes all the work to src-dev/main.go
# or runs the main app if you specify run.
#
cd src-dev && go run . "$@"

