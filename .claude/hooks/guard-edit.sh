#!/usr/bin/env bash
#
# PreToolUse hook for Edit and Write. Two kinds of file are special:
#   - files copied from the hackathon kit stay byte for byte: denied;
#   - the gates themselves (scripts, hooks, CI, these settings): the human
#     is asked, so an agent cannot quietly loosen a check that blocks it.
set -euo pipefail

path=$(jq -r '.tool_input.file_path // empty')
root=${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}
relative=${path#"$root"/}

decide() {
  jq -n --arg decision "$1" --arg reason "$2" '{
    hookSpecificOutput: {
      hookEventName: "PreToolUse",
      permissionDecision: $decision,
      permissionDecisionReason: $reason
    }
  }'
  exit 0
}

case "$relative" in
  internal/catalog/data/skills.json | docs/challenge/*)
    decide deny "This file comes from the hackathon kit and stays exactly as it was handed out. Extend the skill graph in the curated overlay instead."
    ;;
  .env | .env.* | */.env | */.env.*)
    decide deny "Secrets live in the environment, never in a file inside the repository."
    ;;
  scripts/check | scripts/check-repo | scripts/test-hooks | .githooks/* | .github/workflows/* | .claude/settings.json | .claude/hooks/*)
    decide ask "This file is part of the quality gate. A change here needs the human's approval."
    ;;
esac

exit 0
