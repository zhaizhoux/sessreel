#!/usr/bin/env bash
set -euo pipefail

TMPDIR="$(mktemp -d)"
trap 'rm -rf "$TMPDIR"' EXIT

echo "==> Building sessreel..."
go build -o "$TMPDIR/sessreel" ./cmd/sessreel

echo "==> 1. Version"
"$TMPDIR/sessreel" version

echo "==> 2. 100% Offline Redacted Replay & HTML Export Demo"
"$TMPDIR/sessreel" demo

echo "ALL SESSREEL SMOKE CHECKS PASSED!"
