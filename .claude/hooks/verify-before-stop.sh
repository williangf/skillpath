#!/usr/bin/env bash
#
# Stop hook. If there is uncommitted Go code, the agent may not end its
# turn while the build, vet or the tests fail: it is sent back to fix them
# (exit 2) with the output.
#
# After two refusals in a row it lets the turn end and tells the human, so
# that a failure the agent cannot fix does not become an endless loop.
set -euo pipefail

input=$(cat)
cd "${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}"

counter=.git/stop-hook-refusals

changed=$(git status --porcelain -- '*.go' go.mod go.sum)
if [[ -z "$changed" ]]; then
  rm -f "$counter"
  exit 0
fi

if output=$({ go build ./... && go vet ./... && go test ./...; } 2>&1); then
  rm -f "$counter"
  exit 0
fi

refusals=$(($(cat "$counter" 2>/dev/null || echo 0) + 1))
already_continuing=$(jq -r '.stop_hook_active // false' <<<"$input")

if ((refusals > 2)) || [[ "$already_continuing" == true && $refusals -gt 1 ]]; then
  rm -f "$counter"
  jq -n '{systemMessage: "Uncommitted Go code still fails build, vet or tests. The agent was sent back twice and has now stopped: check its last message."}'
  exit 0
fi

echo "$refusals" >"$counter"
{
  echo "Uncommitted Go code does not pass build, vet and tests. Fix it, or say plainly what is broken and why:"
  printf '%s\n' "$output" | tail -n 40
} >&2
exit 2
