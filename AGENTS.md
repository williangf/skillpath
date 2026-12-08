# Agent guide

A hackathon entry for the challenge "Go beyond your stack": a service that
takes a developer's skills and a goal and returns a personal learning path.
It is written in Go by a developer whose home stack is not Go, working with
coding agents. The brief is `docs/challenge/README.md`: read it before you
change what the service does.

## Commands

```
make setup   # once per clone: point git at .githooks
make run     # serve on http://127.0.0.1:4700
make demo    # the same, with the controls for showing it off
make test    # unit tests with the race detector
make check   # the whole gate, exactly what CI runs
```

`make check` has to pass before a commit. The pre-commit hook runs its fast
form for you; fix what it reports instead of skipping it.

## Layout

```
cmd/skillpath      flags, environment, wiring, and a stop that lets requests finish
internal/catalog   the skill graph: the kit's skills.json plus a curated overlay
internal/planner   pure functions: gap, ordered path with hours, calendar, plan diff
internal/learning  the use cases: profile, goal, progress, and the history of a plan
internal/advisor   the two questions for a model, and the rules that answer when it fails
internal/phrase    hours, dates and counts as people read them
internal/store     profiles in a SQLite file; the schema is in its migrations folder
internal/web       the pages and the JSON API: handlers, embedded templates and static files
docs/challenge     the brief and the stack tiers, copied from the kit
.worklog           the decision log that is judged with the code
scripts .githooks  the gate: scripts/check and the hackathon's own rules
.claude            hooks, a reviewer subagent and skills for Claude Code
```

## Rules a tool cannot work out for itself

- **This is Go 1.27.** `uuid` and `encoding/json/v2` are standard library
  packages here: do not import `github.com/google/uuid` (it is in `go.mod`
  only because the SQLite driver uses it) and do not fall back to
  `encoding/json`. When you are not sure an API exists, run `go doc` on it.
  The conventions for this code base are in
  `.claude/skills/go-idioms/SKILL.md`; read them before writing Go.
- **Standard library first.** A new module in `go.mod` is a decision and
  gets logged as one.
- **Kit files stay as they were handed out:**
  `internal/catalog/data/skills.json` and everything in `docs/challenge/`.
  The skill graph grows in the curated overlay, never in that file.
- **History is append-only.** No amend, rebase, squash, reset to an earlier
  commit or force-push, and no `--no-verify`. A mistake is fixed by a new
  commit.
- **Decisions are logged with the code.** A choice between real options gets
  an entry in `.worklog/README.md`, in the same commit as the first code that
  carries it out, and that commit ends with `Decision: Dn`. The steps are in
  `.claude/skills/decision-log/SKILL.md`.
- **Nothing secret, nothing personal.** No keys, e-mail addresses, home
  paths or account IDs in code, tests, examples, logs or commit messages.
  The LLM key reaches the service through its environment and is never
  printed. Example people and profiles are invented.
- **Commit messages** are Conventional Commits in English, without tool or
  AI attribution lines. Stage files by path, one logical change per commit.

## What checks what

| Layer | Runs | Catches |
| --- | --- | --- |
| `scripts/check` | pre-commit hook, CI, you | format, vet, staticcheck, outdated idioms, tests, known vulnerabilities |
| `scripts/check-repo` | inside `scripts/check` | secrets, personal data, work log shape, `Decision:` trailers |
| `.githooks/commit-msg` | every commit | message format, trailers that point at a logged decision |
| `.claude/hooks` | Claude Code tool calls | history rewrites, skipped hooks, printed secrets, edits to kit or gate files |

When a check fails, the fix goes in the code or in the plan. Changing a
check needs the human's approval.
