@AGENTS.md

## Claude Code

- `.claude/settings.json` wires the scripts in `.claude/hooks/` to your tool
  calls. When one refuses a call, its reason names the rule: change the
  plan, not the hook. Editing a gate file asks the human first.
- A Go file is formatted as soon as you write it. Build, vet and tests run
  when you stop with uncommitted Go code, and again before every commit.
- Before committing a new package, an exported API, concurrency, SQL or an
  HTTP handler, ask the `go-reviewer` subagent for a review. Give it the
  files or the diff range, not your opinion of the change.
- Skills: `go-idioms` before writing Go, `decision-log` when a change picks
  between real options.
