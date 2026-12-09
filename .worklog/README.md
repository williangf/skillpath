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
| Interface (API, CLI, UI, other) | Web UI rendered by the server, and a small JSON API under `/api/v1` |
| Coding agent(s) and model(s) | Claude Code (desktop app) with Claude Fable 5.2 (build); Antigravity with Gemini 4 Neon (independent final review and guardrail/doc fixes) |
| LLM used in the agent feature | Claude, through Anthropic's Messages API: `claude-opus-5-5` unless `SKILLPATH_MODEL` names another. The catalog's rules answer when no model does |
| Extensions built, if any | Hours shortened by related skills I already know, with the reason; a calendar with pace, finish date and deadline check; a history of what each change did to the plan; a demo mode with a clock to move and model failures on request; a JSON API |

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
- **Looking back:** Go held up for a late start: one binary, no framework to learn first, and the toolchain's own checks on every commit. What those checks cannot judge, whether the code does the right thing, was found by tests and by reviewers that had not seen the author's reasoning.

### D2. Enforce the rules with scripts, keep the instructions short

- **When:** day 4
- **Area:** tooling, agent setup
- **Context:** the history can never be rewritten, so a leaked key, a missing `Decision:` trailer or unformatted code cannot be fixed after the commit. An agent that is told a rule in prose follows it most of the time, and here that is not enough.
- **Options considered:** rules as prose in `AGENTS.md` only; a linter suite run by hand; one check script called by git hooks, the agent's hooks and CI.
- **Choice:** `scripts/check` is the single gate: gofmt, `go vet`, staticcheck, `go fix -diff`, tests with the race detector, govulncheck, and the hackathon's own rules in `scripts/check-repo`. Git hooks, CI and the agent's hooks call it; `AGENTS.md` keeps only what a script cannot check.
- **Why:** a rule that must always hold belongs in something that fails loudly, and one script means people, agents and CI cannot disagree about what passing is. Trade-off: each commit takes a few seconds longer, and the Bash scripts need care of their own (shellcheck).
- **Agent's role:** the agent proposed the layers and wrote the scripts. Before relying on the hooks it fed them input that must be rejected: a fake key, an e-mail, a home path, a trailer for a decision that does not exist. I had asked for quality over speed, so the gates came before the features.
- **Commits:** `1117368`, `2b279b6`, `56ad0f2`
- **Looking back:** noted on day 4: the first version of the agent hooks locked the session. The two guards fail closed and the scripts had been written without the executable bit, so every shell command and every edit was refused, including the ones that would have fixed it. The agent could not repair that with its own tools; it ran one `chmod` in my terminal panel and told me. Lesson: a gate gets its test before it is switched on. A second lockout came from outside the scripts: for 37 minutes every hook timed out inside the agent's app, and because the guards fail closed nothing could run. With a history that cannot be rewritten I would still fail closed, and I would give the guards their own tests and a more generous time limit from the first commit. [Post-review update, day 5: an independent audit confirmed `git push origin +main` bypassed `guard-bash.sh`; with my approval, the push/secret patterns were tightened (fixing both bypasses and false positives) and covered by 59 regression tests in `scripts/test-hooks`, wired into `scripts/check`.]

### D3. Keep the hackathon skill file as it is and curate what it does not say

- **When:** day 4
- **Area:** domain model, data
- **Context:** `skills.json` has 100 skills and one relation, `parent_id`. That relation is a category tree: Kotlin sits under Android and JSON under JavaScript. A learning path has to know what comes first and how long things take, and the file says neither.
- **Options considered:** read `parent_id` as the prerequisite; add fields to `skills.json` itself; ask the LLM for prerequisites and durations on every request; leave the file untouched and put the missing knowledge in a hand-curated overlay that is validated at start-up.
- **Choice:** the file is embedded byte for byte. `curriculum.json` sits beside it with three things the file lacks: prerequisites with a minimum level, hours to reach intermediate, and which skills shorten others, each with a note on what carries over. It also adds 16 skills (the Far-tier languages, sub-skills of Go and Kotlin) and the ready-made goals.
- **Why:** with the parent as prerequisite, everyone learning Kotlin would be sent through Android first. Asking the LLM each time would make the core of a plan slow, different on every run and unavailable whenever the call fails; data in a file is checked once and can be tested. Trade-off: the hours and shares are estimates, kept in one file that is easy to argue with and to change.
- **Agent's role:** the agent noticed that `parent_id` is a taxonomy while double-checking the brief, proposed the overlay and drafted every number in it. It wrote the loader to report all the mistakes in the file at once, and that caught a duplicate alias in its own first draft. I have not reviewed the individual estimates yet.
- **Commits:** `363a6bd`
- **Looking back:** The overlay did what it was for: every path comes from it, the same on every run, and no plan waits on a model. Its numbers are still the agent's estimates. With real learners I would tune the hours first, since every finish date rests on them.

### D4. Compute the path from the profile every time and never store it

- **When:** day 4
- **Area:** planning, domain model
- **Context:** the brief asks for the order of the missing skills, when a step is done, what comes next and what happens when the path changes. A path that is saved and then edited step by step has to be repaired after every change to the profile or the goal.
- **Options considered:** store the path as rows and patch it on each change; let the LLM write the path and keep its answer; make the path a pure function of profile, goal and catalog and recompute it on every read.
- **Choice:** `planner.Plan` is a pure function. It follows prerequisites, orders the steps (what I pinned, then every skill to the level others build on before any skill goes deeper, then the goal's own order) and estimates hours from the catalog, minus credit for related skills I already know. Only facts are stored: skills, goal, sessions, finished steps. The last plan shown is kept as a snapshot and compared with the new one.
- **Why:** "what happens if the path changes" stops being a feature to build: every change recomputes the path, and the difference from the snapshot is the answer. The same input always gives the same plan, which the tests rely on: every ready-made goal is planned for two profiles and checked for order. Trade-off: there is no free drag-and-drop order; pinning a skill is the only way to move it.
- **Agent's role:** the agent proposed the pure-function design and the ordering rules, and wrote the planner and its tests. The numbers in it (how much longer each level takes, the 20 hours that justify visiting a skill twice, the cap on credit) are the agent's judgment; I have not tuned them.
- **Commits:** `a5c132f`, `b38c4e6`, `0719c1b`, `6358a5e`
- **Looking back:** noted on day 4: the first ordering rule ranked a step by what was still open, so the steps that were left could trade places each time one was finished. A test of the progress service caught one case and an independent review a second. The rule now reads the goal as if I knew nothing, and the tests work through every ready-made goal one step at a time to check that what is left never reorders. Recomputing on every read held up through everything built later: a new goal, a deadline, a step done and days going by never had to repair a stored path.

### D5. A step is done when I say so, measured against a stated level

- **When:** day 4
- **Area:** progress, domain model
- **Context:** the brief asks the service to tell when a step is done and what comes next. Hours are the only thing it can measure, and they are an estimate: I can sit through 40 hours and still not be able to build anything, or get there in 15.
- **Options considered:** close a step by itself once its planned hours are logged; have the LLM quiz me and grade the answers; let me close the step against a written milestone for the level, with the logged hours as a signal.
- **Choice:** every level has a milestone in plain words (intermediate: "you can build and debug a small feature on your own"). I log study time per skill; a step shows hours against its estimate and says when the planned time is in, but only I close it, by marking it done or by raising that level on my profile. Each change goes into the goal's history with what it did to the plan: steps added or removed, hours, and how far the finish date moved.
- **Why:** closing on hours would reward time spent, not ability. A graded quiz would put an LLM call inside a core capability, and progress would stop whenever that call fails. Trade-off: the service trusts my own judgment of my level.
- **Agent's role:** I left this design to the agent. It proposed the model and wrote the service and its tests against an in-memory store. It also made the days that pass without study a history entry of their own, so the next thing I do is not blamed for them. Before the commit a second agent, given the files and not the reasoning, found eight defects in behaviour: raising a level on the profile left its steps open, and a session could be dated before the goal existed. The first agent fixed each with a test, then changed the code one line at a time (46 changes) to see that a test notices. I have not walked through this by hand yet.
- **Commits:** `1fcdc70`
- **Looking back:** The agent walked through this in a browser at the end of day 4: logging time and closing a step each left an entry that said what moved and by how much, and a week going by showed how far the finish had slipped. Trusting my own word for "done" suits a tool I use on myself, and would not be enough for someone who has to vouch for my level.

### D6. Store profiles in SQLite, in normalised tables, through a pure-Go driver

- **When:** day 4
- **Area:** storage, dependencies
- **Context:** profiles, goals, study sessions and the history have to survive a restart, and whoever judges the entry should start the service with one command. My rule is standard library first, and Go's standard library has `database/sql` but no database.
- **Options considered:** one JSON file per profile; SQLite with each profile as a single JSON document; SQLite with normalised tables.
- **Choice:** SQLite in one file, through `modernc.org/sqlite`, behind an interface the service owns (`learning.Store`). STRICT tables with CHECK rules for value ranges, schema files embedded in the binary and applied at start-up, one connection, and every change to a profile done as read, change and write inside one transaction that holds the write lock from its start.
- **Why:** with JSON files I would have written locking and atomic replacement by hand. A JSON document in a column is the least code, but the database could then check nothing in it and the file would not read well in a SQL tool. The driver is pure Go, so `go run` needs no C compiler. Trade-off: my first third-party module, with a list of indirect ones (among them `github.com/google/uuid`, which my own code still does not import); a profile is rewritten whole on each change; and with one connection requests take turns.
- **Agent's role:** the agent weighed the three options and picked this one, checked the driver's connection syntax with `go doc` before using it, and wrote the store and its tests. A second agent that had not seen its reasoning reviewed the package before the commit and found eight problems: a change that panicked kept the only connection for good, an update failed at once when another program had just written, and instants stored as text did not sort by time. The first agent fixed them with tests, and checked the tests by breaking the code one line at a time (45 ways).
- **Commits:** `18a9c56`, `5a53814`, `bf7d2e4`, `502b315`
- **Looking back:** Nothing in the store had to change once the review's fixes were in. One connection is plenty for one person on one machine, and it is the first thing I would revisit if the service had to serve many.

### D7. When the model fails, the catalog's rules answer and the page says so

- **When:** day 4
- **Area:** agent feature, failure handling
- **Context:** the service asks a model two things: which skills a project description calls for, and how to go about one step given what I already know. The entry is judged on what happens when such a call fails, and a call can time out, be rate limited, be refused or come back in the wrong shape.
- **Options considered:** show an error and ask me to try again; retry with backoff until the model answers; give the model one deadline and, when it fails, let rules written against the catalog answer the same question, marked as such.
- **Choice:** `advisor.Fallback` gives the model one deadline per call. A failure is sorted into one of eight reasons (among them timeout, rate limit, refusal, an answer that cannot be used, no key configured) and logged, and `advisor.Rules` answers: it finds the skills a description names through the catalog's names and keywords, and writes a step's advice from the catalog's milestones and carry-over notes. Every answer carries where it came from, and the page shows it. Advice a model wrote is kept, and shown for as long as the step is still what the model was told about: the same reason to be on the path, the same hours, the same skills carrying over. Advice the rules wrote is shown, and the next question goes to the model again.
- **Why:** an error would leave me without a goal because a provider had a bad minute, and retries would keep me waiting for a call that may not succeed. The rules read prose worse than a model does, but they are instant, always there and can be tested. Trade-off: every question has two implementations to keep honest, and a reader that works by rules cannot tell rust on a weld from Rust, or a singer called Swift from the language.
- **Agent's role:** the plan I approved had a fallback in it; how it works is the agent's design. Three reviews by agents that were given the files and not the reasoning reported 44 findings: a failure that was a nil pointer panicked, a model that panicked took the request down with it, advice stayed on the page for a step whose reason or hours had changed, and the rules reader got 22 of the first reviewer's 46 descriptions exactly right. The first agent fixed 40 with tests (one needed no change, two waited for the model adapter and were settled with it, one is the trade-off above), broke the code one line at a time (about 300 ways) to see a test notice, and rewrote the reader twice. On 126 descriptions the third reviewer kept to itself, the reader got 96 exactly right before those findings were fixed and 104 after, with one skill missed; the 22 it adds are all everyday words or proper names. The fixes were made after reading that list, so the second number is not held out. A fourth review, of the package as it was about to be committed, found 12 more. The worst: names that waited for their neighbours were asked again in every round, so a description within the service's own limit of 2,000 characters kept a processor busy for a second, and one four times as long for a minute. They are settled in two sweeps now, and a test would notice the old way. With those fixes the reader gets 103 of the 126 right and adds one more: "endpoint" names REST API as "endpoints" did.
- **Commits:** `bf7d2e4`, `b8ed086`, `5260240`
- **Looking back:** The rules took more work than the model call they stand in for: two rewrites of the reader and four reviews, for a path that only runs when something else has failed. That path is what the entry is judged on, so I would spend the time again, but I would ask for the reviewer's unseen test descriptions before the first rewrite and not after the second.

### D8. One Go binary serves the pages: no JavaScript framework, no build step

- **When:** day 4
- **Area:** interface
- **Context:** the video has to show five capabilities on screen, so the service needs a face. My home stack is frontend, and the challenge is to build outside it.
- **Options considered:** a JSON API with a React app in front of it; an API alone, shown with curl; pages rendered by the Go server with `html/template`, plus a small JSON API.
- **Choice:** server-rendered pages. The templates, one stylesheet and about 60 lines of JavaScript are embedded in the binary. Every change is a form post answered with a redirect, what an action did travels to the next page in a short-lived cookie, and the plan is also served as JSON under `/api/v1`. There are no accounts: a profile is reached by an address that cannot be guessed, a strict Content-Security-Policy is sent with every page, posts from other sites are refused, and a service started on my machine answers to local names only. `-demo` adds controls that make the model fail on request.
- **Why:** a React app would have put the half people see back inside my own stack and added a second toolchain to the repository, and curl alone would make a three-minute video hard to follow. With templates the whole interface is Go, read with the rest and tested through `net/http/httptest`. Trade-off: every action loads a page again, and anything richer than a form is JavaScript written by hand.
- **Agent's role:** I asked for a modern, robust and fluid look and left the architecture to the agent, which proposed this one and built it. Its tests of the pages found three defects in the layers below. Breaking the handlers one line at a time (272 ways) left four changes that nothing on a page shows. A review by an agent that was given only the files reported 26 findings. All are fixed, the last with the command that starts the service: a page that is still waiting for the model when the service stops is told so (503) and no longer left without an answer. A wrong method on a known address is answered "not found" on purpose. The review of that command (see D9) found four things more: asked to listen on `LOCALHOST`, the service answered to any name; a key file that could not be read was reported with whatever the variable held; the warning about requests cut short was written on time alone; and a second Ctrl-C did nothing during a stop. The first three are fixed with tests, the last without one: the agent tried it on the running binary. Its second pass found three things more in the pages and the store: a profile deleted in the instant of a stop was answered with "nothing was changed", because the delete was the one write outside a transaction; a failure of something else during a stop left no line in the log; and a form that needs a goal was still sent on to the goal page. All three are fixed with tests.
- **Commits:** `f7208c7`, `8a60241`, `a7f4b6e`
- **Looking back:** The pages stayed in Go and could be tested like the rest, and their tests found defects in the layers below. The cost showed too: every action loads the page again. For a tool with a handful of forms I would choose the same.

### D9. The model is asked through Anthropic's Go SDK, once, for an answer of a fixed shape

- **When:** day 4
- **Area:** agent feature, dependencies
- **Context:** the two questions of D7 need a model behind them. My rule is standard library first, the answer has to come back in a shape the code can check, and D7 already says what happens when a call fails.
- **Options considered:** a client of my own on `net/http`, about 150 lines; the vendor's Go SDK; a framework that hides the provider behind an interface of its own.
- **Choice:** the SDK, behind `learning.Advisor`, in one file. One request per question and no retries, because `Fallback` holds the deadline and the plan for failures. Low effort, and a JSON schema whose skill names are the catalog's, so the model cannot name a skill that does not exist. The SDK's retries, its reading of the environment and its tracing are switched off. The model is `claude-opus-5-5` unless `SKILLPATH_MODEL` names another, and the key comes from the environment or from a file the environment names.
- **Why:** the SDK knows the API's error types, request IDs and structured output, which a client of mine would have to follow by hand as the API changes. A framework would be a layer to learn for two calls. Trade-off: 18 indirect modules, and a binary of 54 MB where it was 21 MB. OpenTelemetry is pinned above the version the SDK asks for, because that version has a known vulnerability, although tracing is off.
- **Agent's role:** the plan I approved named the Claude API. Taking the SDK over a hand-written client was the agent's call, made on the vendor's own advice and after measuring what it costs. It built the adapter in a private copy, ran it against the real API with three models (about 15 US cents in all), and broke it one line at a time (67 ways, 63 noticed by a test). Before the commit it gave the adapter addresses and keys that cannot work and read what the log would say: a mistyped address, or a key file with two lines, passed the start and then failed every question as "unreachable", and a redirect wrote the whole address of a gateway into the log. Both stop the service as it starts now, and the log names the host and no more. A second agent, given the files and not the reasoning, then reported 12 findings on the adapter and on the command that starts the service. In the adapter: a response body of `null` made it panic, which the fallback caught; whatever the API sent as an error type, a request ID or a reason to stop went into the log as it came; and an answer that could not be used left no line saying what it had cost. Each is fixed with a test. Given the fixes, the same agent found the 12 settled and four defects more, one of them here: the error of a connection that failed carried the network's own text, so whatever answers at the API's address could write 200,000 bytes of its choosing into the log. The error now names the kind of trouble in the program's words. Breaking all the fixes one line at a time (66 ways) showed five lines no test noticed. Four have a test now; the fifth closes the listener when the service cannot be built, and stays unwatched with the line that switches tracing off. Which model to use is mine to choose, and I have not chosen yet. [Post-review update, day 5: I retrospectively confirmed `claude-opus-5-5` as the default model.]
- **Commits:** `5260240`, `a7f4b6e`
- **Looking back:** The SDK did what I took it for: typed errors, request IDs and an answer of a fixed shape with little code of mine. It also brought behaviour I had to switch off or guard against (reading the environment, tracing, a `null` body handed back as no message), and it more than doubled the binary for two calls, so a small client on `net/http` stays a fair alternative.

## Anything else

Optional: known limitations, shortcuts you took because of the five-day window, or what you'd build next.

- **Known limits** are listed at the end of the README. The two I would fix first: study time that was logged cannot be taken back, and the rules that read a project description when no model answers name a skill too many in about one description out of five.
- **Shortcut:** I started on day 4 of 5. The hours in the catalog and the shares that carry over between skills are the agent's estimates, and I have not tuned them.
- **Next:** accounts, so that a profile is more than an address nobody can guess; and a model that may argue with the order of the steps, which the planner decides alone today.
- **Retrospective validation (day 5):** before submitting, I commissioned an independent audit (Antigravity with Gemini 4 Neon; see `.claude/session-logs/02-independent-review.md`), personally reviewed D1–D9 and their trade-offs, confirmed `claude-opus-5-5`, froze the Go application code to protect the published demo, and approved isolated guardrail and documentation fixes. Original attribution stands: D1 was approved up front, while D2–D9 were made autonomously by the build agent.
