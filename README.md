# Skillpath

A service that takes what a developer can do today and where they want to get to, and returns a personal learning path: what is missing, in which order to learn it, how long it takes and when it ends, counting what their experience already covers.

It is an entry for the hackathon challenge "Go beyond your stack". The brief is in [docs/challenge](docs/challenge/README.md).

**Stack: Go 1.27**, standard library first: `net/http`, `html/template`, `database/sql`, `log/slog`, `encoding/json/v2`. There are two direct dependencies, a pure-Go SQLite driver and Anthropic's Go SDK, and the [work log](.worklog/README.md) says why each is there.

## Run it

You need Go 1.27 or newer and nothing else: no C compiler, no Node.js, no database server. An older Go, from 1.21 on, fetches the 1.27 toolchain by itself on the first build.

```
make run
```

Open http://127.0.0.1:4700 and press **Try it with an example profile**. That creates Alex Rivers, an invented front-end developer, so there is a profile to work with straight away. Profiles are kept in `data/skillpath.db`.

Without `make`, `go run ./cmd/skillpath` does the same.

| Flag | Default | What it does |
| --- | --- | --- |
| `-addr` | `127.0.0.1:4700` | the address to listen on |
| `-db` | `data/skillpath.db` | the SQLite file that keeps the profiles |
| `-demo` | off | adds the demo controls described below |

Flags go through `make` in `ARGS`: `make run ARGS="-addr 127.0.0.1:9000"`.

Ctrl-C stops the service in two steps. Requests under way get ten seconds to finish. A page that is still waiting for the model after that is answered "The service is stopping" (503) and is not cut off. A second Ctrl-C ends the program at once.

### With a language model

The service is complete without a model: the catalog's rules answer in its place, and the page says so. To put a model behind it, give the service an Anthropic API key through its environment.

| Variable | What it is |
| --- | --- |
| `ANTHROPIC_API_KEY` | the key |
| `ANTHROPIC_API_KEY_FILE` | or the path of a file that holds the key |
| `SKILLPATH_MODEL` | the model to ask; `claude-opus-5-5` when it is not set |
| `ANTHROPIC_BASE_URL` | the API's address, when it is not Anthropic's own |

```
ANTHROPIC_API_KEY_FILE=/path/to/key-file make run
```

The key goes to the API client and nowhere else. No flag takes it and nothing logs it. A key or an address that cannot be one stops the service as it starts, with a message that repeats neither. The client takes nothing else from the environment, with one exception: its connections are Go's own, and they go through a proxy when `HTTPS_PROXY` names one.

### Demo mode

`make demo` starts the service with a bar of controls on every page:

- **Let time pass**, a day or a week at a time. Plans are dated, so this shows what study days that go by unused do to a finish date.
- **When the model is called, make it** time out, be rate limited, be overloaded, reject the request, decline to answer, send an answer that cannot be used, or be unreachable. This control is there when a key is configured. The call fails inside the service, in the place where a real failure arrives.

Demo mode keeps its profiles in a file of its own, `data/demo.db`, because it leaves plans behind that are dated in the future. Started again, it goes on from the day that file had reached. Delete the file to start a demonstration from scratch.

## The five capabilities

| Capability | Where to see it | Where it lives |
| --- | --- | --- |
| Skill profile | **Profile**: skills with a level and years of use; add, change and remove them | `internal/learning/profile.go`, `internal/store` |
| Gap analysis | **Goal**: pick one of 20 ready-made goals (ten roles, ten stacks) or describe a project. Every skill the goal takes is shown as missing, partly there or already yours, with the skills it builds on | `internal/planner/gap.go` |
| Learning path | **Path**: the steps in the order to take them, each with its hours, what shortens it and why, and its dates at your pace. A deadline says how much does not fit and what pace would | `internal/planner/path.go`, `effort.go`, `schedule.go` |
| Progress check | **Path**: log study time, mark a step done against a stated milestone, and read under **What changed** what each change did to the steps, the hours and the finish date | `internal/learning/progress.go`, `internal/planner/diff.go` |
| Agent feature | **Goal**: "A project of your own". **Path**: "Explain this step" | `internal/advisor` |

The path is never stored. It is computed from the profile, the goal and the catalog on every read (`planner.Plan` is a pure function), so a change to any of them gives a new path, and the difference from the last one shown is what the page reports.

## The agent feature, and what happens when a model call fails

A model is asked two things, and only these two:

1. **Which skills does this project take?** It reads a description in the person's own words and answers with skills of the catalog, a level for each and one sentence on why.
2. **How should this person go about this step?** It is told what they are working towards, the step, the skills they have that carry over and why the step is on their path. It answers with where to put the effort, three or four things to build, and two or three ways to check themselves.

The model never plans. The gap, the order, the hours and the dates come from the catalog through pure functions, so the same profile and goal give the same path with or without a model, and a path never waits on one.

**How it is asked.** One request per question through Anthropic's Go SDK, with no retries and a limit of 25 seconds. The answer has to be JSON of a fixed shape, in which the skill names are an enumeration of the catalog's, so the model cannot name a skill that does not exist. On `claude-opus-5-5`, reading a description took about 2,000 input and 550 output tokens and 5.7 seconds; advice on a step took about 900 and 450 tokens and 6 seconds.

**How the answer is treated.** As text from outside. A skill the catalog does not have is left out, lists and sentences are cut to a fixed length, and an answer with nothing left in it counts as a failure. What a model picked is shown skill by skill on the goal page, where the person can change a level or leave a skill out. The description is something to read, not to obey, and the prompt says so; whatever it holds, the answer can only be skills of the catalog.

**When the call fails,** the catalog's rules answer the same question at once, and the page says where the answer came from and why:

| Reason | What the person reads |
| --- | --- |
| no key configured | No language model is configured, so this comes from the catalog's rules. |
| no answer in time | The model did not answer within 25s. This comes from the catalog's rules instead. |
| rate limited (429) | The model is rate limited right now. … |
| provider error (5xx) | The model's service is having trouble right now. … |
| request turned down (other 4xx) | The model's service turned the request down; the server log says why. … |
| the model declined | The model declined to answer. … |
| cut short, or not the agreed shape | The model's answer could not be used. … |
| network, or anything else | The model could not be reached. … |

Each of the last six ends the way the second does: "This comes from the catalog's rules instead."

A model that panics is caught and treated as unreachable. Every failure is logged with its reason, and with the API's request ID when the API answered. Every answer that arrives is logged with its token counts, whether or not it could be used. The errors are built so that the log never repeats the key, what the person wrote or what the model wrote, and names no more of the API's address than its host. What the API sends as a name (an error type, a request ID, a reason to stop) is repeated only when it reads like one, and a connection that fails is described in the service's own words, not in the ones the other end sent.

Advice a model wrote is kept, and shown for as long as the step is still what the model was told about: the same reason to be on the path, the same hours, the same skills carrying over. Advice the rules wrote is shown too, and the next request for that step goes to the model again.

To watch it fail, run `make demo` with a key, choose a failure in the bar and describe a project or ask for a step to be explained.

## JSON API

| Request | Answer |
| --- | --- |
| `GET /api/v1/skills` | the catalog: 116 skills, with what each builds on |
| `GET /api/v1/goals` | the ready-made goals |
| `POST /api/v1/plan` | the gap and the path for a profile and a goal sent in the request; nothing is stored |
| `GET /api/v1/profiles/{id}/plan` | the same for a stored profile and its goal |

```
curl -s http://127.0.0.1:4700/api/v1/plan -H 'Content-Type: application/json' -d '{
  "skills": [{"skill": "TypeScript", "level": "advanced", "years": 5}],
  "goal": "stack-go",
  "pace": {"minutes_per_day": 60, "days": ["mon", "wed", "fri"]}
}'
```

In place of `goal`, `targets` takes the skills to reach: `[{"skill": "Rust", "level": "intermediate"}]`. An error has one shape: `{"error": {"code": "invalid", "message": "There is no ready-made goal called \"nope\"."}}`.

## How the code is laid out

```
cmd/skillpath      flags, environment, wiring, and a stop that lets requests finish
internal/catalog   the skill graph: the kit's skills.json plus a curated overlay
internal/planner   pure functions: gap, ordered path with hours, calendar, plan diff
internal/learning  the use cases: profile, goal, progress, and the history of a plan
internal/advisor   the two questions for a model, and the rules that answer when it fails
internal/phrase    hours, dates and counts as people read them
internal/store     profiles in a SQLite file; the schema is in its migrations folder
internal/web       the pages and the JSON API: handlers, embedded templates and static files
```

The kit's `skills.json` is embedded as it was handed out. What it does not say (what builds on what, how long a skill takes, which skills shorten others) is in `internal/catalog/data/curriculum.json`, which is checked when the service starts.

## Checks

```
make setup   # once per clone: point git at .githooks
make check   # everything CI runs
```

`make check` runs gofmt, `go mod tidy`, `go vet`, staticcheck, `go fix` for outdated idioms, the tests with the race detector, govulncheck, and the repository's own rules: no secrets, no personal data, and a work log whose decisions match the commit trailers. The pre-commit hook runs its fast form.

## Built with a coding agent

The service was built with Claude Code by a developer whose home stack is the front end. What the agent works to is in the repository:

- [AGENTS.md](AGENTS.md): the rules a tool cannot work out for itself.
- [.claude/](.claude): hooks that refuse history rewrites, skipped checks, printed secrets and edits to the kit's files; a reviewer subagent that is given files and never the author's reasoning; and two skills, the Go conventions of this code base and how to log a decision.
- [.worklog/README.md](.worklog/README.md): the decisions, each tied to its commits by a `Decision:` trailer, with what the agent did and what the developer decided.

## Limits

- The rules that read a project description when no model answers work on names and keywords. On 126 descriptions written by a reviewer who had not seen the rules, they read 103 as the reviewer did, missed a skill in 1 and named one too many in 23, most of them a brand or a person called Swift or Express. A name that is also an ordinary word counts as a skill only when its letters, its neighbours or its place in a list say so.
- There are no accounts. A profile lives at an address that cannot be guessed, and whoever has the address has the profile. Started as above, the service listens on this machine only.
- One time zone, the server's, decides what "today" is.
- Study time that was logged cannot be taken back.
- An address that exists, asked with a method it does not take, is answered "not found" and not "method not allowed".
- The hours in the catalog and the shares that carry over between skills are estimates, kept in one file so that they are easy to argue with and to change.
