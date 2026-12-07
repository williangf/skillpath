#!/usr/bin/env bash
#
# PostToolUse hook for Edit and Write. Formats the Go file that was just
# written. gofmt also parses the file, so a syntax error comes back to the
# agent at once (exit 2) instead of at commit time.
#
# It deliberately stops there: vet and tests need the whole package to
# compile, which is not true in the middle of a multi-file change. Those
# run when the agent stops and again before every commit.
set -euo pipefail

path=$(jq -r '.tool_response.filePath // .tool_input.file_path // empty')

if [[ "$path" != *.go || ! -f "$path" ]]; then
  exit 0
fi

if ! output=$(gofmt -w "$path" 2>&1); then
  printf 'gofmt could not parse %s:\n%s\n' "$path" "$output" >&2
  exit 2
fi
