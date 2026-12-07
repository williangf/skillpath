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
- **Commits:** filled in as I go
- **Looking back:** written before I submit

## Anything else

Optional: known limitations, shortcuts you took because of the five-day window, or what you'd build next.
