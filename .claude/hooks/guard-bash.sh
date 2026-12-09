#!/usr/bin/env bash
#
# PreToolUse hook for Bash. Refuses commands that would break a rule the
# repository cannot recover from:
#   - rewriting or discarding git history (the hackathon forbids it, and the
#     work log links decisions to commit hashes);
#   - skipping the git hooks;
#   - reading a secret into the conversation.
# Everything else is left to the normal permission flow.
#
# Residual limits: this is a POSIX-ERE tripwire against routine mistakes, not
# a full shell parser or an absolute security boundary. It does not resolve
# variables, aliases or eval indirection, and flags quoted inside prose (such
# as a commit message) can still trigger a match. Real protection comes from
# layering this hook with permissions.deny, git hooks, scripts/check-repo and
# keeping secrets out of the repository.
set -euo pipefail

command=$(jq -r '.tool_input.command // empty')

deny() {
  jq -n --arg reason "$1" '{
    hookSpecificOutput: {
      hookEventName: "PreToolUse",
      permissionDecision: "deny",
      permissionDecisionReason: $reason
    }
  }'
  exit 0
}

matches() { grep -qE -- "$1" <<<"$command"; }

git='(^|[;&|[:space:]])git([[:space:]]+-[^[:space:]]+([[:space:]]+[^-][^[:space:]]*)?)*[[:space:]]+'

if matches "${git}push([[:space:]][^;&|]*)?[[:space:]](--force|--force-with-lease|--force-if-includes|--mirror|--delete|--prune|-[a-zA-Z]*[fd][a-zA-Z]*)([[:space:]=;&|]|$)" ||
  matches "${git}push([[:space:]][^;&|]*)?[[:space:]]['\"]?(\+[^[:space:];&|]+|:[^[:space:];&|]+)"; then
  deny "Force-pushing or deleting remote refs rewrites published history, which this repository never does. Add a new commit instead."
fi

if matches "${git}(rebase|filter-branch|filter-repo|replace)([[:space:];&|]|$)" ||
  matches "${git}commit([[:space:]][^;&|]*)?[[:space:]]--amend([[:space:];&|]|$)" ||
  matches "${git}reset([[:space:]][^;&|]*)?[[:space:]]--hard([[:space:];&|]|$)" ||
  matches "${git}merge([[:space:]][^;&|]*)?[[:space:]]--squash([[:space:];&|]|$)" ||
  matches "${git}(update-ref[[:space:]]+-d|reflog[[:space:]]+(expire|delete)|checkout[[:space:]]+--orphan|branch([[:space:]][^;&|]*)?[[:space:]]-D)([[:space:];&|]|$)"; then
  deny "This command rewrites or discards git history. The history here is append-only: fix mistakes with a new commit, and ask the human if you think an exception is needed."
fi

if matches "${git}[^;&|]*--no-verify([[:space:];&|]|$)" ||
  matches "${git}commit([[:space:]][^;&|]*)?[[:space:]]-[a-zA-Z]*n[a-zA-Z]*([[:space:];&|]|$)" ||
  matches "core\.hooksPath"; then
  deny "The git hooks are the quality gate of this repository and must run. Fix what they report instead of skipping them."
fi

if matches '(^|[;&|[:space:]])(cat|less|more|head|tail|bat|grep|rg|sed|awk|source|\.)[[:space:]]+([^;&|]*[[:space:]])?[^[:space:];&|]*\.env(\.[A-Za-z0-9_-]+)?([[:space:];&|]|$)' ||
  matches '(echo|printf|printenv)[^;&|]*ANTHROPIC_API_KEY' ||
  matches '(^|[;&|])[[:space:]]*(env|printenv|export[[:space:]]+-p|set)[[:space:]]*($|[;&|])'; then
  deny "This would print a secret or a whole environment into the conversation. Pass secrets to a process through its environment and never display them."
fi

exit 0
