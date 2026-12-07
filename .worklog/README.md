# Work log

Record the decisions that shaped your solution, and why you made them. Pick real choices you had to weigh, not every small step. Judges and reviewers read this alongside your code, demo and agent files.

Keep it short: a few lines per field is enough. Don't put your name or other personal details in this file.

## Linking decisions to your git history

Every decision must be traceable in your commits. Follow these three rules:

1. **Give each decision an ID**: `D1`, `D2`, `D3`, and so on, in the order you make them.
2. **Log it when you make it.** Add the entry to this file in the same commit as the first code that carries the decision out, or in an earlier commit. Don't write the log at the end.
3. **Tag every commit that carries the decision out** with a trailer on the last line of the commit message:

   ```
   Add retry wrapper for outbound HTTP calls

   Decision: D4
   ```

   A commit that carries out more than one decision gets one trailer line per decision.

Don't squash, rebase or force-push your history, because that removes the link between this log and your code.

Check your links before you submit:

```
git log --grep="Decision: D4" --oneline
git log --oneline -- .worklog/README.md
```

The first command should list the commits for that decision. The second should show this file growing over the five days, not appearing in one commit at the end.

## About your build

| | |
|---|---|
| Stack you built in | Go 1.27 |
| Interface (API, CLI, UI, other) | |
| Coding agent(s) and model(s) | Claude Code (desktop app) with Claude Fable 5.2 |
| LLM used in the agent feature | |
| Extensions built, if any | |

## Decisions

### D1. Build in Go, not Kotlin or Java

- **When:** day 4
- **Area:** stack
- **Context:** my distance tier is Medium, which allows Go, Kotlin or Java. I started on day 4 of 5, so the stack also had to be one where a small service is quick to build and easy to read.
- **Options considered:** Go; Kotlin with Ktor; Java with Spring Boot.
- **Choice:** Go 1.27, standard library first.
- **Why:** entries are scored on idiomatic code, and Go's idioms are few, explicit and checked by its own tools (`gofmt`, `go vet`, `go fix`). One binary runs with `go run`, with no build system to learn first. Trade-off: no framework hands me a structure, so the layout is mine to get right.
- **Agent's role:** I asked the agent to summarise the brief and propose a plan. It compared the three stacks against my background and the scoring, and recommended Go. Before any code I asked it to double-check its own analysis: it re-read the kit, the kit's git history and the organizers' answers in Slack, and tried the toolchain and libraries locally. Then I confirmed Go.
- **Commits:** `94f2799`
- **Looking back:** written before I submit

### D2. Enforce the rules with scripts, keep the instructions short

- **When:** day 4
- **Area:** tooling, agent setup
- **Context:** the history can never be rewritten, so a leaked key, a missing `Decision:` trailer or unformatted code cannot be fixed after the commit. An agent that is told a rule in prose follows it most of the time, and here that is not enough.
- **Options considered:** rules as prose in `AGENTS.md` only; a linter suite run by hand; one check script called by git hooks, the agent's hooks and CI.
- **Choice:** `scripts/check` is the single gate: gofmt, `go vet`, staticcheck, `go fix -diff`, tests with the race detector, govulncheck, and the hackathon's own rules in `scripts/check-repo`. Git hooks, CI and the agent's hooks call it; `AGENTS.md` keeps only what a script cannot check.
- **Why:** a rule that must always hold belongs in something that fails loudly, and one script means people, agents and CI cannot disagree about what passing is. Trade-off: each commit takes a few seconds longer, and the Bash scripts need care of their own (shellcheck).
- **Agent's role:** the agent proposed the layers and wrote the scripts. Before relying on the hooks it fed them input that must be rejected: a fake key, an e-mail, a home path, a trailer for a decision that does not exist. I had asked for quality over speed, so the gates came before the features.
- **Commits:** `1117368`, `2b279b6`
- **Looking back:** noted on day 4: the first version of the agent hooks locked the session. The two guards fail closed and the scripts had been written without the executable bit, so every shell command and every edit was refused, including the ones that would have fixed it. The agent could not repair that with its own tools; it ran one `chmod` in my terminal panel and told me. Lesson: a gate gets its test before it is switched on. The rest is written before I submit.
### D3. Keep the hackathon skill file as it is and curate what it does not say

- **When:** day 4
- **Area:** domain model, data
- **Context:** `skills.json` has 100 skills and one relation, `parent_id`. That relation is a category tree: Kotlin sits under Android and JSON under JavaScript. A learning path has to know what comes first and how long things take, and the file says neither.
- **Options considered:** read `parent_id` as the prerequisite; add fields to `skills.json` itself; ask the LLM for prerequisites and durations on every request; leave the file untouched and put the missing knowledge in a hand-curated overlay that is validated at start-up.
- **Choice:** the file is embedded byte for byte. `curriculum.json` sits beside it with three things the file lacks: prerequisites with a minimum level, hours to reach intermediate, and which skills shorten others, each with a note on what carries over. It also adds 16 skills (the Far-tier languages, sub-skills of Go and Kotlin) and the ready-made goals.
- **Why:** with the parent as prerequisite, everyone learning Kotlin would be sent through Android first. Asking the LLM each time would make the core of a plan slow, different on every run and unavailable whenever the call fails; data in a file is checked once and can be tested. Trade-off: the hours and shares are estimates, kept in one file that is easy to argue with and to change.
- **Agent's role:** the agent noticed that `parent_id` is a taxonomy while double-checking the brief, proposed the overlay and drafted every number in it. It wrote the loader to report all the mistakes in the file at once, and that caught a duplicate alias in its own first draft. I have not reviewed the individual estimates yet.
- **Commits:** the commit that adds this entry; later ones are added as they land
- **Looking back:** written before I submit

## Anything else

Optional: known limitations, shortcuts you took because of the five-day window, or what you'd build next.
