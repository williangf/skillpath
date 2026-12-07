#!/usr/bin/env bash
#
# SessionStart hook. Gives a new session the state it cannot infer from the
# instructions: how much time is left, what is uncommitted, the last
# commits and the next decision ID.
set -euo pipefail

cd "${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}"

deadline="2026-12-09T08:00:00Z" # Wed 9 Dec, 09:00 CET
now=$(date -u +%s)
# BSD date (macOS) first, GNU date (Linux) second.
due=$(date -u -j -f '%Y-%m-%dT%H:%M:%SZ' "$deadline" +%s 2>/dev/null || date -u -d "$deadline" +%s)
hours_left=$(((due - now) / 3600))

last_decision=$(sed -nE 's/^### D([0-9]+)\. .*/\1/p' .worklog/README.md | tail -n 1)

context=$(
  cat <<EOF
Submission deadline: $deadline ($hours_left hours from now).
Next decision ID for .worklog/README.md: D$((${last_decision:-0} + 1)).
Uncommitted files: $(git status --porcelain | wc -l | tr -d ' ').
Last commits:
$(git log --format='  %h %s' -8 2>/dev/null || echo "  none yet")
EOF
)

jq -n --arg context "$context" '{
  hookSpecificOutput: {
    hookEventName: "SessionStart",
    additionalContext: $context
  }
}'
