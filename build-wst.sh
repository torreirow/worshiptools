#!/usr/bin/env bash
# Compile the wst TUI (cmd/wst) into a `wst` binary in the project root.
#
# The binary is gitignored (see .gitignore). At runtime wst needs a Chromium
# for the browser login: set WST_CHROMIUM to a chromium/chrome executable, or
# run via the Nix flake (`nix run .#wst`) which wires this up automatically.
set -euo pipefail

# Always build from the project root, regardless of the caller's cwd.
root="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$root"

out="wst"

echo "building ${out} from ./cmd/wst ..."
go build -trimpath -o "$out" ./cmd/wst

echo "built ./${out} ($(du -h "$out" | cut -f1))"
