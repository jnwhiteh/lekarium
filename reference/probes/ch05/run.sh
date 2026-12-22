#!/bin/sh
# Opens no window. Usage: ./run.sh <path to the ebiten v2 module source>
# The Ebitengine files are copied to a temporary folder, never into the repo.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
src=$1
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf 'module probe\n\ngo 1.27\n' > "$tmp/go.mod"
sed 's/^package clock$/package probe/' "$src/internal/clock/clock.go" > "$tmp/clock.go"
sed 's/^package clock$/package probe/' "$src/internal/clock/now.go" > "$tmp/now.go"
sed 's/^package ui$/package probe/' "$src/internal/ui/input.go" > "$tmp/input.go"
{
  echo 'package probe'
  echo 'type Key int'
  echo 'const ('
  awk '/^const \($/{f=1;next} f&&/^\)$/{exit} f' "$src/internal/ui/keys.go"
  echo ')'
  sed -n '/^const inputTimeSubtickBits/,$p' "$src/internal/ui/ui.go" | awk '{print} /^func \(i InputTime\) Subtick/{s=1} s&&/^}$/{exit}'
} > "$tmp/glue.go"
cp "$here/clock_probe_test.go.in" "$tmp/clock_probe_test.go"
cp "$here/input_probe_test.go.in" "$tmp/input_probe_test.go"
cd "$tmp"
GOWORK=off go test -count=1 -v ./...
