#!/usr/bin/env sh

# Builds the ssmachmos program and installs it so it can be run from the terminal.
# Run it from the server folder, because the build path below is relative.

# Stop right away if any command fails.
set -e

# Builds the whole ssmachmos program into a file called "ssmachmos".
go build ./cmd/ssmachmos

# Moves the program to INSTALL_PATH, or to /usr/local/bin if INSTALL_PATH is not set.
# /usr/local/bin usually needs admin rights, so this can fail without sudo.
mv ./ssmachmos "${INSTALL_PATH:-/usr/local/bin}"
