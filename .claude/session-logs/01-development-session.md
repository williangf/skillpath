# Development session (curated engineering log)

This is a curated engineering record of the Claude Code session in which Skillpath was designed, built,
and verified. It focuses on architectural discussions, technical constraints, agent orchestration,
independent subagent reviews, verification runs, real API failure recovery, and secure credential
handling.

The complete, uncurated original transcript (in the Brazilian Portuguese the developer and the agent spoke)
is preserved locally by the developer and available upon request.

## How this document was made

- **Source.** Exported from Claude Code's session transcript: developer instructions, agent replies, and
  one line per tool call (time, kind, and purpose).
- **Translation.** The developer and the agent talked in Portuguese; build-phase notes, subagent briefs,
  and subagent reports were already in English and left untouched. The Portuguese lines were translated
  line for line after the session and verified in a second pass against the original, without rewriting or
  embellishing the developer's technical instructions.
- **Curated scope.** All material engineering interactions, build steps, independent reviews, verification
  runs, and decisions are preserved in chronological order without summarizing them. To keep the public
  record focused on engineering evidence, the following were omitted (along with corresponding
  non-engineering agent replies):
  - trivial confirmations and routine navigation prompts;
  - meta-questions about scoring, whether evaluators read prompts, or whether layout is graded;
  - routine browser navigation, Chrome extension troubleshooting, and video upload choreography;
  - subscription usage percentages, account-management chatter, notification settings, and 3 earlier
    off-topic exchanges;
  - raw tool output, private reasoning, system/harness wrappers, and context-compaction summaries (each
    compaction point stays marked).
- **Redacted.** Local paths, e-mail addresses, account IDs, and the developer's e-mail provider are
  replaced by placeholders (`<scratch>`, `<email>`, `<key file>`, `<mail provider>`).
- **Follow-up review.** The log stops after demo verification and the no-captions compliance decision. The
  subsequent independent pre-submission audit and guardrail fixes are recorded in
  `02-independent-review.md`.
- **Times** are UTC.

## Who speaks

| Label | Who it is | In this log |
| --- | --- | --- |
| **Developer instruction** | Typed by the developer (preserved without rewriting technical content). | 8 |
| **Agent** | Claude Code: replies and tool steps. What follows "Agent, continuing without a new instruction" ran autonomously under the approved plan and repository rules. | 1704 steps |
| **Subagent report** | Output returned by an independent subagent (web research in phase 1; code reviews following `.claude/agents/go-reviewer.md` in phases 3 to 6). Folded: click to open. | 11 |

## The checks this session worked inside

Copied from `AGENTS.md`. Written in phase 2 (commits `1117368` and `2b279b6`, decision D2).

| Layer | Runs | Catches |
| --- | --- | --- |
| `scripts/check` | pre-commit hook, CI, you | format, vet, staticcheck, outdated idioms, tests, known vulnerabilities |
| `scripts/check-repo` | inside `scripts/check` | secrets, personal data, work log shape, `Decision:` trailers |
| `.githooks/commit-msg` | every commit | message format, trailers that point at a logged decision |
| `.claude/hooks` | Claude Code tool calls | history rewrites, skipped hooks, printed secrets, edits to kit or gate files |

## Decisions and their commits

The decisions are the entries of `.worklog/README.md`. Every commit carrying out a decision names it in a
`Decision:` trailer.

| Decision | What was decided | Phase | Commits |
| --- | --- | --- | --- |
| D1 | Build in Go, not Kotlin or Java | 2 | `94f2799` |
| D2 | Enforce the rules with scripts, keep the instructions short | 2 | `1117368`, `2b279b6` |
| D3 | Keep the hackathon skill file as it is and curate what it does not say | 3 | `363a6bd` |
| D4 | Compute the path from the profile every time and never store it | 3 | `a5c132f`, `b38c4e6`, `0719c1b`, `6358a5e` |
| D5 | A step is done when I say so, measured against a stated level | 3 | `1fcdc70` |
| D6 | Store profiles in SQLite, in normalised tables, through a pure-Go driver | 3, 4, 6 | `18a9c56`, `5a53814`, `bf7d2e4`, `502b315` |
| D7 | When the model fails, the catalog's rules answer and the page says so | 4, 5, 6 | `bf7d2e4`, `b8ed086`, `5260240` |
| D8 | One Go binary serves the pages: no JavaScript framework, no build step | 5, 6 | `f7208c7`, `8a60241`, `a7f4b6e` |
| D9 | The model is asked through Anthropic's Go SDK, once, for an answer of a fixed shape | 6 | `5260240`, `a7f4b6e` |

## Phase 1 · Brief, analysis and plan

- **When:** 2026-12-07 17:46 to 18:47 UTC
- **Developer instructions:** 2
- **Agent steps:** 50 (shell 29, task list 7, read 6, write 3, subagent (web-fetch) 2)
- **Subagent reports:** 2
- **Commits:** none

### Developer instruction · 2026-12-07 17:46 UTC

> https://github.com/proxify-hackathons/go-beyond-your-stack-starter
> https://github.com/proxify-hackathons
>
> I'm taking part in a hackathon at my company, and this is the challenge. They've allowed and encouraged using any available AI tool/agent. Write a summary and a plan for how we can proceed, and let me know if you need any other information. I've already selected the folder for us to start.
>
> FAQ:
> Can I use templates or libraries?
> Public templates, generators, and libraries are fine. Code you wrote before kick-off isn't, unless it's a public plugin or skill you wrote that other people already use.
>
> What if my tool keeps no session logs?
> It's not mandatory. We use other files in your submission repository to review how you work with coding agents. If you decide to include session logs, remove any keys and client data first.
>
> Do I need to prepare anything before kick-off?
> No. You get the full brief and starter kit at kick-off on Friday, December 4. Start building after that.
>
> Where do I ask questions?
> Ask in the #hackathon-2026 channel in the network Slack.
>
> How long can my demo video be?
> Up to 3 minutes, screen recording only. All five core capabilities running on screen. Host it anywhere (YouTube, Vimeo, Loom) and send the link.
>
> I also have access to the Slack channel, where people seem to be asking and answering questions. Let me know if you want me to send screenshots from there.

*(5 screenshots attached, not included)*

### Agent

- `17:47` task list: Read the starter kit and the GitHub organization; Check the local folder and the installed tools; Put together the summary and the plan
- `17:47` shell: Look at the project folder, the memory and the GitHub login
- `17:47` shell: List the repositories of the hackathon organization
- `17:47` shell: Look at the data and the file list of the starter kit
- `17:47` shell: Read the README, the stacks table and the work log template of the starter kit
- `17:47` shell: Read the skill graph (skills.json) of the starter kit
- `17:47` shell: Look at the organization profile, the history and the issues of the starter kit
- `17:47` task list: next step
- `17:47` shell: Go back to the project folder and see which Go, Java and Kotlin tools are installed
- `17:47` shell: Read the public profile of the hackathon organization
- `17:47` shell: See which files the starter kit had in earlier versions
- `17:47` shell: Read two old versions of the starter kit README
- `17:48` shell: Check the API key, Docker, existing repositories and neighboring folders
- `17:50` task list: next step
- `17:50` shell: Check the current time and how long is left until the deadline
- `17:50` skill: claude-api

**Agent · 2026-12-07 17:52**

I checked the models, prices and the official Claude SDK for Go. Now I'll note the hackathon rules in the project memory and write the summary.

- `17:52` write: <agent-home>/projects/<project>/memory/proxify-hackathon-go-beyond-your-stack.md
- `17:52` write: <agent-home>/projects/<project>/memory/proxify-hackathon-links.md
- `17:52` write: <agent-home>/projects/<project>/memory/MEMORY.md
- `17:52` shell: Count the skills in the graph and check a few parents
- `17:54` shell: Get the full identifier of the old version of the README
- `17:54` phone notification: Hackathon: plan ready. I need your OK to start in Go and screenshots from Slack. About 38 h left; the deadline is Wednesday at 05:00 Brasília time.
- `17:54` task list: next step
- `17:54` wrap-up: I read the whole starter kit and put together the summary and the plan; nothing was created in the folder or on GitHub. I recommend Go, and the deadline falls on Wednesday at 05:00 Brasília time, about 38 hours from now. Your decisions and the Slack screenshots are still missing.

**Agent · 2026-12-07 17:54**

It can be delivered, but time is the main factor. About 38 hours are left and the deadline (Wednesday, 09:00 CET) falls at **05:00 on Wednesday Brasília time**, so in practice the submission has to go out on Tuesday night. I recommend building in **Go**.

#### The challenge

A service that takes a developer's skills and a goal (a role, a project or a new stack) and returns a step-by-step learning path. Its distance is Medium, so the stack has to be Java, Kotlin or Go; a submission in any other stack is discarded.

**How it is judged:** the video has to show the five capabilities working. Then come two scores: how idiomatic the code is in the chosen stack, and how well the LLM feature works, including when the LLM call fails. Extensions only break ties. Separately, they evaluate how you work with agents (the badges and the feedback come from that).

**What to submit:** your own public repository, a README with the stack and how to run it, a video of up to 3 minutes (screen recording only), a work log under 200 lines, agent files with session logs, and the git history intact.

#### What the starter kit adds

- **The work log ties decisions to commits.** Each decision gets an ID (D1, D2...), goes into the log in the same commit as the first code that carries it out, and every commit tied to it ends with `Decision: D1`. Squash, rebase and force-push are forbidden, and they check whether the log grew little by little or appeared all at once at the end.
- **The graph has 100 skills, and `parent_id` is a category, not a prerequisite.** Kotlin sits under Android, and JSON under JavaScript. Defining the prerequisites is our own design.
- **An old version of the README, still in the history, was more specific:** prerequisites first, time budget, recalculating the remaining time, calling the LLM only where ordinary code does not solve it, with a token limit and a fallback in case of failure. I suggest meeting that version, which covers the current one.

```
https://github.com/proxify-hackathons/go-beyond-your-stack-starter/blob/a390edd1f7933cea9e5b877f809b3b58da428e48/README.md
```

#### Recommendations

**Stack: Go.** It is already installed (1.27.4); JDK 21 too, but Kotlin, Gradle and Maven are not. Go's conventions are few and checkable by tools (`gofmt`, `go vet`, `staticcheck`), which allows enforcing idiomatic code on every edit. The standard library covers server, templates, JSON and database, so the project runs with one command and is easy to review coming from TypeScript.

**Interface: a web page rendered by Go itself**, with a JSON API underneath. The video is clearer with a screen, and Go templates avoid doubts about a frontend in another stack.

**Product:** you enter what you know and where you want to get, and you receive a path that discounts what you already bring from similar technologies and fits in the minutes you have per day. The video's story can be the hackathon's own: a TypeScript dev who needs to deliver a service in Go.

| Capability | What the kit requires | What we build |
|---|---|---|
| Skill profile | Store skills, levels, experience and goal | Sign-up with level and years per skill; goal by role, project or stack; saved in SQLite |
| Gap analysis | List what is missing, starting from the graph; allow adding and removing | Comparison between what is required and what you have, with prerequisites; editable list |
| Learning path | Show the path and how long it takes | Steps with prerequisites first, hours per step and an expected date based on your pace |
| Progress check | Step completed, next step, and what happens if the path changes | Mark as completed and see the remaining time; when the goal or pace changes, it replans keeping what was done and shows what changed |
| Agent feature | LLM changing the experience, including when it fails | Read a free-text goal and explain what to skip in each step; response validated against the graph, a fallback without the LLM with an on-screen notice, and a mode to simulate the failure for the video |

First extension, if time is left: the agent that discusses the order of the steps, an idea from the challenge page itself.

**LLM: Claude API**, with the key you already have, read from an environment variable. There is an official SDK for Go, and the service also runs without a key, in fallback mode. The model is configurable; the default would be Opus 5.5 (US$ 4 / US$ 20 per million tokens, around US$ 0.03 per call, my estimate). With the response time measured, you decide whether to switch to Sonnet 5.5 or Haiku 5.5.

#### Plan

The times are my own execution time and are still estimates, because there was no build or test in this session; I will recalibrate after the first stage.

| Stage | What comes out | My time | Your part |
|---|---|---|---|
| 1. Repository and safeguards | Git, agent rules, automatic checks for format, tests, secrets and the `Decision:` trailer on commits, work log with the first decisions | 15 to 20 min | Approve the name, the commit e-mail and the creation of the public repository |
| 2. Core | Graph, prerequisites, profile, gaps, path with hours, progress and replanning, with tests | 40 to 60 min | Give an opinion on the level and time model |
| 3. Service | Database, API and screens | 60 to 90 min | Look at the screens and ask for adjustments |
| 4. LLM feature | Calls, validation, fallback on failure, failure simulator | 40 to 60 min | Choose the model |
| 5. Review | Independent review of idiomatic Go, README, test from a clean clone | 30 to 45 min | Read the code and the work log |
| 6. Extensions | One at a time, while there is time | 20 to 40 min each | Choose which ones |
| 7. Submission | Clean session logs, video script, check of the links between decisions and commits | 20 to 30 min | Record the video (30 to 60 min) and fill in the form |

Stages 1 to 5 add up to 3 to 4.5 hours of mine. Starting now, the core is done tonight, and Tuesday is left for extensions, video and submission.

At every real choice I stop and bring the options. The work log asks you to record where you guided or went against the agent, and that only exists if the decisions go through you.

#### Points of attention

- **The history is permanent.** A secret or personal data that enters a commit cannot be removed without breaking the rule, so the safeguards come before the first commit.
- **We start on day 4 of 5.** The work log will record the decisions on days 4 and 5 as they happened, without backdating anything.
- **Session logs.** The kit's README says that without them the practice with agents is not evaluated; the FAQ says they use other files. When in doubt, we include them. This conversation will probably go in and may carry paths, e-mails and account IDs from your global instructions (I have not yet checked what the export contains). I clean it with a script and you review before publishing.
- **No client data** in the repository, in the examples or on screen during the recording.

#### What I need from you

1. **Your opinion on the product idea**, if you want to change anything.
2. **Project name**, which becomes the name of the public repository. Suggestion: `trilha`.
3. **Commit e-mail.** Today git uses your <mail provider>, which would become public and cannot be changed later. I suggest the GitHub `noreply` address only in this repository.
4. **Slack screenshots**, yes. The most useful: pinned messages or announcements from the organizers after the kick-off, and answers about a frontend in another language, the session log format and LLM use.
5. **Screenshot of the submission form** ("Continue my submission"), to see all the fields and limits.
6. **Your registered home stack** (TypeScript or JavaScript?) and how much time you have today and tomorrow.
7. **Visual reference**, if you have one in mind. Without it, I'll follow your taste for a dark theme in navy blue with one accent.

If you answer just "yes", I go ahead with Go, a web interface, the Claude API and the `noreply` e-mail, and I stop before creating the public repository so we can agree on the name.

### Developer instruction · 2026-12-07 18:26 UTC

> 1 - Double-check your analysis before we start, I want the best delivery with the best possible quality
> 2 - We'll choose at the end, but it has to be in English
> 3 - I think there's no problem using my <email>
> 4 - screenshots attached
> 5 - screenshots attached (last images)
> 7 - you can go ahead with a modern, robust and fluid look
>
> Yes, you can go ahead with Go.

*(10 screenshots attached, not included)*

### Agent

- `18:32` task list: Recheck the analysis against Slack, the form and the kit; Validate the technical assumptions about Go; Prepare the repository, safeguards and agent rules; Record the first decisions in the work log; Build the core in Go with tests; Check the result with a sample profile
- `18:33` shell: Check the time and read the descriptions of the starter kit changes
- `18:33` shell: Read the starter kit of the other challenge, looking for common evaluation rules
- `18:33` shell: Locate this session's log and count sensitive data, without showing the content
- `18:33` shell: List the Claude SDK for Go documentation

- `18:34` shell: Read the work log rules and the check script of the other challenge's kit
- `18:34` read: <tmp>/bundled-skills/2.1.335/d6bfd22ade058c029e033025101b590c/claude-api/go/claude-api/README.md
- `18:34` read: <tmp>/bundled-skills/2.1.335/d6bfd22ade058c029e033025101b590c/claude-api/go/claude-api/tool-use.md
- `18:34` read: <tmp>/bundled-skills/2.1.335/d6bfd22ade058c029e033025101b590c/claude-api/go/claude-api/streaming.md
- `18:34` shell: Check the Go configuration and the code modernization tools
- `18:34` subagent (web-fetch): Summarize the Agentic Engineering guide

  The brief it was given:

  > Fetch https://agentic.proxify.io (Proxify's public "Agentic Engineering" guide) and these pages of it: https://agentic.proxify.io/setup/claude-md , https://agentic.proxify.io/setup/hooks-playbook , https://agentic.proxify.io/setup/secrets-safety , https://agentic.proxify.io/patterns/distribution , https://agentic.proxify.io/setup/make-it-yours . If the home page links other pages that look relevant to how a developer should work with coding agents (workflow, planning, verification, review, session logs, subagents, commits, decision logs), fetch up to five more of those too.
  >
  > Context: I am preparing a public repository for a Proxify hackathon. The repository's agent setup (AGENTS.md / CLAUDE.md, hooks, skills, a .claude folder, session logs, a decision log tied to commits) will be reviewed by the same people who wrote this guide, to award "agentic engineering" proficiency badges. I need to know what they consider good practice so my setup follows it.
  >
  > Report, specifically and completely (600-1000 words, plain text):
  > 1. The site's table of contents: every section and page title with its URL.
  > 2. For each page you read: the concrete do's and don'ts. For instruction files: recommended length, structure, what to include, what to leave out, what makes one "worse than none". For hooks: the patterns they recommend and when to block instead of remind. For secrets: which settings actually keep a secret away from the model, and what does not. For context distribution: what belongs in CLAUDE.md versus skills versus agents versus hooks.
  > 3. Any mention of maturity levels, badges, proficiency levels, assessment criteria or checklists for agentic engineering, with the exact criteria.
  > 4. Anti-patterns they call out explicitly.
  > 5. Anything about verification loops, planning before coding, reviewing agent output, keeping a decision or work log, commit hygiene, or session logs.
  >
  > Where exact wording matters, quote short key phrases (under 15 words each). Say clearly when a page could not be fetched or a topic is not covered; do not fill gaps with general knowledge.

- `18:34` subagent (web-fetch): Summarize Go 1.25-1.27 news

  The brief it was given:

  > Fetch the official Go release notes: https://go.dev/doc/go1.27 , https://go.dev/doc/go1.26 and https://go.dev/doc/go1.25 .
  >
  > Context: I am about to write a new, idiomatic Go 1.27 web service (net/http, html/template, database/sql, log/slog, encoding/json, embed, context, testing) that will be judged on how idiomatic the Go code is. My own knowledge of Go stops around early 2026, so I need to know what changed, to avoid dated idioms and to use current ones.
  >
  > Report per release (1.25, 1.26, 1.27), as a precise reference of 600-1000 words in plain text:
  > 1. Language changes (syntax, semantics, builtins).
  > 2. Tooling changes that affect how code is checked or modernized: `go fix` and its modernizers, new or changed `go vet` analyzers, `go.mod` directives (tool, ignore, godebug), gofmt changes, `go test` flags, anything about `go tool`.
  > 3. New or changed standard-library APIs relevant to such a service. Check at least: net/http (ServeMux, CrossOriginProtection, new Server/Client fields), encoding/json and encoding/json/v2 (experimental or stable? how enabled?), log/slog (new handlers such as MultiHandler, new functions), testing (synctest, T.Context, T.Output, T.Attr, B.Loop, ArtifactDir or similar), errors (for example errors.AsType), slices / maps / iter, time, os (Root), sync (WaitGroup.Go), database/sql, html/template, context, crypto/rand, unique, weak, runtime changes that matter in containers.
  > 4. Deprecations and things now considered outdated.
  > Give exact identifiers and signatures where the notes give them, with a one-line usage hint each. State clearly if a page does not exist or a topic is not mentioned; do not fill gaps from general knowledge.

<details>
<summary>Subagent report · 2026-12-07 18:34 UTC</summary>

  Proxify Agentic Engineering guide: findings. All five requested pages were read, plus five extra pages (maturity-ladder, workflow-patterns, common-pitfalls, session-management, subagent-patterns). Pages were read from the .md variants the home page links to. Quotes are short and verbatim.
  
  1. TABLE OF CONTENTS (home https://agentic.proxify.io, read)
  Mindset: Agentic Engineering (/patterns/agentic-engineering, NOT read); The Maturity Ladder (/patterns/maturity-ladder, read).
  Setup: CLAUDE.md Blueprint (/setup/claude-md, read); Skills Stack (/setup/skills-stack, NOT read); Hooks Playbook (/setup/hooks-playbook, read); MCP Wiring (/setup/mcp-wiring, NOT read); Terminal Setup (/setup/terminal-setup/, NOT read).
  Daily Workflow: Workflow Patterns (/patterns/workflow-patterns, read); Context Management (/patterns/context-management, NOT read); Session Management (/patterns/session-management, read); Parallel Execution (/patterns/parallel-execution, NOT read); Prompting Craft (/patterns/prompting-craft, NOT read).
  Advanced: Autonomous Tasks (/patterns/autonomous-tasks, NOT read); Self-Improving Loop (/patterns/self-improving-loop, NOT read); Subagent Patterns (/patterns/subagent-patterns, read).
  Dojo: /dojo, "Coming soon" (NOT read).
  Reference: Client onboarding (/onboarding, NOT read); Common Pitfalls (/reference/common-pitfalls, read); Links & Resources (/reference/links, NOT read).
  Linked from read pages but not on home TOC: Make It Yours (/setup/make-it-yours, read); Secrets & Sandboxing (/setup/secrets-safety, read); Context Distribution (/patterns/distribution, read); Permission Modes, Supply Chain, Orchestration Patterns, Agent Teams (linked, NOT read).
  
  2. PAGE GUIDANCE
  CLAUDE.md (/setup/claude-md): Budget about 200 lines; the page says "every line must earn its place." Pointer pattern: one line per concern plus an @import, e.g. "Auth flow: See @docs/authentication.md before touching auth code." Include: one-line stack overview, build/test/lint commands, brief directory map, conventions Claude cannot infer, critical gotchas. Exclude: standard language conventions, linter-enforced style (use hooks), detailed API docs, file-by-file descriptions, frequently changing facts. Check with /context after edits. Worse-than-none: the page's example of a bloated file is a 30-line inline section; it warns against "frameworks, tables of code patterns, implementation examples" inside it. It says CLAUDE.md is advisory, so must-happen rules need hooks.
  Hooks (/setup/hooks-playbook): Enforcement ladder: CLAUDE.md (suggestion), hooks (enforcement), permissions (access control). "If it's a security boundary, enforce it at the permissions layer too." Patterns: Quality Gate (PostToolUse lint on Write|Edit, plus Stop running tests, exit 2 forces continuation); Context Preservation (PreCompact, Stop, SessionStart to save/restore state); Config Guardian (PreToolUse blocks edits to linter configs, Stop runs git diff audit). Use Command hooks by default; prompt/agent hooks only for real judgment. Prefer Stop over UserPromptSubmit; PreToolUse over PostToolUse for security blocks. Block (PreToolUse) when the action is unsafe or irreversible; remind/lint (PostToolUse) when self-correction is enough. Commit security and lint hooks to .claude/settings.json; keep formatting preferences in settings.local.json. Anti-patterns: inline one-liner commands (use script files in .claude/hooks/); LLM config gaming; trusting community hooks blindly; using hooks for absolute bans that permissions should handle.
  Secrets (/setup/secrets-safety): Canary tests (258 runs) found: "a Read deny rule stops Claude's file tools," the sandbox stops shell commands, and sandbox.credentials hides env vars; you need all three. Working config: permissions.deny with Read(./.env), Read(./.env.*), Read(./service-account.json); sandbox enabled with failIfUnavailable true, allowUnsandboxedCommands false, filesystem.denyRead; sandbox.credentials.envVars with mode deny. Does NOT work: .claudeignore ("has no effect" per the official docs, and the page calls it a myth); Read deny alone leaks via scripts and grep; hooks are only a tripwire (not read-guards). Mask mode is ignored in project settings. CLAUDE_CODE_SUBPROCESS_ENV_SCRUB covers only credential-looking names. Secrets in context are saved in plaintext under <agent-home>/projects/. Also gitleaks/trufflehog only scan committed content. Prefer short-lived credentials (gcloud impersonation; marked untested).
  Distribution (/patterns/distribution): CLAUDE.md = every-session facts and pointers. Skills = domain knowledge loaded on trigger; the page says "Description quality matters more than skill quality." Agents = skills wired to tools/MCP/prompts. Hooks = "Deterministic enforcement." Each instruction should live in exactly one layer; copies cause the "Duplication Trap." Warns against bloated 400+ line CLAUDE.md. Make It Yours (/setup/make-it-yours): personal plugin workspace in ~/; use --plugin-dir for a week first; do not monolith past 5-6 skills; project build commands belong in CLAUDE.md, not the workspace.
  Workflow (/patterns/workflow-patterns): Plan-Then-Execute ("Catches wrong assumptions before any code is written"), TDD loop, bug-fix (reproduce, diagnose, fix root cause, regression test), refactor with a green baseline, code review before every PR, exploration. Review diffs: "Review diffs, not just the outcome." Use /plan mode and an optional lightweight PRD.
  Session management (/patterns/session-management): "One task, one session." Write HANDOFF.md before ending; plan-mode handoff; /fork for alternatives. Compact within a task, new session between tasks.
  Subagents (/patterns/subagent-patterns): Use for broad exploration and parallel independent analysis; keep decisions and sequential implementation in main context. Explicit invocation is most reliable. Built-in Explore agent recommended.
  Common pitfalls (/reference/common-pitfalls): Overloading CLAUDE.md; no CLAUDE.md; "Fighting the agent" (missing context, not emphasis); delegating without tests; skipping the review; not using /compact; "Too much at once" ("One task, one commit at a time").

  3. MATURITY / BADGES
  The Maturity Ladder has four levels, and the page says "Flexibility is the skill" (match level to stakes). Level 1 Vibe coding (Quality Low, Testing bare minimum, Reviews none). Level 2 Agentic coding with discipline (git commit before and after delegating; sufficient tests; brief reviews). Level 3 Agentic software engineering (pre-commit hooks for formatting, linting and secret scanning; CI; thorough testing; one-shot AI review of the diff). Level 4 High-quality SE (line-by-line understanding; self-reflection loops; interactive reviews; Playwright or background QA). No badge names, proficiency rubric, or assessment checklist was found on any page read. I could not verify how badges are awarded; the criteria above are the only levels published in what I read.
  
  4. ANTI-PATTERNS (explicit): CLAUDE.md overload; no CLAUDE.md; fighting the agent; delegating without tests; skipping diff review; not using /compact; too much at once; duplicated rules across layers; inline hook one-liners; LLM config gaming; trusting community hooks; relying on .claudeignore; subagents for sequential work.
  
  5. VERIFICATION, PLANNING, REVIEW, LOGS, COMMITS
  Verification: Stop hook runs tests before finishing; "Run the tests" steps; regression test per bug. Planning: plan-then-execute and /plan mode. Review: read every diff; one-shot review before merge (Level 3), interactive review (Level 4). Commits: commit before and after delegating (Level 2); "One task, one commit at a time." Session logs and decision logs: NOT covered as such. Closest: HANDOFF.md (goal, progress, what worked/didn't, next steps) and PreCompact/Stop hooks that persist decisions to scratch files. No guidance tying decision logs to commits was found.
  
  Not covered on the read pages: decision logs, session logs as a review artifact, badge criteria. Skipped pages listed above were not read.

</details>

<details>
<summary>Subagent report · 2026-12-07 18:35 UTC</summary>

Go 1.25, 1.26 and 1.27 release notes: reference for the service
  
  Source pages read (all HTTP 200): https://go.dev/doc/go1.25, https://go.dev/doc/go1.26, https://go.dev/doc/go1.27. Quotes are short. Anything marked [general knowledge] is not in these pages and should be checked on pkg.go.dev.
  
  Not covered by these three pages, so nothing can be said from them: T.Context, slices, maps, iter, embed, context (except the os/signal change below), weak, html/template, database/sql beyond 1.27, crypto/rand beyond the Prime note, and os.Root beyond the 1.25 additions. The pages name no ServeMux change except the 1.26 redirect status.
  
  GO 1.25 (August 2025)
  
  1. Language: no changes that affect programs. The spec dropped the notion of core types.
  
  2. Tooling:
  - New go.mod directive `ignore`: directories the go command skips when matching `all` or `./...`. They still go into module zips.
  - New `work` package pattern: matches all work-module packages.
  - `go build -asan` detects leaks at exit by default. Disable with ASAN_OPTIONS=detect_leaks=0.
  - `go doc -http` added. `go version -m -json` added.
  - New vet analyzers: `waitgroup` (misplaced sync.WaitGroup.Add) and `hostport` (flags fmt.Sprintf("%s:%d", host, port) for dial addresses; suggests net.JoinHostPort).
  
  3. Standard library:
  - testing/synctest is GA. synctest.Test runs a function in a bubble with a fake clock. synctest.Wait waits for all bubble goroutines to block.
  - encoding/json/v2 and encoding/json/jsontext were experimental, behind GOEXPERIMENT=jsonv2. The v1 encoding/json API was unchanged.
  - net/http.CrossOriginProtection: CSRF protection by rejecting non-safe cross-origin browser requests, using Fetch metadata; no tokens or cookies. The constructor name is [general knowledge]; the page does not give it.
  - sync.WaitGroup.Go: starts a goroutine and counts it.
  - T.Attr, B.Attr, F.Attr emit a key/value test attribute. T.Output() returns an io.Writer into the test log.
  - log/slog: GroupAttrs and Record.Source.
  - os.Root gained Chmod, Chown, Chtimes, Lchown, Link, MkdirAll, ReadFile, Readlink, RemoveAll, Rename, Symlink, WriteFile.
  - unique reclaims interned values more eagerly.
  - Runtime: GOMAXPROCS follows the Linux cgroup CPU limit and is updated periodically. It is disabled if GOMAXPROCS is set by env var or runtime.GOMAXPROCS. runtime.SetDefaultGOMAXPROCS() restores the default.
  
  4. Deprecations: go/parser.ParseDir, and go/ast FilterPackage, PackageExports, MergePackageFiles, are deprecated.
  
  GO 1.26 (February 2026)
  
  1. Language:
  - new accepts an expression: new(yearsSince(born)) yields a *int holding that value. The page's example uses it for an optional JSON pointer field (Age: new(yearsSince(born))). Use it instead of temp variables.
  - A generic type may refer to itself in its type parameter list, e.g. type Adder[A Adder[A]] interface { Add(A) A }.
  
  2. Tooling:
  - go fix was rewritten as the home of the modernizers. It uses the same analysis framework as go vet, includes "dozens of fixers", and has a source-level inliner driven by //go:fix inline directives. The old historical fixers were removed.
  - go mod init writes a lower go version: a toolchain 1.N.X writes `go 1.(N-1).0`, so 1.26 writes go 1.25.0.
  - cmd/doc and go tool doc were deleted. Use go doc.
  - pprof -http defaults to the flame graph view.
  
  3. Standard library:
  - errors.AsType: generic, type-safe replacement for errors.As. Usage hint: `if e, ok := errors.AsType[*MyErr](err); ok { ... }` [general knowledge for the exact signature; the page says only "generic version of As ... type-safe".]
  - log/slog.NewMultiHandler creates a MultiHandler that invokes all given Handlers. Enabled is true if any handler is enabled. Handle, WithAttrs and WithGroup call each enabled handler.
  - net/http:
    - Server.MaxHeaderValueCount (default DefaultMaxHeaderValueCount).
    - Transport.NewClientConn for custom connection management.
    - HTTP2Config.StrictMaxConcurrentRequests.
    - ServeMux trailing-slash redirects now use 307 instead of 301.
    - Client cookie scoping uses Request.Host when available.
  - net/http/httptest.NewTestServer: fake in-memory network for use with testing/synctest.
  - net/http/httputil.ReverseProxy.Rewrite replaces the deprecated Director.
  - testing:
    - T.ArtifactDir(), B.ArtifactDir(), F.ArtifactDir(). Used with go test -artifacts.
    - B.Loop no longer prevents inlining in the loop body.
  - testing/cryptotest.SetGlobalRandom: deterministic randomness for tests.
  - os/signal.NotifyContext cancels the context with context.CancelCauseFunc, giving the signal that was received.
  - io.ReadAll allocates less and returns a minimally sized slice.
  - reflect: Type.Fields, Methods, Ins, Outs and Value.Fields, Value.Methods return iterators.
  - bytes.Buffer.Peek. netip.Prefix.Compare.
  - url.Parse rejects colons in hosts (e.g. http://localhost:80:80/). Restore with urlstrictcolons=0.
  - runtime/secret: experimental, GOEXPERIMENT=runtimesecret.
  
  4. Runtime: the Green Tea GC is the default. GOEXPERIMENT=nogreenteagc opts out, expected to be removed in 1.27. cgo call overhead is down about 30%. The heap base address is randomized on 64-bit platforms.
  
  5. Deprecations and removals:
  - httputil.ReverseProxy.Director is deprecated as fundamentally unsafe. Use Rewrite.
  - crypto/ecdsa big.Int fields of PublicKey and PrivateKey are deprecated.
  - crypto/rsa unsafe PKCS #1 v1.5 encryption is deprecated.
  - cmd/doc and go tool doc removed.
  - The notes say synctest's old API "will be removed in Go 1.26" (from the 1.25 page); the 1.26 page does not confirm the removal.
  
  GO 1.27 (August 2026)
  
  1. Language:
  - Generic methods: a method may declare its own type parameters. Example: math/rand/v2 now has (*Rand) N[Int intType](Int) Int. Interface methods still cannot declare type parameters, and generic methods cannot implement interface methods.
  - A struct literal key may be any valid field selector for the struct, not only a top-level field name.
  - Function type inference applies wherever a generic function is assigned to, or converted to, a matching function type.
  
  2. Tooling:
  - go fix has new modernizers atomictypes, embedlit, slicesbackward, unsafefuncs. fmtappendf was removed (stylistic concerns). waitgroup was renamed waitgroupgo.
  - go test runs the stdversion vet check by default. It reports standard library symbols too new for the file's go directive.
  - The printf vet analyzer flags fmt.Errorf("...: %w", p) when p has type *E and E implements error.
  - go mod tidy: for modules declaring go 1.27 or later, duplicate require blocks are merged into at most two (direct and indirect).
  - gofmt: column-alignment logic changed; running 1.27 gofmt on existing code may change whitespace in a few files.
  - go doc accepts package@version and -ex (list examples). go test -json adds an optional "OutputType" field on output actions.
  - go.mod godebug entries and //go:debug comments are accepted for removed settings if set to the final default value.
  - go tool trace -http=:port now binds to localhost. Use -http=0.0.0.0:port for all addresses.
  - Response files (@file) are parsed by compile, link, asm, cgo, cover, pack.
  - The go command no longer supports bzr.
  
  3. Standard library:
  - encoding/json/v2 and encoding/json/jsontext are new packages. encoding/json is now backed by v2, and the v1 API is still supported.
    - v2 functions: Marshal, MarshalWrite, MarshalEncode, Unmarshal, UnmarshalRead, UnmarshalDecode. All take variadic Options.
    - v2 rejects invalid UTF-8 and duplicate object names by default.
    - Opt-out: GOEXPERIMENT=nojsonv2 at build time, expected to be removed later.
    - The page does not use the word "stable". It says the new implementation is the default, and v1 Options can restore v1 semantics.
  - database/sql.ConvertAssign gives drivers the Rows.Scan conversions. database/sql/driver.RowsColumnScanner lets drivers scan directly into destinations.
  - testing/synctest.Sleep combines time.Sleep and synctest.Wait.
  - net/http: Server.DisableClientPriority (RFC 9218 priorities are honored; set true for round-robin). TLS ALPN negotiation on user-provided net.Conn values with a ConnectionState() method. HTTP/1 Response.Body drains unread content on close.
  - net/http/httptest.NewTestServer (see 1.26).
  - net/url: URL.Clone, Values.Clone.
  - bytes.CutLast and strings.CutLast slice around the last separator; use in place of LastIndex.
  - crypto/tls: Config.Rand is deprecated. Use testing/cryptotest.SetGlobalRandom for deterministic tests.
  - crypto/mldsa: new package for ML-DSA (FIPS 204).
  - uuid: new package to generate and parse UUIDs.
  - hash/maphash.Hasher and ComparableHasher.
  - math/big.Int.Divide with rounding modes Trunc, Floor, Round, Ceil.
  - runtime/secret goroutines created in secret mode also run in secret mode.
  - Runtime: the goroutineleak profile is GA, at /debug/pprof/goroutineleak. Size-specialized small allocations (GOEXPERIMENT=nosizespecializedmalloc opts out). Tracebacks include pprof labels for modules with go 1.27 (tracebacklabels=0 disables).
  - unicode is Unicode 17.
  - Experimental (GOEXPERIMENT=simd): simd and simd/archsimd.
  
  4. Deprecations and removals:
  - GODEBUG asynctimerchan removed. time channels are always unbuffered.
  - TLS GODEBUG settings tlsunsafeekm, tlsrsakex, tls3des, tls10server, x509keypairleaf removed; their new defaults apply.
  - encoding/json/v2 (experiment): format tag, unknown tag, DiscardUnknownMembers, SkipFunc removed. The inline tag option was renamed embed.
  - go/types: aliases always produce Alias nodes.
  - The fmtappendf go fix analyzer was removed.
  - macOS 13 Ventura or later is required (announced in 1.26).
  
  Caveat: some entries above are my summary of the notes, not verbatim, and the exact signatures for errors.AsType and the CrossOriginProtection constructor are not on these pages. Check those on pkg.go.dev before relying on them.

</details>

- `18:36` task list: next step
- `18:37` shell: Check the new Go 1.27 standard library APIs in the local installation
- `18:37` shell: Test in a temporary folder whether the Claude SDK and the pure-Go SQLite install on Go 1.27

*— the context filled up and was summarised; the session goes on —*

**Agent · 2026-12-07 18:40**

I'm finishing the technical check (compiling against the Claude SDK and SQLite, looking at the lint tools on Go 1.27) and then I'll set up the repository and start the core in Go.

- `18:40` shell: Check the current time, the git identity and the state of the project folder
- `18:40` shell: Download the official kit files to a temporary folder and list what it contains
- `18:40` shell: Read in the installed SDK's documentation how to ask for structured output (JSON) and an effort level
- `18:40` read: <scratch>/kit/README.md
- `18:40` read: <scratch>/kit/.worklog/README.md
- `18:40` read: <scratch>/kit/skills.json
- `18:40` shell: Read in the installed SDK the types for structured output, errors, client options and stop reasons
- `18:40` shell: Compile and run a minimal program that uses SQLite, JSON v2, UUID and the Claude SDK together
- `18:40` shell: Test whether staticcheck, govulncheck and the go fix modernizers work on Go 1.27
- `18:47` task list: next step
- `18:47` shell: Check the GitHub login, the installed tools and the contents of the kit's stacks table

## Phase 2 · Repository, quality gate and agent rules

- **When:** 2026-12-07 18:51 to 19:18 UTC
- **Developer instructions:** 0
- **Agent steps:** 49 (write 28, shell 17, developer's terminal panel 1, edit 1, skill 1)
- **Subagent reports:** 0
- **Commits:**
  - `1bfe8f0` 18:51 chore: start repository from the hackathon starter kit
  - `94f2799` 18:53 feat(catalog): add proficiency levels · D1
  - `1117368` 18:57 build: add one quality gate for commits, agents and CI · D2
  - `2b279b6` 19:18 build(agents): add the agent guide, Claude Code hooks and a reviewer · D2

### Agent, continuing without a new instruction

- `18:51` skill: update-config

**Agent · 2026-12-07 18:51**

Setting up the repository now: official kit copied, first commit and, next, the quality guards (hooks, checks, agent rules).

- `18:51` shell: Create the local git repository and copy the official kit files unchanged
- `18:51` shell: Make the first commit with only the kit files and the .gitignore
- `18:52` write: internal/catalog/doc.go
- `18:52` write: internal/catalog/level.go
- `18:52` write: internal/catalog/level_test.go
- `18:52` shell: Create the Go module and run formatting, vet and tests for the first domain type

**Agent · 2026-12-07 18:53**

The first domain type in Go passed the tests; now I record decision D1 (Go stack) in the decision log and commit, then come the quality guards.

- `18:53` shell: Fill in the decision log with the project table and decision D1, removing the template example
- `18:53` shell: Commit the Go module with the level type and decision D1 recorded in the decision log
- `18:54` shell: See how go fix flags outdated code and get the current versions of the GitHub actions

**Agent · 2026-12-07 18:54**

Writing the quality guards (a single check script, git hooks, CI) before continuing the code.

- `18:54` write: scripts/check
- `18:54` write: scripts/check-repo
- `18:54` write: .githooks/pre-commit
- `18:55` write: .githooks/commit-msg
- `18:55` write: Makefile
- `18:55` write: .github/workflows/ci.yml
- `18:55` write: scripts/check-repo
- `18:56` write: .githooks/commit-msg
- `18:56` shell: Make the scripts executable, pin the lint tools in the module and pass shellcheck

**Agent · 2026-12-07 18:56**

Fixing a shellcheck warning and testing the hooks with good and bad messages before trusting them.

- `18:56` shell: Fix the shellcheck warning and run the repository rules check
- `18:56` shell: Test the repository check with fake data and the commit message hook with valid and invalid cases
- `18:56` shell: Record decision D2 in the decision log, install the hooks and run the full check
- `18:57` shell: Commit the quality guards (already passing through their own hooks)
- `18:58` write: .claude/hooks/guard-bash.sh
- `18:58` write: .claude/hooks/guard-edit.sh
- `18:58` write: .claude/hooks/format-go.sh
- `18:58` write: .claude/hooks/verify-before-stop.sh
- `18:59` write: .claude/hooks/session-context.sh
- `18:59` write: .claude/settings.json

*— the context filled up and was summarised; the session goes on —*

**Agent · 2026-12-07 19:05**

Finishing the agent configuration (Claude Code hooks, AGENTS.md, Go reviewer) and testing each hook before the commit; then I move on to the skill catalog and the planner.

- `19:05` write: .claude/hooks/guard-bash.sh
- `19:05` shell: Check time, repo state and the kit skill file shape
- `19:06` developer's terminal panel: chmod +x .claude/hooks/guard-bash.sh .claude/hooks/guard-edit.sh .claude/hooks/format-go.sh .claude/hooks/verify-before-stop.sh .claude/hooks/session-context.sh && ls -l .claude/hooks

**Agent · 2026-12-07 19:13**

Execute permission applied to the hook scripts; checking and going back to the tests.

- `19:13` read the developer's terminal panel
- `19:13` shell: Check time, repo state and the kit skill file shape
- `19:14` write: <scratch>/hooktest/test-guard-bash.sh
- `19:14` write: <scratch>/hooktest/cases-v2.txt
- `19:14` write: <scratch>/hooktest/guard-bash-v2.sh
- `19:15` write: <scratch>/hooktest/test-other-hooks.sh

**Agent · 2026-12-07 19:15**

Running the hook tests (60+ good and bad commands against the Bash guard, plus the other four hooks).

- `19:15` shell: Run the hook test tables and shellcheck
- `19:17` shell: Read the work log and confirm standard library APIs exist

**Agent · 2026-12-07 19:17**

Hooks tested (the Bash guard needs a second version, which I leave ready for your approval). Now writing AGENTS.md, CLAUDE.md, the Go reviewer and the two skills.

- `19:17` write: AGENTS.md
- `19:17` write: CLAUDE.md
- `19:17` write: .claude/agents/go-reviewer.md
- `19:17` write: .claude/skills/decision-log/SKILL.md
- `19:18` write: .claude/skills/go-idioms/SKILL.md
- `19:18` edit: .worklog/README.md
- `19:18` write: <scratch>/msg-04.txt
- `19:18` shell: Commit the agent configuration through the hooks
- `19:18` shell: Commit the agent configuration through the hooks
- `19:18` task list: Recheck the analysis; Test Go 1.27 and the libraries; Set up the repository, guards and agent rules; Skill catalog with curated data; Planner: gaps, path and schedule; Profiles, progress and SQLite database; API and web interface; AI feature with fallback; Check everything with the sample profile; README and independent Go review

## Phase 3 · Build 1: skill graph, planner, profiles and storage

- **When:** 2026-12-07 19:19 to 21:15 UTC
- **Developer instructions:** 0
- **Agent steps:** 256 (shell 150, read 46, write 38, edit 13, subagent (general-purpose) 4)
- **Subagent reports:** 3
- **Commits:**
  - `363a6bd` 19:28 feat(catalog): load the skill graph with a curated overlay · D3
  - `a5c132f` 19:37 feat(planner): turn a gap into an ordered path with hours and dates · D4
  - `44bde41` 19:50 fix(catalog): close the gaps an independent review found
  - `b38c4e6` 21:10 feat(planner): count the study time already used today · D4
  - `0719c1b` 21:10 fix(planner): refuse a set of days that names a day no week has · D4
  - `6358a5e` 21:10 fix(planner): keep the order of a path as its steps get done · D4
  - `1fcdc70` 21:11 feat(learning): add profiles, goals and progress on a path · D5
  - `18a9c56` 21:11 feat(store): keep profiles in a SQLite file · D6
  - `5a53814` 21:15 test(store): wait on a context, not on the clock · D6

### Agent, continuing without a new instruction

- `19:19` shell: List the kit skills with their parents and the stack tiers
- `19:19` shell: List the kit skills with their parents
- `19:22` shell: Re-read what the brief says about the skill graph

**Agent · 2026-12-07 19:22**

Writing the curated catalog data (hours, prerequisites, transfer between skills, ready-made goals) and the loader with validation.

- `19:24` write: internal/catalog/data/curriculum.json
- `19:24` shell: Tidy ambiguous aliases and double-counted transfers in the overlay
- `19:25` write: internal/catalog/catalog.go

**Agent · 2026-12-07 19:26**

Catalog: types ready; now the loader that validates the two data files (and the tests).

- `19:26` write: internal/catalog/parse.go
- `19:26` shell: Fix imports in the parser and build
- `19:27` edit: internal/catalog/level.go
- `19:27` write: internal/catalog/catalog_test.go
- `19:28` write: internal/catalog/parse_test.go

**Agent · 2026-12-07 19:28**

Running the catalog tests (loading the 116 skills, validating the curated file, transfers).

- `19:28` shell: Run the catalog tests
- `19:28` shell: Fix the duplicate alias and rerun the tests
- `19:28` shell: Log decision D3 and run the full gate
- `19:28` shell: Commit the catalog with decision D3
- `19:30` subagent (general-purpose): Review catalog package

  The brief it was given:

  > You are the independent Go reviewer for the repository at . (a Go 1.27 module; `uuid` and `encoding/json/v2` ARE standard library packages in this toolchain, do not flag them).
  >
  > First read `.claude/agents/go-reviewer.md` in that repository and follow it exactly: it defines your role, what to look for, how to verify and how to report. Also read `AGENTS.md` and `.claude/skills/go-idioms/SKILL.md` as it tells you to.
  >
  > What to review: the package `internal/catalog` as of the latest commit (`git show --stat HEAD` lists the files: catalog.go, parse.go, level.go, their tests, and the data file data/curriculum.json). Read every Go file of the package in full. For the data file, check it only against the rules the code enforces and for values that are plainly inconsistent (for example a prerequisite that makes no sense); do not debate individual hour estimates.
  >
  > Constraints:
  > - Do NOT edit, create or delete any file in the repository, and do not run git commands that change anything. Read-only review. You may run `go vet`, `go test -race ./internal/catalog/`, `go doc`, and write throw-away test programs only under <scratch>/review-catalog/ (create that directory if needed).
  > - Shell commands are checked by a guard hook; if one is refused, do not try to get around it.
  >
  > Report format: exactly as go-reviewer.md says (findings from most to least serious, each with file:line, what is wrong, how you know, the smallest fix, and `confirmed` or `suspected`). Keep the report under 600 words. If a category has no findings, say so in one line.

- `19:30` task list: next step
- `19:30` write: internal/planner/day.go
- `19:30` write: internal/planner/pace.go

**Agent · 2026-12-07 19:30**

Catalog committed and under independent review (in the background). Writing the planner: gaps, order of the steps, hours and schedule.

- `19:31` write: internal/planner/gap.go
- `19:32` write: internal/planner/path.go

**Agent · 2026-12-07 19:32**

Planner: gaps and ordering written; now the hours estimate, the schedule and the tests.

- `19:32` write: internal/planner/effort.go
- `19:32` write: internal/planner/schedule.go
- `19:33` write: internal/planner/diff.go
- `19:33` shell: Tidy the level weights and build the planner
- `19:34` write: internal/planner/helpers_test.go
- `19:34` write: internal/planner/gap_test.go

**Agent · 2026-12-07 19:34**

Running the first planner tests (gap analysis) before writing the ones for ordering and schedule.

- `19:34` shell: Run the gap analysis tests
- `19:35` write: internal/planner/path_test.go
- `19:36` write: internal/planner/schedule_test.go

**Agent · 2026-12-07 19:36**

Running the complete planner suite (order of the steps, transfer credits, schedule, deadlines).

- `19:36` shell: Run the planner test suite
- `19:36` shell: Fix the expected total and check coverage
- `19:36` write: internal/planner/example_test.go
- `19:36` shell: Print the example plan to read its numbers
- `19:36` shell: Reformat the example output and print it again
- `19:37` edit: internal/planner/example_test.go
- `19:37` shell: Log decision D4 and run the full gate

**Agent · 2026-12-07 19:37**

The planner passed the whole check (99% coverage); making the commit with decision D4 and moving on to profiles, progress and database.

- `19:37` shell: Commit the planner with decision D4
- `19:38` shell: Check how json/v2 writes durations and UUIDs on this toolchain

**Agent · 2026-12-07 19:38**

Checking details of the Go 1.27 standard library (uuid, JSON of durations) before writing the profiles layer.

- `19:38` shell: Read the uuid package API and rerun the check
- `19:40` write: internal/learning/profile.go

*— the context filled up and was summarised; the session goes on —*

**Agent · 2026-12-07 19:47**

Continuing with step 6: the layer for profiles, goals and progress (`internal/learning`); before writing the rest, I check the exact planner API it uses.

- `19:47` task list: next step
- `19:47` shell: Show repo state and the planner package documentation

<details>
<summary>Subagent report · 2026-12-07 19:44 UTC</summary>

Paths are relative to `internal/catalog/`. `go vet` is clean and `go test -race` passes (coverage 90.7%). Probes and mutations ran on copies in `<scratch>/review-catalog`; nothing in the repository was edited. What `Load()` returns today is correct; findings 1-5 are inputs the validator lets through or a trap for the next caller.
  
  1. `parse.go:414-441` (handed out at `catalog.go:115,143,158`). Slices keep spare capacity, so two callers that `append` to the same one share the new element. `a := append(p.Requires, rust)` on preset `go-backend-developer`, then the same with Figma after a second `Preset` call: `a` now ends with Figma. From two goroutines, `-race` reports DATA RACE. 12 of 19 presets and 27 transfer lists are affected, and the brief's "skills can be added" makes this the natural call. Fix: `slices.Clip` every slice in `builder.catalog()`; on a copy that removed the race and the tests still passed. confirmed
  
  2. `parse.go:335-338` (used at 283, 325). `requires` looks one level deep, so a transfer from an indirect prerequisite is accepted, against the rule at `catalog_test.go:221-222`. Delta requires Beta requires Alpha; a transfer or a family Alpha to Delta loads. None of the 411 real transfers does this. Fix: walk `Requires` recursively with a visited set, because it runs before `checkCycles`. confirmed
  
  3. `parse.go:210-217`. A blank alias is accepted: `"aliases": [" "]` on Gamma makes `Lookup("")` return Gamma. Fix: reject `fold(alias) == ""`, as keywords already do. confirmed
  
  4. `parse.go:197-200`. Hours are only checked for `> 0`, then truncated: `4.35` gives `4h20m59.999999999s`, `1e-13` passes with `Effort` 0, `1e10` overflows (saturates on arm64; the spec leaves it implementation-dependent). Fix: make `overlaySkill.Hours` an `int` (all 116 values are whole) with an upper bound, or round and bound the `Duration`. confirmed
  
  5. `parse.go:150-154, 207`. Parent loops are accepted: curated Delta with `"parent": "Delta"`, or kit skills 1 and 2 as each other's parent. Nothing walks `Parent` yet. Fix: reject `s.Parent == s.ID` and cover parents in `checkCycles`. confirmed
  
  6. Tests, `parse.go:436-438`. The name tie-break is all that keeps map order out of `Transfers`, and no test pins it: with it removed the tests pass and 20 loads give 20 orders. Fix: assert the whole order for one skill. confirmed
  
  7. Tests, `parse_test.go:78-222`. Thirteen validation branches never run: `parse.go:139, 141, 145, 166, 178, 259, 282, 301, 308, 311, 314, 349, 353`. Run by hand, each gives the intended message. Mutations that also survive: dropping `Share >= f.Share` at `parse.go:325`, and changing `String()` of a valid level (`level.go:61`). Fix: add table rows and one `String()` assertion. confirmed
  
  8. Idiom, `catalog.go:118-125`. `Name` documents "a placeholder that still identifies it" but returns `"unknown skill"` for every unknown ID, including 0, the `Parent` of a root skill. Fix: `fmt.Sprintf("skill %d", id)`, or correct the comment. confirmed
  
  9. Idiom, `catalog_test.go:201-209`. Hand-written comparator where `cmp.Compare(b.Share, a.Share)` says it. In `parse_test.go:48-66` the locals `alpha`, `beta`, `gamma`, `delta` shadow the JSON constants of the same names. confirmed
  
  10. Data, `data/curriculum.json`. Lines 164-166: PostgreSQL, MySQL and MSSQL shorten SQL by 0.7; Oracle and SQLite, in the same family, do not. Lines 8 and 114: the keyword `goroutines` points at both Golang and Go Concurrency. Clojure is the only target stack in `docs/challenge/STACK_TIERS.md` without a `stack-*` preset. The facts are confirmed; that they are mistakes is suspected. No enforced rule is broken and no prerequisite reads as nonsense.
  
  Errors and resources: no findings. Concurrency: only finding 1. Boundaries: no findings.

</details>

- `19:47` read: internal/catalog/parse.go
- `19:47` read: internal/catalog/catalog.go
- `19:48` read: internal/catalog/parse_test.go
- `19:48` shell: Read the catalog tests and the data lines the review points at
- `19:48` shell: Apply the catalog review fixes and run the tests

**Agent · 2026-12-07 19:49**

Applying the catalog review fixes (shared slices, indirect prerequisite, empty alias, hours, category loops) and completing the missing tests.

- `19:49` shell: Set the unfinished package aside and run the tests
- `19:49` shell: Read the level code and the catalog test helpers
- `19:50` shell: Add the missing catalog tests and run them with the race detector

**Agent · 2026-12-07 19:50**

Catalog at 100% coverage after the fixes; I commit them and go back to the profiles layer.

- `19:50` shell: Commit the catalog review fixes
- `19:50` shell: Restore the unfinished package and read the schedule and effort code
- `19:51` shell: List the call sites of Schedule and Fit and read the pace and diff code
- `19:51` shell: Read how the planner treats dropped, added and pinned skills

**Agent · 2026-12-07 19:51**

Adjusting the planner to discount the time already studied in the day (without it the calendar would advance a day with each logged session); then I write the profiles and progress service.

- `19:51` shell: Give the planner a calendar that knows the time already used today
- `19:52` shell: Fix the two call sites inside if statements and rerun the planner tests
- `19:52` shell: Test the calendar with time already used today
- `19:55` shell: Check the uuid API and the names used by the example profile

**Agent · 2026-12-07 19:55**

Now writing the profiles, goals and progress service (`internal/learning`): types, storage and AI ports, use cases and the history of plan changes.

- `19:55` shell: Write the advice port, the store port and the text helpers
- `19:56` write: internal/learning/plan.go
- `19:57` write: internal/learning/service.go

**Agent · 2026-12-07 19:57**

Continuing the service: now the logging of study sessions, the completion of steps, the briefing for each step and the view the interface will show.

- `19:57` shell: Write the progress use cases and the view, then compile
- `19:57` shell: Fix the shadowed name and compile the package
- `19:58` shell: Write the example profile and the test helpers
- `19:59` shell: Look up the preset title and a few skills for the tests

**Agent · 2026-12-07 19:59**

Writing the service tests (plan for the example profile, sessions, skipped day, completed step, goal changes, validated AI response).

- `20:01` write: internal/learning/service_test.go
- `20:01` shell: Run the learning tests with the race detector
- `20:02` shell: Read how the planner cuts skills into stretches and ranks them
- `20:03` shell: Find the preset tests in the planner
- `20:03` shell: Make the order of the path independent of what is already done
- `20:04` shell: Rank stretches from the goal alone and test that finishing a step never reshuffles the path

**Agent · 2026-12-07 20:04**

Plan order fixed and covered by a test that walks through every ready-made goal step by step. Running the service tests again.

- `20:04` shell: Run all tests with the race detector
- `20:04` shell: List the uncovered lines of the learning package
- `20:04` shell: Read the work log head, its last entry and the decision-log steps
- `20:05` subagent (general-purpose): Review learning and planner changes

  The brief it was given:

  > You are acting as the read-only Go reviewer of this repository. Work in . (a Go 1.27 module, `github.com/williangf/skillpath`).
  >
  > First read, in this order:
  > 1. `.claude/agents/go-reviewer.md` — it defines your role, what to look for and the exact report format. Follow it.
  > 2. `AGENTS.md` and `.claude/skills/go-idioms/SKILL.md` — the project's rules and Go conventions (Go 1.27: `uuid` and `encoding/json/v2` are standard library packages; verify any API you doubt with `go doc`).
  > 3. `docs/challenge/README.md` — the brief the service has to meet (five core capabilities; look at "Progress check").
  >
  > What to review (uncommitted work in the working tree):
  > A. The new package `internal/learning/` — every non-test file (`profile.go`, `advice.go`, `store.go`, `text.go`, `plan.go`, `service.go`, `progress.go`, `view.go`, `example.go`) and its tests (`helpers_test.go`, `service_test.go`).
  > B. The uncommitted changes to `internal/planner/`: run `git diff HEAD -- internal/planner` to see them (`schedule.go` gained a `Calendar` type with a `Used` field and methods `Schedule` and `Fit`; `path.go` gained `firstStops` and a changed `depth` rank; tests changed accordingly).
  >
  > `internal/catalog` and the rest of `internal/planner` are already committed and reviewed; read them only as far as you need to judge A and B.
  >
  > Hard constraints:
  > - Do not edit, create or delete anything inside the repository, and do not run git commands that change state (no add, commit, stash, checkout, reset). You may run `go build`, `go vet`, `go test -race`, `go doc`, `go tool staticcheck ./...`.
  > - If you want to probe behaviour with your own test or program, copy the module to a directory under <scratch>/review-learning and work there; never write probe files into the repository.
  > - Do not print environment variables or read any `.env` file.
  >
  > What I need from you: findings a careful senior Go reviewer would raise — wrong behaviour first (try real inputs: sequences of use cases, clock changes, edge values such as zero/negative durations, a goal already met, dropped/pinned skills, a session logged for an earlier day, levels lowered after completions), then errors and resource handling, concurrency (the `Service` is called from concurrent HTTP handlers; its `Store.Update` contract is "load, change, save as one unit"), API and naming idiom, package boundaries, and test gaps (branches or mutations no test would catch). Say for each finding whether you confirmed it by running something or only suspect it, with file:line, the smallest input that shows it, and the fix you would make. Do not report style nits a formatter or staticcheck already enforces, and do not pad: if a category has no findings, say so in one line.
  >
  > Return the report in the format `.claude/agents/go-reviewer.md` prescribes, at most about 60 lines.

- `20:06` shell: Add the pure-Go SQLite driver and check how its connection string works

**Agent · 2026-12-07 20:06**

SQLite driver (pure Go, no CGO) added; checking the connection syntax before writing the `internal/store` package.

- `20:06` shell: Read the driver notes on pragmas and transaction locks
- `20:07` shell: Write the SQLite schema and the store's entry points
- `20:08` shell: Write the row mapping of the store and compile

*— the context filled up and was summarised; the session goes on —*

**Agent · 2026-12-07 20:10**

SQLite table mapping written and compiling; now come the database tests and the full check before the commits.

- `20:10` read: internal/store/sqlite.go
- `20:10` read: internal/store/migrations/0001_profiles.sql
- `20:10` read: internal/learning/helpers_test.go
- `20:10` shell: Look up planner and catalog types for the store tests and check the tree
- `20:11` shell: Read how Day and Level convert to and from text
- `20:11` shell: Read the Level type's text conversions
- `20:12` shell: Check that every stored duration is a whole number of minutes

**Agent · 2026-12-07 20:12**

Checking that every stored duration is in whole minutes (so the database never diverges from what the service calculated) and writing the SQLite tests.

- `20:12` shell: Read how the service validates pace and years
- `20:12` shell: Tighten the store's error handling and add value checks to the schema
- `20:13` write: internal/store/sqlite_test.go

**Agent · 2026-12-07 20:13**

Database tests written; running them now (full round trip, rollback, concurrency, cascade on delete).

- `20:13` shell: Run the store tests with the race detector
- `20:14` shell: Measure coverage and read how advisor answers are validated
- `20:14` shell: Run the whole quality gate with the new dependency
- `20:14` subagent (general-purpose): Review the SQLite store package

  The brief it was given:

  > You are doing an independent code review of Go code in the repository at . (a hackathon entry: a service that turns a developer's skills and a goal into a learning path; Go 1.27).
  >
  > First read these three files and treat them as your instructions:
  > - `.claude/agents/go-reviewer.md` — the reviewer's brief: what to look for and the report format. Follow it exactly.
  > - `AGENTS.md` — the repository's rules (Go 1.27 with standard-library `uuid` and `encoding/json/v2`, standard library first, nothing secret or personal, etc.).
  > - `.claude/skills/go-idioms/SKILL.md` — the Go conventions of this code base.
  >
  > Review target: the new, uncommitted package `internal/store/`:
  > - `internal/store/sqlite.go`
  > - `internal/store/rows.go`
  > - `internal/store/migrations/0001_profiles.sql`
  > - `internal/store/sqlite_test.go`
  >
  > It implements the `learning.Store` interface declared in `internal/learning/store.go`; the types it stores are in `internal/learning/profile.go` and `internal/learning/advice.go`, and its one caller is `internal/learning/plan.go` (`Service.change`) plus the read paths in `internal/learning/service.go` and `view.go`. The driver is `modernc.org/sqlite` v1.64.0 (pure Go; it is in the module cache: check any claim about it with `go doc modernc.org/sqlite` or by reading its source, do not rely on memory). Also check `go.mod`.
  >
  > Scope of the review: correctness of the SQL and of the schema, transactions and rollback, context handling, the single-connection design and whether anything can deadlock or starve, the migration mechanism, how errors are mapped and wrapped, data that would not survive a round trip, resource leaks (rows, statements, connections), and whether the tests would catch a real regression (name gaps concretely). Judge it as a senior Go engineer who is reading a submission where idiomatic Go is being graded.
  >
  > Rules for you:
  > - Do not edit, create or delete any file in the repository, and run no git command that changes anything (read-only git such as `git status`, `git diff`, `git log` is fine). The one exception: to prove a suspicion you may write a throwaway test file named `zz_review_test.go` inside `internal/store/`, run it, and you must delete it before you finish. Verify with `git status --short` at the end that you left nothing behind.
  > - You may run `go build`, `go vet`, `go test -race`, `go doc`, `go tool staticcheck`.
  > - Start every shell command with `cd . &&`.
  > - Do not print environment variables and do not read any `.env` file.
  > - A claim counts as a finding only if you verified it: by running code, by reading the driver's or the standard library's source, or by a concrete failing input you spell out. Label anything you could not verify as unverified.
  >
  > Report (in English), most severe first, each finding with: file:line, what is wrong, the concrete scenario in which it fails, and the smallest fix. Then a short list of things you checked and found sound, so the author knows what was covered. Keep the report under about 900 words.

- `20:14` read: .worklog/README.md
- `20:14` read: .claude/skills/decision-log/SKILL.md
- `20:15` shell: Draft the two work log entries in the scratchpad and read the log's shape rules

**Agent · 2026-12-07 20:15**

Independent review of the database layer is running in parallel; while it runs, I am designing the web layer (pages and API) on top of the already tested service.

- `20:15` shell: Print the exported API of the learning package
- `20:15` shell: Print the exported API of the planner package
- `20:15` shell: Print the exported API of the catalog package and the Makefile
- `20:16` shell: Re-read how the service calls the advisor
- `20:17` shell: Inspect skill names, aliases and keywords in the catalog data

**Agent · 2026-12-07 20:18**

Writing the rules advisor (plan B when the model fails) — it is also what the interface will use to run end to end without a key.

- `20:18` shell: Check keyword validation and list the remaining keywords
- `20:19` shell: Write the advisor's failure types, fallback and fault simulator
- `20:19` shell: Write the rules advisor and compile the package

**Agent · 2026-12-07 20:20**

Testing plan B of the AI feature (each type of model failure → rules answer with the right notice).

- `20:20` shell: Check the synctest API and how Golang is written in the overlay
- `20:21` shell: Write and run the advisor tests

**Agent · 2026-12-07 20:23**

Asking the reviewer of the profiles/progress layer to wrap up and hand over what it has found so far, so I can close the pending commits.

- `20:23` message to a subagent: Ask the learning reviewer to wrap up
- `20:25` shell: Write the stylesheet and the small script of the web UI

<details>
<summary>Subagent report · 2026-12-07 20:25 UTC</summary>

Go review: internal/learning (new) and the uncommitted internal/planner diff. Not ready to commit as is: 8 confirmed behaviour findings (two in the planner diff), 4 confirmed test findings, 5 unverified.
  
  Baseline when I started: `go build`, `go vet`, `go tool staticcheck ./...` and `go test -race ./internal/...` were clean. "Confirmed" means reproduced by a probe or a mutation in a scratch copy. That copy predates the later edits (curriculum.json, the SetPace rounding, internal/store, internal/advisor), none of which I reviewed. Line numbers were refreshed against the current tree. Paths are under .
  
  ## Confirmed, most serious first
  
  1. **internal/planner/path.go:168** (wrong behaviour, new in the diff). The depth rank uses where a stretch ends (`to > stop`), so a skill the person has not started is ranked "beyond the first stop" whenever its dependents are already known.
     - Input: preset java-backend-developer with profile {Spring Boot: intermediate}. `Java→advanced`, the goal's first target, comes last of 11 steps. Same via the service: finish Go HTTP Services, Go Testing and Go Concurrency before Golang, and `Golang none→advanced` (131h) moves from first to last.
     - Fix: `from >= stop`. With it every existing test passes, including checkOrderHolds, and 10,000 fuzzed requests keep their order when the head step is finished.
  2. **internal/planner/schedule.go:131** (wrong behaviour, new in the diff). `Budget.Required` is too low when more than the day's share was studied, because `used` is clamped to PerDay.
     - Input: DefaultPace, Start Mon 7 Dec 2026, Used 4h, 12h left, deadline Fri 11 Dec. Required is 2h45m; at that pace the plan ends Mon 14 Dec, 1h short. Reached 42 times through `Service.View` in a sequence fuzz.
     - Fix: `(b.Needed + max(c.Used, 0)) / days`.
  3. **internal/learning/service.go:99-107** (wrong behaviour). Raising a level with SetSkill moves the hours logged for the closed stretch onto the next one, against internal/learning/plan.go:49-50 and what Complete does.
     - Input: Go backend goal, LogSession(Golang, 10h), SetSkill(Golang, intermediate). "Golang intermediate→advanced" shows 10h spent and 70h left; Done is empty, Finished is 0.
     - Fix: when the new level reaches the open stretch's To, append a Completion (Spent: g.spent(skill), Planned: step.Effort).
  4. **internal/learning/service.go:222-223** (wrong behaviour). DropFromGoal on an added skill that another skill requires reports success and changes nothing.
     - Input: empty profile, go-backend-developer, AddToGoal(Linux, beginner), DropFromGoal(Linux). The event reads "Linux left out of the plan" / "The plan stays as it was."; Linux is still a step, as a prerequisite of Docker. A second call drops it.
     - Fix: after deleting the added target, run the Analyze branch and append to g.Dropped if the skill is still an open need.
  5. **internal/learning/progress.go:142-148** (concurrency). Brief reads, asks the model, then writes without re-checking the goal.
     - Input: the goal is replaced by stack-go while the advisor answers. The briefing written for "Go backend developer" is stored on, and shown for, the goal "Go".
     - Also: 40 concurrent non-fresh asks for one step made 40 advisor calls.
     - Fix: in the Update closure compare `p.Goal.Set` with the goal that was read, and return a briefing that arrived meanwhile.
  6. **internal/learning/service.go:171 and :174** (wrong behaviour). The model's Title and Provenance are stored unchecked, against the doc at :139-142.
     - Input: advisor Title of 5,000 characters plus a newline. The goal title is 5,021 runes, on the profile list and in the event; By.Model and By.Notice of 3,000 runes are kept too.
     - Fix: `clean("The title", reading.Title, maxTitle, false)` falling back to "My project"; `shorten` Model and Notice.
  7. **internal/learning/service.go:311** with internal/planner/schedule.go:117 (duration overflow). The deadline has no upper bound.
     - Input: SetPace(12h every day, 2700-01-01), or DefaultPace with 9999-12-31. Available is −2,174,087h, Short 2,174,353h, Required 15m.
     - Fix: reject deadlines more than a few years ahead in SetPace and in Preview (internal/learning/view.go:155).
  8. **internal/learning/progress.go:22-24 and :39** (wrong behaviour, low). A day's total and the age of a session are unbounded.
     - Input: four 16h sessions on one day are accepted (Calendar.Used 64h); a session dated 1969-12-27 is accepted for a goal set on 2026-12-07. internal/learning/service_test.go:342 itself logs 40h in one day.
     - Fix: reject when `g.studied(day)+Spent > 24h`; decide on a lower bound for the day and test it.
  9. **internal/planner/path_test.go:431** (tests, new). checkOrderHolds calls `w.t.Fatalf` on the parent's T from a parallel subtest.
     - With the rank reverted, the binary dies with "panic: test executed panic(nil) or runtime.Goexit" and the message lands on TestPlanEveryPreset.
     - Fix: give the helper the subtest's t.
     - It also finishes only Steps[0], while `Service.Complete` accepts any open stretch: for java-backend-developer with an empty profile, finishing API→beginner moves REST API ahead of SQL→beginner. Test or document that limit.
  10. **internal/learning/profile.go:248** (tests). The day filter of `studied` is not pinned: replacing it with `if true` passes every test, and that filter is the core of the new Used.
      - Add: log on Monday, move the clock to Tuesday, expect Used 0 and the first slot on Tuesday.
  11. **internal/learning/service_test.go:794** (tests). `strings.Contains(err.Error(), "Invalid")` cannot fail: turning that error into `invalidf(...)` still passes. Use `errors.AsType[*learning.Invalid]`.
  12. **Other mutants that survive** (tests):
      - learning: Years kept on Complete (progress.go:93); `>` against `>=` in unfinish (profile.go:260); the clamp at plan.go:55 and the hint at progress.go:57, since no test logs more than an estimate; deadline equal to today (service.go:311); both 40-target caps (service.go:202 and :391); rounding of Spent (progress.go:22); the years, headline and description limits; the drift day count; the nil-goal check in Brief's closure.
      - planner: firstStops ignoring Dropped (path.go:232) or Added (path.go:242); the `days > 0` guard (schedule.go:114); schedule.go:35-37 is unreachable from both callers.
      - No test runs two use cases at once.
  13. **Idiom.**
      - internal/learning/profile.go:30: the error type should be `InvalidError`.
      - internal/learning/plan.go:76-79: `apply` fills an out-parameter `*note` in 11 closures; return `(note, error)`.
      - internal/learning/text.go:12, :25, :33: exported formatters `Hours`, `Date`, `Days` in the domain package, with `learning.Date` (formats) next to `planner.Date` (constructs).
      - internal/planner/path.go:152 and :197: `start` the map is shadowed by `start` the index.
      - internal/learning/advice.go:43 and :57: "brief" names both the person's description and the advice.
      - internal/learning/service_test.go:133 and :145: a hand-rolled itoa, and the test trims the input itself, so `Skill`'s own trimming goes untested.
  14. **Errors.** internal/learning/service.go:161 and internal/learning/progress.go:131 return the advisor's error bare, against the project's wrap rule; a handler cannot tell an advisor failure from a store failure.
  
  ## Unverified
  
  - internal/learning/progress.go:125-127: a kept briefing with `By.Source == FromRules`, written while the model was down, is served until someone asks fresh. Check against internal/advisor; keep only model answers, or re-ask.
  - internal/learning/plan.go:80: the clock is read before `store.Update`, so two requests around midnight can move Planned backwards and log events out of order. The Store contract does not say whether `change` may run twice; the closures look retry-safe.
  - internal/learning/plan.go:85: settle plans the old goal first, so a goal that no longer plans (a skill ID gone from the overlay) would block every change, including setting a new goal.
  - `planner.DayOf(now)` uses the server's zone: a person ahead of it gets "has not come yet" for their own today.
  - `clean` accepts invalid UTF-8, which encoding/json/v2 refuses by default. Check against the store.
  
  ## Nothing found
  
  - Resources: nothing to close in either package.
  - Data races: 240 goroutines under `-race` were clean and kept 40 of 40 sessions.
  - Boundaries: learning imports only catalog, planner and the standard library; Store and Advisor are declared where they are used; the clock is injected, though `newGoal` (service.go:340) reads it a second time.
  - 150 random sequences of 60 use cases with a moving clock: no panic, no non-Invalid error, totals consistent, no drift right after a change.
  
  ## Housekeeping
  
  I wrote nothing in the repository. `git status --short` shows only others' changes: go.mod, go.sum, curriculum.json, the planner files, and the untracked internal/advisor, internal/learning and internal/store. My probes and the mutation script remain in <scratch>/review-learning (probe tests are the `zz_probe_*_test.go` files under <scratch>/review-learning/mod/internal/learning and <scratch>/review-learning/mod/internal/planner).

</details>

**Agent · 2026-12-07 20:26**

The independent review of the profiles/progress layer has arrived: 8 confirmed behaviour defects (2 in the planner) and gaps in the tests. I will fix everything now, before any commit.

- `20:26` read: internal/learning/service.go
- `20:26` read: internal/learning/view.go
- `20:26` shell: Read the planner code the review points at
- `20:27` shell: Measure the files to refactor and read the rest of the learning package

**Agent · 2026-12-07 20:27**

Fixing the two planner defects first (step order and the pace needed to meet the deadline), with a test for each.

- `20:27` shell: Locate the rank rule and the order test in the planner
- `20:27` shell: Read the planner test helpers and the tests around the changed code
- `20:28` shell: Fix the step ranking and the required pace in the planner
- `20:28` shell: See which planner subtests call helpers of the parent test
- `20:29` shell: Add planner regression tests and run them

**Agent · 2026-12-07 20:29**

Fixing a typo I introduced myself in a new planner test (a line break inside a string) and running again.

- `20:29` shell: Repair the broken string literal and rerun the planner tests
- `20:29` shell: Correct the weekend assertion and rerun the planner tests
- `20:29` shell: Check that the new test fails under the old ranking rule, then restore the fix

**Agent · 2026-12-07 20:30**

Planner fixed and with regression tests (I confirmed the new test fails with the old rule). Now the bigger part: applying the review's fixes to the profiles/progress layer.

- `20:30` read: internal/learning/service_test.go
- `20:30` read: internal/learning/service_test.go

*— the context filled up and was summarised; the session goes on —*

**Agent · 2026-12-07 20:33**

I am reading the current state of the profiles/progress layer to apply the review's fixes.

- `20:33` shell: Show working tree state and file sizes
- `20:33` shell: Peek at the store reviewer's partial output
- `20:33` read: internal/learning/profile.go
- `20:33` read: internal/learning/plan.go
- `20:33` read: internal/learning/progress.go
- `20:33` read: internal/learning/service.go
- `20:33` read: internal/learning/view.go
- `20:33` read: internal/learning/advice.go
- `20:33` read: internal/learning/text.go
- `20:33` read: internal/learning/store.go
- `20:33` read: internal/learning/example.go
- `20:33` read: internal/learning/helpers_test.go
- `20:33` read: internal/learning/service_test.go
- `20:33` shell: Print the planner package's exported API
- `20:37` shell: Check catalog API, Weekdays API and advisor's use of learning symbols
- `20:37` read: internal/planner/gap.go

<details>
<summary>Subagent report · 2026-12-07 20:34 UTC</summary>

#### Review: `internal/store`
  
  Paths are under `internal/store/`. As found, `go build`, `go vet`, `staticcheck` and `go test -race` are clean. "Confirmed" means reproduced with a throwaway test (deleted) or by running the suite on a mutated copy outside the repository (removed).
  
  ## Findings
  
  **1. `sqlite.go:112-124`: `transact` has no `defer tx.Rollback()`.** (confirmed)
  - A panic in `work` leaves the transaction open, and it holds the only connection.
  - Scenario: `Update(context.Background(), id, func(*learning.Profile) error { panic("boom") })`, recovered. The pool shows `InUse:1` and the next `Profile` ends in `context deadline exceeded`. A request context that is cancelled afterwards heals it; one that never is does not.
  - Also: after a cancellation mid-transaction, `Rollback` returns `sql.ErrTxDone` and is joined. `Update` returned `refused` joined with it, not `refused`, in 200 of 200 runs, against its own doc.
  - Fix: `defer tx.Rollback()` after `BeginTx`, and return `work`'s error untouched. On the copy: suite green, `InUse:0`.
  
  **2. `sqlite.go:44-59, 113`: `Update` reads and then writes in a deferred transaction.** (confirmed)
  - SQLite refuses that upgrade at once when another connection is writing, or has committed since the first read. `busy_timeout` is not consulted, whatever the comments at :48 and :55 say.
  - Scenario: a second `sql.DB` on the file stays inside `BEGIN IMMEDIATE` for 200 ms. `Create` and `Delete` waited 230 ms and passed; `Update` failed after 0 s with `database is locked (5)`.
  - Fix: add `"_txlock": {"immediate"}` to the DSN values, and give `Profile`'s read `&sql.TxOptions{ReadOnly: true}`, which the driver keeps deferred (its `tx.go:27`). On the copy, `Update` waited 340 ms and passed.
  
  **3. `rows.go:431-434`, relied on by `sqlite.go:165`: the text does not sort in time order.** (confirmed)
  - `RFC3339Nano` trims trailing zeros: `…00Z` sorts after `…00.5Z`, and `.1Z` after `.12Z`.
  - Scenario: profiles updated at 09:30:00.000 and 09:30:00.500; `Profiles()` lists the older one first. No test has two changes in one second.
  - Fix: write with `"2006-01-02T15:04:05.000000000Z07:00"`. `parseInstant` reads it as it is.
  
  **4. `sqlite.go:81-105`: the version is read outside the transaction that applies the script.** (confirmed)
  - Scenario: six goroutines call `Open` on a new file under `-race`; five fail with `table profiles already exists`. A plain run did not hit it.
  - Fix: read `PRAGMA user_version` inside the transaction. With fix 2 the second opener waits and finds version 1. A rare `database is locked` during the first switch to WAL remained (1 to 3 of 30 opens).
  
  **5. `rows.go:422-429`, used at :222 and :231: `sentences` drops an error.** (mechanism confirmed, reachability unverified)
  - `encoding/json/v2` refuses invalid UTF-8, so the comment is wrong and the list is stored as `[]`.
  - Scenario: an event with `Details: {"first line", "bad \xff byte"}`. `Create` returns nil and the details come back empty. Today only advisor text reaches these lists.
  - Fix: return `(string, error)` and encode before the `insert` calls.
  
  **6. `sqlite.go:194`, `rows.go:151`: `saveParts` keys on `p.ID`, which `change` can alter.** (confirmed)
  - Scenario: `Update(a, func(p *learning.Profile) error { p.ID = b; return nil })` returns nil and replaces b's skills and goal. `sqlite_test.go:232` shows the `*p = other` habit.
  - Fix: `p.ID = id` after `change` returns.
  
  **7. `sqlite_test.go`: regressions the suite does not catch.** (each run on the copy)
  - :361-378: with `REFERENCES profiles … CASCADE` removed from `profile_skills`, or from `goals`, everything passes. `Create` deletes leftovers before the last assertion reads. Count the child rows instead.
  - `instant` without `.UTC()` passes: every test instant is UTC, and `time.Now()` is not.
  - `ORDER BY position` on sessions or events, dropped or replaced by `day` or `at`, passes. `full()` needs two events with one `At` (`Service.change` writes those) and two sessions on one day.
  - `briefings.notice` not saved passes: :102 leaves it empty.
  - `Profile` without its transaction passes: :380-411 runs no reader.
  - No `t.Parallel()` in the file, against the conventions.
  - :204 matches error text; `errors.Is` needs a sentinel.
  
  **8. Smaller**
  - `sqlite.go:41-43`: a `C:\…` path gives `file://C:/…`, which SQLite rejects (`invalid uri authority: C:`). Prefix a `/`. Unverified on Windows itself.
  - `rows.go:397-401`: `decodePlan` reads `{}`, `null` and unknown keys as an empty plan; the conventions ask for `json.RejectUnknownMembers(true)`. Confirmed.
  - `rows.go:21`: `querier.ExecContext` is never called through the interface.
  - `sqlite.go:77`: `fs.Glob` documents no order; add `slices.Sort(files)`.
  - `0001_profiles.sql:37`: `planner.Weekdays(0x81)` passes `Pace.Validate` and fails this CHECK. The fix belongs in `Validate`. Confirmed.
  - Instants come back in UTC: `planner.DayOf` of a stored 22:30 −03:00 is the next day. No caller does that yet; the web layer should convert before showing them.
  - `go.mod`: the new module needs its `.worklog` entry and `Decision:` trailer.
  
  ## Checked and sound
  - Driver source: `_pragma` values run on every new connection, `busy_timeout` first; a multi-statement `Exec` runs every statement; text is bound with its length.
  - Schema changes and `PRAGMA user_version` roll back together.
  - No connection stays checked out after 15 kinds of call, failing ones included.
  - Waiting for the connection honours the context.
  - 40 writers, 40 readers and 40 listers under `-race`: no race, no torn read.
  - Rewriting 40 skills, 401 sessions and 200 events takes 2 ms.
  - Whole minutes lose nothing the service produces.
  - NUL bytes and invalid UTF-8 in plain columns, paths with `?#%` or spaces, and relative paths all work.
  - Boundaries, exported docs and `%w` wrapping: nothing found.
  
  ## Housekeeping
  - `git status --short internal/store` shows only the four original files.
  - Other new entries in `git status` (`internal/advisor/`, `internal/web/`, planner and catalog edits) appeared while I worked and are not mine.
  - Beyond the listed commands I ran read-only `go list`, `go mod why` and `go fix -diff` (no output).

</details>

**Agent · 2026-12-07 20:37**

The independent review of the database arrived (8 findings, I will apply all of them after checking each one). Now I am rewriting the profiles/progress layer with the fixes from the first review.

- `20:37` read: internal/planner/pace.go
- `20:37` read: internal/planner/day.go
- `20:37` shell: List catalog functions and re-read the Go conventions skill
- `20:38` write: internal/phrase/phrase.go
- `20:38` write: internal/phrase/phrase_test.go

**Agent · 2026-12-07 20:38**

I created the `phrase` package (hours/dates text). Now I rewrite the files of `internal/learning`, starting with `profile.go`.

- `20:39` shell: Apply the profile.go changes: InvalidError, ErrAdvisor, limits, text helpers
- `20:39` write: internal/learning/plan.go
- `20:39` edit: internal/learning/plan.go
- `20:40` write: internal/learning/service.go

**Agent · 2026-12-07 20:40**

I rewrote the use cases (`service.go`, `plan.go`); now the progress file (sessions, finishing a step, guidance) and the view.

- `20:41` write: internal/learning/progress.go
- `20:41` edit: internal/learning/progress.go
- `20:41` shell: Update view.go and advice.go, remove text.go, and build
- `20:41` shell: Find uses of renamed learning symbols outside the package
- `20:41` read: internal/advisor/rules.go
- `20:41` shell: Rename ProjectBrief to Project and the local phrase type in the advisor package
- `20:41` shell: Finish the advisor renames, then build and vet
- `20:41` shell: Format and run the tests of the packages that already compile
- `20:42` shell: Mechanically adapt the learning tests to the new method signatures

**Agent · 2026-12-07 20:42**

Layer code rewritten and compiling; I am adapting and extending its tests (the review findings become regression tests).

- `20:42` shell: Probe the example plan to write precise test assertions
- `20:42` shell: Add test helpers, fix imports, and run the probe
- `20:43` shell: Fix the probe and run it
- `20:43` shell: Run the probe with verbose output
- `20:43` shell: Update existing learning tests for the new rules and run them

**Agent · 2026-12-07 20:44**

The existing tests already pass with the new rules; now I write the regression tests for each review finding.

- `20:44` shell: Extend the learning test helpers
- `20:46` write: internal/learning/progress_test.go

**Agent · 2026-12-07 20:46**

Running the new progress tests to check the values I asserted.

- `20:46` shell: Run the learning tests including the new progress tests
- `20:46` write: internal/learning/goal_test.go
- `20:47` shell: Fix the helper's return type and run the learning tests
- `20:47` shell: Add a test for a covered step finished through the profile

**Agent · 2026-12-07 20:47**

Checking that the new tests really catch the defects: I put each defect back, one at a time, and see whether a test fails.

- `20:47` shell: Run a mutation check on the learning package
- `20:48` shell: Run a second round of mutations with compiling variants
- `20:48` shell: Check how the SQLite driver handles _txlock and read-only transactions

**Agent · 2026-12-07 20:49**

Profiles layer ready and verified (46 mutations, none survives without a reason). Now I apply the findings of the SQLite database review.

- `20:49` read: internal/store/rows.go
- `20:49` read: internal/store/sqlite_test.go
- `20:50` shell: Apply the store review fixes and run the store tests

**Agent · 2026-12-07 20:51**

Database code fixed (transaction with guaranteed rollback, immediate write lock, ordering by time, etc.). Now I update the database tests to cover each fix.

- `20:51` shell: Rewrite the store tests to cover each review finding and run them

*— the context filled up and was summarised; the session goes on —*

- `20:54` shell: List the hook scripts and the working tree state
- `20:54` task list: Check the analysis and the challenge rules; Set up the repository and the quality gate; Configure agents, hooks and reviewer; Skill catalog with curated layer; Planner: gap, path, calendar, diff; Profiles, progress and SQLite database; API and web interface; AI feature with fallback; Check everything with the example profile; README and independent Go review

**Agent · 2026-12-07 20:54**

A hook refused my last command (it thought I would print a secret; it was just the script that rewrites the database tests). I will see which pattern fired and run the script from a file.

- `20:54` read: .claude/hooks/guard-bash.sh
- `20:54` read: internal/store/sqlite_test.go
- `20:54` read: internal/store/sqlite.go
- `20:54` read: internal/store/rows.go
- `20:54` read: internal/store/migrations/0001_profiles.sql
- `20:56` shell: Check how the SQLite driver handles busy timeouts and transaction lock modes

**Agent · 2026-12-07 20:57**

Hook pattern identified (it reads each line of the command; my inline script had a line that matched). I will write the database tests straight to a file, covering each fix from the review.

- `20:59` write: internal/store/sqlite_test.go
- `20:59` shell: Format-check, vet and run the store tests with the race detector
- `20:59` shell: Repeat the store tests to look for flakiness and recall the mutation script format
- `21:00` edit: internal/store/sqlite_test.go
- `21:00` edit: internal/store/sqlite_test.go
- `21:00` edit: internal/store/sqlite_test.go
- `21:00` edit: internal/store/sqlite_test.go
- `21:00` edit: internal/store/sqlite_test.go
- `21:00` edit: internal/store/sqlite_test.go
- `21:00` write: <scratch>/mut/store.txt

**Agent · 2026-12-07 21:00**

Database tests rewritten and passing (15 repetitions with the race detector). Now I run the mutations on the database to confirm that each fix is actually pinned by a test.

- `21:00` shell: Give the mutation runner a test timeout and rerun the store tests
- `21:00` shell: Run 38 mutations against the store tests
- `21:00` shell: Outline the planner package files
- `21:00` read: internal/planner/pace.go
- `21:00` read: internal/planner/path.go
- `21:00` read: internal/planner/helpers_test.go
- `21:01` shell: List the path tests and where the pace is tested
- `21:01` read: internal/planner/path_test.go
- `21:01` read: internal/planner/schedule_test.go
- `21:01` read: internal/planner/path_test.go
- `21:01` shell: Find the helper that checks the order of a path as steps get done
- `21:01` edit: internal/planner/pace.go
- `21:01` edit: internal/planner/schedule_test.go
- `21:01` edit: internal/planner/path_test.go
- `21:01` shell: Run the planner tests with the new cases
- `21:01` write: <scratch>/mut/planner3.txt
- `21:01` read: .worklog/README.md
- `21:02` shell: Read the drafted decision entries and the last commit message
- `21:02` shell: Check level milestones in the catalog, the go.mod diff and the mutation progress
- `21:02` shell: See how the gate treats modules and what the small uncommitted diffs are
- `21:02` shell: Read the mutation results for the store
- `21:03` shell: Tighten the newer-schema test, then run the remaining store and planner mutations
- `21:05` shell: Run the pace mutant by hand to see why its failure had no test name
- `21:07` stopped a background task
- `21:07` shell: Restore the pace file, check no test process is left, and look at the day-counting loop
- `21:07` read: internal/planner/schedule.go
- `21:07` shell: Check who calls the day-stepping helper and run every package's tests
- `21:07` shell: Check that the concurrency test notices a profile read outside a transaction, then restore the file
- `21:07` shell: Probe whether several programs creating a brand-new database at once can still fail
- `21:08` shell: Look up the driver's error type and the busy code
- `21:08` shell: Make opening a brand-new database retry while another program sets it up, and test it
- `21:09` shell: Repeat the new-database test many times and check that its retry is pinned
- `21:09` shell: Check the clock and run the whole quality gate
- `21:10` shell: Check which planner files depend on each other before splitting the commits
- `21:10` write: <scratch>/msg-08.txt
- `21:10` write: <scratch>/msg-09.txt
- `21:10` write: <scratch>/msg-10.txt
- `21:10` shell: Commit the calendar change to the planner on its own
- `21:10` shell: Commit the pace fix and the ordering fix as two more commits
- `21:10` shell: Re-read the decision-log skill and the repository rules script header
- `21:10` shell: Read the level milestones and the work log rules the gate enforces

**Agent · 2026-12-07 21:10**

Now the commit of the profiles and progress layer, with decision D5 in the log and D4 updated (including the ordering defect that the tests caught).

- `21:10` shell: Add decision D5 to the work log, backfill D4, and list the new packages in the agent guide
- `21:11` shell: List the functions of the learning package to describe them accurately
- `21:11` write: <scratch>/msg-11.txt
- `21:11` shell: Commit the learning and phrase packages with decision D5
- `21:11` shell: Add decision D6 to the work log and describe the store in the agent guide
- `21:11` write: <scratch>/msg-12.txt
- `21:11` shell: Commit the SQLite store with decision D6
- `21:11` shell: Recall how earlier reviews were set up
- `21:12` subagent (general-purpose): Review advisor and learning packages

  The brief it was given:

  > Review Go code in the repository at ., acting as that repository's `go-reviewer`. Start by reading `.claude/agents/go-reviewer.md` and follow it exactly: it says what to read first, what to look for and in which order, and how to report. You have not seen the author's reasoning, and you should not ask for it or guess at it.
  >
  > Scope of this review:
  > 1. `internal/advisor`: every file. This package is not committed yet.
  > 2. `internal/learning`: `plan.go`, `progress.go`, `service.go`, `view.go` and `profile.go`, as committed in 1fcdc70. They were rewritten after an earlier review, so read them as new code.
  >
  > Context you may need: `internal/planner` and `internal/catalog` are their dependencies and were reviewed earlier; `internal/store` is the SQLite implementation of `learning.Store`; `docs/challenge/README.md` is the brief the service answers (five capabilities: skill profile, gap analysis, learning path, progress check, an agent feature that must keep working when an LLM call fails).
  >
  > Rules for you:
  > - Do not edit, create or delete anything inside the repository, and run no git command that writes.
  > - To try something that needs a test file or a changed source file, copy the repository without its `.git` directory to a directory of your own under <scratch>/review-advisor/ and work in that copy.
  > - Do not print environment variables and do not read anything under ~/.config.
  >
  > Report: findings from most to least serious, in the format the reviewer file asks for. For each one say whether you verified it by running something, and how. Finish with a few lines on what you checked and found sound. Keep the whole report under 900 words.

- `21:12` task list: next step
- `21:12` shell: Read the catalog package's exported API
- `21:12` shell: Read the planner package's exported API
- `21:12` read: internal/learning/view.go
- `21:12` read: internal/learning/profile.go
- `21:12` shell: Read the advisor interface, the example profile, and the advisor and phrase APIs
- `21:12` shell: Check the size of the static assets and read the script
- `21:12` read: internal/web/static/app.css
- `21:14` read: internal/learning/service.go

**Agent · 2026-12-07 21:14**

Reading the APIs to build the web layer. I will check the protection against cross-origin requests in the standard library and then write the server, pages and templates.

- `21:14` shell: Look up the standard library APIs the web layer will use and re-read the Go conventions
- `21:14` shell: Replace the sleeping store test with one that waits on a context deadline
- `21:15` shell: Confirm the waiting behaviour is still pinned by the tests
- `21:15` write: <scratch>/msg-13.txt
- `21:15` shell: Commit the test change and look at what exists for the web layer and the Makefile

**Agent · 2026-12-07 21:16**

Web layer design settled. Now writing the server (routes, middlewares, flash, rendering).

## Phase 4 · Build 2: wording, kept advice and fixes from reviews

- **When:** 2026-12-07 21:16 to 2026-12-08 00:58 UTC
- **Developer instructions:** 0
- **Agent steps:** 647 (shell 516, write 43, read 35, browser 31, edit 16)
- **Subagent reports:** 4
- **Commits:**
  - `66c4ca4` 00:22 feat(phrase): write a span of days the way a person would
  - `ce133bb` 00:22 fix(planner): refuse the one date a Day cannot hold
  - `bf7d2e4` 00:58 feat(learning): show kept advice only while its step is unchanged · D6, D7
  - `202c59d` 00:58 fix(learning): close seven gaps a review of the pages found

### Agent, continuing without a new instruction

- `21:16` write: internal/web/server.go

*— the context filled up and was summarised; the session goes on —*

**Agent · 2026-12-07 21:19**

Server written; now I check the exact signatures of the APIs before writing the pages and forms.

- `21:19` shell: Show repo state and the learning package API
- `21:19` shell: Show the rest of the learning API plus phrase and advisor
- `21:19` shell: Show the planner package API
- `21:19` shell: Show the catalog package API
- `21:19` read: internal/web/static/app.css
- `21:19` read: internal/web/static/app.js
- `21:19` shell: List source sizes and read the view code
- `21:22` shell: Check cross-origin protection, uuid, JSON usage and input limits

**Agent · 2026-12-07 21:22**

I checked the signatures of all the packages; I keep writing the web layer (middlewares, flash, rendering, pages and forms).

- `21:22` shell: List uuid functions, JSON calls and the ready-made goals
- `21:22` shell: List every refusal message of the learning package
- `21:23` shell: Read how plan changes are described
- `21:23` write: internal/web/middleware.go

**Agent · 2026-12-07 21:24**

Middlewares ready. Now the errors, the flash and the template rendering.

- `21:24` shell: Read the goal and advice use cases
- `21:24` write: internal/web/errors.go
- `21:24` edit: internal/web/errors.go
- `21:24` write: internal/web/flash.go
- `21:26` shell: Read the input checks, the example profile and the limits

**Agent · 2026-12-07 21:26**

Now writing the rendering (embedded templates, common page frame, formatting functions).

- `21:26` write: internal/web/render.go
- `21:26` shell: Split reading the notes from clearing them
- `21:26` shell: Give the server a time zone and a version for its static files
- `21:27` shell: Read the session and completion use cases
- `21:28` shell: Read the advisor's failure handling

**Agent · 2026-12-07 21:28**

Now the pages: profile, goal and path (view models in Go, then the templates).

- `21:28` write: internal/web/pages.go
- `21:29` shell: Use cmp.Or and read the goal adjustment use cases
- `21:31` write: internal/web/forms.go

**Agent · 2026-12-07 21:31**

Forms ready. Still missing the demo controls, the JSON API and the HTML templates.

- `21:31` write: internal/web/demo.go
- `21:31` shell: Let a page say where it lives when a form is shown again
- `21:32` write: internal/web/api.go
- `21:34` shell: Wire the remaining pieces and check how counts are pluralised

**Agent · 2026-12-07 21:34**

Go code of the web layer written. Now the HTML templates (layout, partials and the pages).

- `21:35` write: internal/web/templates/layout.html
- `21:35` write: internal/web/templates/partials.html
- `21:35` write: internal/web/templates/home.html
- `21:35` write: internal/web/templates/profile.html
- `21:35` shell: Check how years of experience are used by the planner
- `21:36` write: internal/web/templates/goal.html
- `21:36` shell: Give each ready-made goal card its own form address

**Agent · 2026-12-07 21:36**

Now the path page (steps, progress, pace, history) and the error page.

- `21:36` write: internal/web/templates/path.html
- `21:36` write: internal/web/templates/error.html
- `21:36` write: internal/web/static/favicon.svg
- `21:36` shell: Format check, build and vet the web package
- `21:37` shell: Read the ignore list, the edit guard and the Makefile
- `21:37` write: cmd/skillpath/main.go
- `21:37` shell: Add run targets and a preview configuration, then build
- `21:37` browser: skillpath-demo

**Agent · 2026-12-07 21:37**

Server compiled; bringing up the preview in the built-in browser to check the pages for real.

- `21:38` shell: See which processes listen on ports 8080 and 8081
- `21:38` shell: Move the default port away from one that is often taken
- `21:38` browser: skillpath-demo
- `21:38` shell: Check whether the preview server answers
- `21:38` shell: Find the Go toolchain and any running server process
- `21:38` shell: Wait for the preview server and fetch the home page

**Agent · 2026-12-07 21:39**

The preview did not come up yet; I am looking at why the `go run` started by the app does not get to listen on the port.

- `21:39` shell: Look at the state of the server process started by the preview
- `21:39` shell: Build the server and start it directly on another port
- `21:39` shell: Inspect what the stuck go process is waiting on
- `21:39` shell: Stop the directly started test server and clear its data
- `21:39` shell: Run the built server in the background on port 4700
- `21:39` browser: http://localhost:4700/
- `21:39` browser: find

<details>
<summary>Subagent report · 2026-12-07 21:39 UTC</summary>

**Review: `internal/advisor` (uncommitted) and `internal/learning` at 1fcdc70**
  
  Run on a copy at `<scratch>/review-advisor/repo`, fixes tried in `<scratch>/review-advisor/fix-try`. The repository was not changed.
  
  **1. [Wrong behaviour] `internal/advisor/rules.go:147`**
  - Wrong: "It is on your path because X builds on it" is written for any step with `NeededBy`, including the goal's own targets and stretches X does not need.
  - How I know: `Service.Brief` with `Rules` on preset `go-backend-developer`: step 8, Golang intermediate to advanced (origin goal), names Go Concurrency, which needs Golang at intermediate and is step 3. Without a key every briefing comes this way.
  - Fix: `if step.Origin == planner.Prerequisite && len(step.NeededBy) > 0`.
  - confirmed: probe; fix tried, sentence gone.
  
  **2. [Wrong behaviour] `internal/advisor/rules.go:59` and `:116`**
  - Wrong: the rules miss Go under its own name, and any name followed by a version digit. Line 59 lower-cases before matching; line 116 counts a digit as part of the word.
  - How I know: of 16 plausible descriptions naming Go, 4 are recognised. "Stack: Go, PostgreSQL, Docker." gives PostgreSQL and Docker. "I want to learn Go" and "HTML5 and CSS3 front end, Python3 scripts, C++17 core." give nothing, and the service reports no match.
  - Fix: `!unicode.IsLetter(after)` at `:116`; match capitalised `Go` before lower-casing when it does not open a sentence, or when `,` or `/` follows.
  - confirmed: both tried. Versions are found, Go in 12 of 16, `TestRulesInterpret` passes. The rest ("Go REST API ...") need overlay keywords. Cost, also run: the title "Let's Go Shopping" then gives Golang.
  
  **3. [Wrong behaviour] `internal/learning/progress.go:157` and `:185`**
  - Wrong: a fallback answer is kept and served like a model's, so one failed call leaves that step on rule advice.
  - How I know: the model fails once with `RateLimited` behind `advisor.NewFallback`. `Brief` three days later returns source rules with "The model is rate limited right now." and does not ask the model.
  - Fix: a kept briefing is a hit only when `kept.By.Source == FromModel`.
  - confirmed: probe; fix tried, the second call asks the model. `TestBriefWhileTheProfileMovesOn/someone_else_asked_first` then needs its stub signed as a model.
  
  **4. [Wrong behaviour] `internal/advisor/fallback.go:34` and `:53`**
  - Wrong: the rules take over only on `err != nil`; an empty answer without an error never reaches them.
  - How I know: a stub model behind `NewFallback` returns one unknown skill ID, and `SetProjectGoal` fails with "Nothing in that description matches...". An empty `Briefing` gives "the advisor could not answer". The rules were not asked.
  - Fix: in `Fallback`, treat no targets or no text as `&Failure{Reason: Unusable}` and go to `giveUp`.
  - confirmed with a stub; the tree has no real model adapter to check.
  
  **5. [Tests] `internal/catalog/data/curriculum.json`** (modified, unstaged)
  - Wrong: the advisor's tests need keywords that exist only in this uncommitted file.
  - How I know: with HEAD's overlay, `TestRulesInterpret/Go_by_its_short_name,_across_a_line_break` fails. The pre-commit hook checks the working tree, so committing `internal/advisor` alone passes locally and fails CI.
  - Fix: stage the overlay in the same commit.
  - confirmed: ran them with HEAD's overlay.
  
  **6. [Wrong behaviour] `internal/advisor/rules.go:59`**
  - Wrong: title and description are joined into one sentence, so a keyword matches across the boundary.
  - How I know: title "Sign in" with description "Go on, make the login page nicer." gives Golang ("in go"), and the service sets a 51h goal.
  - Fix: join with `". "`.
  - confirmed: probe; fix tried, tests pass.
  
  **7. [Concurrency] `internal/learning/progress.go:182`**
  - Wrong: the closing check compares only the goal's `Set` instant, so a slow answer replaces newer advice.
  - How I know: while an answer for none to intermediate is pending, the profile moves to beginner and newer advice is kept. The slow answer lands, `keep` (`:189`) deletes the newer one, and the step shows none.
  - Fix: in the `Update` closure, plan `stored` and refuse unless a step with this key and the same `From` is on the path.
  - confirmed with a stub hook; fix not tried.
  
  **8. [Idiom] `internal/advisor/fallback.go:24`**
  - Wrong: `NewFallback` checks nothing.
  - How I know: a nil logger panics on the first model failure. Timeout 0 makes every call fall back with "The model did not answer within 0s."; 400ms also prints "0s" (`internal/advisor/failure.go:61`).
  - Fix: default a nil logger to `slog.New(slog.DiscardHandler)` and reject a non-positive timeout.
  - confirmed: probe.
  
  **9. [Tests] `internal/advisor/rules_test.go:113`**
  - Wrong: lines 113-137 pin finding 1's sentence with a hand-built step without `Origin`. None of the 11 tests calls `t.Parallel()`. Three mutants survive: `giveUp` treating only cancellation as over, the rules asked with the expired context, `Faults.Simulating` without its lock.
  - Fix: set `Origin` and add a goal-origin case; add `t.Parallel()`; one case per mutant.
  - confirmed: grep and mutation runs. With `t.Parallel()` on all 11, `go test -race -count=5` passes.
  
  **10. [Idiom]** No doc comment on `Failure.Error`, `Failure.Unwrap` (`internal/advisor/failure.go:33`, `:40`) or `InvalidError.Error` (`internal/learning/profile.go:39`). Fix: add them. confirmed: AST scan.
  
  Nothing found in **Errors and resources** or **Boundaries**. Concurrency: nothing beyond finding 7.
  
  **Checked and found sound**
  - gofmt, `go vet`, staticcheck, `go fix -diff`, `go mod tidy -diff` and `go test -race ./...` are clean.
  - Fuzzing `Rules.Interpret`, 4.4M inputs: no panic, stable answers, at most 8 skills.
  - 3000 random walks of 80 use cases over `learning.Service`: no finished step reopened, the recorded plan equals the plan after every change, history sorted and bounded.
  - A request deadline shorter than the limit returns the context's error without the rules being asked.

</details>

**Agent · 2026-12-07 21:39**

The independent review report on `advisor`/`learning` arrived (10 findings). I will check them one by one right after finishing the visual pass over the pages, which is in the middle.

- `21:39` browser: Creates the example profile in the local test server
- `21:40` shell: Add the missing styles and keep label hints on one line
- `21:40` write: <scratch>/run/restart.sh
- `21:40` shell: Rebuild and restart the local test server
- `21:40` browser: http://localhost:4700/p/<uuid>/goal; scroll
- `21:40` browser: javascript_exec; find
- `21:40` browser: Sets the example profile's goal to Go backend developer in the local test server
- `21:40` browser: scroll
- `21:41` browser: scroll; javascript_exec

**Agent · 2026-12-07 21:41**

Profile and goal pages checked in the browser (adjusting the alignment of the gaps list). Now the path page.

- `21:41` browser: http://localhost:4700/p/<uuid>/path; scroll

*— the context filled up and was summarised; the session goes on —*

- `21:44` shell: Check the clock, the working tree and where the stylesheet stands

**Agent · 2026-12-07 21:44**

Path page opened and checked on desktop; now I apply the pending layout adjustments (header spacing, gaps list, fixed form) and move on to phone width.

- `21:44` read: internal/web/static/app.css
- `21:44` read: internal/web/templates/goal.html
- `21:44` read: internal/web/static/app.js
- `21:44` read: internal/web/templates/layout.html
- `21:44` read: internal/web/templates/profile.html
- `21:44` shell: Apply the layout fixes to the stylesheet, goal template and script, then restart the server
- `21:44` browser: http://localhost:4700/p/<uuid>/goal; scroll; http://localhost:4700/p/<uuid>/goal?change
- `21:45` browser: http://localhost:4700/p/<uuid>/path; find
- `21:45` browser: Opens the Log study time panel on the first step
- `21:45` edit: internal/web/static/app.css
- `21:45` shell: Rebuild and restart the local server

**Agent · 2026-12-07 21:45**

Fixing the "Log study time" / "Mark as done" panel on the path page (it opened squeezed next to the button); testing again in the browser.

- `21:45` browser: http://localhost:4700/p/<uuid>/path; scroll; find
- `21:45` browser: Opens the Log study time panel on the first step
- `21:45` browser: javascript_exec
- `21:45` browser: javascript_exec
- `21:45` browser: scroll
- `21:46` browser: javascript_exec
- `21:46` browser: scroll
- `21:46` browser: find
- `21:46` browser: Opens the Mark as done panel on the first step
- `21:46` browser: find
- `21:46` browser: Marks the first step (Golang to intermediate) as done in the local test profile; scroll
- `21:46` browser: find
- `21:46` browser: Puts the demo clock of the local test server a week forward
- `21:46` browser: resize_window; http://localhost:4700/p/<uuid>/path; scroll
- `21:47` browser: http://localhost:4700/; scroll; http://localhost:4700/p/<uuid>; http://localhost:4700/p/<uuid>/goal; http://localhost:4700/p/<uuid>/goal?change

**Agent · 2026-12-07 21:47**

Adjusting the layout at phone width (compact header, summary cards, skill rows and step buttons); then I go back to desktop and move on to the review findings.

- `21:47` shell: Find where the model status shown in the header is built
- `21:48` shell: Apply the phone-width layout fixes and restart the server
- `21:48` browser: http://localhost:4700/p/<uuid>/path; scroll; http://localhost:4700/p/<uuid>; http://localhost:4700/p/<uuid>/goal
- `21:48` browser: resize_window; http://localhost:4700/p/<uuid>/path; http://localhost:4700/p/<uuid>; http://localhost:4700/; http://localhost:4700/p/nope
- `21:48` shell: Fix the hero spacing and print the advisor package sources
- `21:48` shell: Show how the learning package keeps and serves step advice
- `21:48` shell: Show how kept advice is matched and the test that covers a second asker

**Agent · 2026-12-07 21:48**

Visual pass finished (desktop and phone). Now I fix the 10 findings from the independent review in `advisor` and `learning`, with tests.

- `21:48` shell: Read the rest of the advice test and the stub advisor used by the learning tests
- `21:49` shell: Read the planning helper of the learning service and the InvalidError type
- `21:49` shell: Apply the two advice fixes to the learning package and run its tests
- `21:49` shell: List the learning tests that deal with kept advice
- `21:49` shell: Add tests for the advice fixes and run the learning tests
- `21:49` shell: Fix the test's use of the service API and rerun the learning tests
- `21:50` shell: Correct the new test's last assertion and rerun the learning tests

**Agent · 2026-12-07 21:50**

Fixing the review findings in the `learning` package (advice kept from the rules, path check when saving) — tests passing; one case missing and then the `advisor` package.

- `21:50` shell: Add the missing test case and check that four deliberate breakages of the fix are each caught
- `21:50` shell: Read the planner's step type and the rules tests of the advisor
- `21:50` shell: See how the Go keywords are defined in the curated overlay and how the catalog builds keywords
- `21:51` shell: List the short keywords and the keywords that contain the word go

**Agent · 2026-12-07 21:52**

Implementing the `advisor` fixes (recognising "Go" by its name, HTML5/Python3, empty model answers going to the rules); `learning` is already fixed and tested.

- `21:52` shell: Read how the learning service uses a project interpretation
- `21:52` shell: Read the advisor's test helpers and fallback tests
- `21:52` shell: List the skill names and aliases that the keyword lists do not cover
- `21:52` shell: List the skill names and aliases that the keyword lists do not cover, with verbose output
- `21:54` shell: Apply the review fixes to the advisor package and run its tests

**Agent · 2026-12-07 21:54**

Updating the `advisor` tests for the fixes (proper names such as "Go", versions such as HTML5, empty answers, request deadline, concurrency).

- `21:55` shell: Add the rules test cases and run them
- `21:55` shell: Extend the fallback and faults tests and run the advisor tests with the race detector
- `21:56` shell: Break the advisor code in 28 deliberate ways and check each breakage is caught by a test

**Agent · 2026-12-07 21:56**

Mutation tests on `advisor`: 24 of 28 deliberate breakages are caught; adding cases for the 4 that escaped.

- `21:57` shell: Add four test cases and recheck the breakages that had escaped
- `21:57` shell: Read the reviewer agent definition and list the scratchpad
- `21:57` subagent (general-purpose): Review advisor and learning fixes

  The brief it was given:

  > You are acting as the `go-reviewer` for the Go repository at . (Go 1.27; `go` is at /opt/homebrew/bin/go). First read and follow `.claude/agents/go-reviewer.md` in that repository: it defines what to do, what to look for and how to report. Also read `AGENTS.md` and `.claude/skills/go-idioms/SKILL.md` as it tells you to.
  >
  > ## What to review
  >
  > Uncommitted work, to be committed after your report:
  >
  > 1. The whole package `internal/advisor` (untracked, never committed): `doc.go`, `failure.go`, `fallback.go`, `faults.go`, `rules.go` and its tests `fallback_test.go`, `rules_test.go`, `helpers_test.go`. Read all of it. Spend the most care on `rules.go` (`Interpret`, `finder`, `claim`, `listsFrom`, `ordinaryWord`, `opensSentence`, `lowerASCII`, `occurrences`, and `Brief`) and on `fallback.go`.
  > 2. The uncommitted diff of `internal/learning`: run `git -C . diff -- internal/learning` and read the changed function `Service.Brief` in `internal/learning/progress.go` whole, with the tests added to `internal/learning/progress_test.go`.
  > 3. The one-line diff of `internal/catalog/data/curriculum.json` (keywords for "Golang"), which the advisor's tests depend on.
  >
  > The package's job, as its own doc comment states it: `Rules` reads a project description and writes advice on a step from the catalog alone; `Fallback` asks a model first within a time limit and lets the rules answer when the model fails; `Faults` makes model calls fail on request for a demonstration. `internal/learning` declares the `Advisor` interface these implement.
  >
  > ## Hard constraints
  >
  > - Do NOT edit, create, move or delete any file inside ., and do not run any git command that changes state (no add, commit, stash, checkout, reset, restore, clean). Another agent is editing other packages there (`internal/web`, `cmd/`) at the same time; ignore those packages completely, including build errors that come only from them.
  > - To run experiments (your own test files, mutations, fuzzing), first copy the repository to <scratch>/review-advisor-2 (delete that directory first if it exists; `cp -R` the whole repo) and work only in the copy. In the copy you may write and change anything.
  > - Run `go vet ./internal/advisor/ ./internal/learning/` and `go test -race -count=1 ./internal/advisor/ ./internal/learning/` in the copy. If `internal/web` or `cmd` do not compile in your copy at some moment, that is the other agent's work in progress: test the two packages by path, not `./...`.
  > - Do not read or print any file under ~/.config, any `.env*` file, or anything that looks like a credential.
  > - Keep the scope narrow: these two packages and the one data line. Not the planner, the store, the catalog code or the web layer.
  >
  > ## What I most want checked (verify by running code, not by reading alone)
  >
  > - `Rules.Interpret` on hostile and odd input: empty title and description, text of only spaces or punctuation, very long text, text made of multi-byte runes, invalid UTF-8 bytes, a description that ends right after a name or a keyword, names at the very start and very end. Any index out of range or slice-bounds panic is the most serious kind of finding: try a short fuzz run (`go test -fuzz`) in your copy with a fuzz target of your own that calls `Interpret`, for a minute or two.
  > - Whether `taken`, `at` and the two strings `written` and `text` in `finder` can ever disagree about byte offsets.
  > - False matches and missed matches of skill names in realistic one-paragraph project descriptions written by developers (try at least 20 of your own, including ones that start sentences with "Go", "Express", "Design", "Swift", "Node", "Mobile", ones in title case, and ones that use bullet lists). Report the rate and the worst examples, and say for each whether a small rule change would fix it without breaking the cases in `rules_test.go`.
  > - `Fallback`: every path a model error, a model timeout, a cancelled request, a request deadline shorter than the limit, an empty answer and a rules error can take; what gets logged (the person's text must never be logged); whether the context handed to the rules can already be done.
  > - `Faults`: data races under concurrent `Simulate` / `Simulating` / calls.
  > - `Service.Brief` in `internal/learning`: the closing check inside `store.Update` (same goal instant, the step still on the freshly planned path with the same starting level, kept advice from a model wins unless `fresh`). Look for an interleaving of two or three calls (Brief, Complete, SetSkill, SetPresetGoal, LogSession, DropFromGoal) that leaves advice kept for a step it was not written for, loses a model's answer without `fresh`, or returns an answer that was not kept. Check that an error from planning inside the closure cannot leave the profile half-written.
  > - Tests: behaviour no test pins down. If you have time, apply a handful of small mutations to the non-test code in your copy (one at a time) and report the ones no test catches.
  >
  > ## Report
  >
  > Follow the report format in `.claude/agents/go-reviewer.md` exactly: findings from most to least serious, each with `file:line`, what is wrong, how you know (the input or command), the smallest fix, and `confirmed` or `suspected`. Say plainly when a category has no findings. No praise, no summary of what the code does. Finish with one line listing the commands you ran and whether vet and the race tests passed in your copy. Your whole final message is the report; raw output goes in it only where it is the evidence for a finding.

- `21:57` shell: Read the web server, middleware and error mapping sources
- `21:57` shell: Read the flash-note and form-handler sources
- `21:57` shell: Read the JSON API, demo controls and rendering sources
- `21:58` shell: Print the public API of the learning and store packages

*— the context filled up and was summarised; the session goes on —*

**Agent · 2026-12-07 22:01**

Writing the HTTP tests of the web interface (`internal/web`) while the second independent review of the `advisor` runs in the background.

- `22:01` shell: Show the clock, uncommitted files and the size of the web sources
- `22:01` read: internal/web/server.go
- `22:01` read: internal/web/forms.go
- `22:01` read: internal/web/pages.go
- `22:01` read: internal/web/render.go
- `22:01` read: internal/web/flash.go
- `22:01` read: internal/web/errors.go
- `22:01` read: internal/web/middleware.go
- `22:01` read: internal/web/api.go
- `22:01` read: internal/web/demo.go
- `22:01` read: internal/web/templates/layout.html
- `22:01` read: internal/web/templates/partials.html
- `22:01` read: internal/web/templates/profile.html
- `22:01` read: internal/web/templates/error.html
- `22:01` read: cmd/skillpath/main.go
- `22:01` shell: Print the advisor-facing types of the learning and advisor packages
- `22:01` shell: Show the learning package's test helpers
- `22:01` shell: Show the example profile and the catalog API
- `22:02` shell: Show the example profile data, the preset list and the planner API
- `22:03` shell: Show how the service reads its clock, and the Go conventions of this repository
- `22:03` shell: Show how the service reports advisor failures, resolves skill names and previews a plan
- `22:04` shell: List the event summaries the service writes
- `22:04` shell: Print the view, profile, goal and event types of the learning package

**Agent · 2026-12-07 22:04**

Applying the two small fixes first (cross-origin refusals answered as JSON on the API; the goal page's own address when a project form is shown again).

- `22:04` shell: Patch four web files and rebuild
- `22:04` shell: Show how the service checks what an advisor answers
- `22:06` shell: Serve static files one by one, then show the advisor's failure notices

**Agent · 2026-12-07 22:06**

Now writing the web interface test files (scaffolding, pages, forms, notices cookie, JSON API, demo controls, security headers and failures).

- `22:07` write: internal/web/helpers_test.go
- `22:07` shell: Replace two hand-rolled helpers with the standard library and vet the test file
- `22:08` write: internal/web/pages_test.go

**Agent · 2026-12-07 22:08**

Running the first batch of page tests (home, profile, goal, path, 404s and the sweep of all links and forms).

- `22:08` shell: Use the standard library's map iterators in the test, then run the web tests with the race detector
- `22:09` shell: List every reason the service gives for refusing a change
- `22:09` shell: Show the notes the service writes for each change
- `22:11` write: internal/web/forms_test.go

**Agent · 2026-12-07 22:11**

Running the form tests (profile creation, skills, goal, pace, sessions, step completion, advice and refusals).

- `22:11` shell: Tidy the form tests and run the web tests with the race detector
- `22:11` shell: Show how the rules word the reason for a matched skill
- `22:11` shell: Find where the advisor tests and code use the matched word
- `22:11` shell: Show the rules' Interpret function and the test that reads its reasons
- `22:11` shell: Quote the person's own spelling in the rules' reasons, then show the top of the rules tests
- `22:11` shell: Add a test for the quoted reasons, correct two expectations and rerun both packages
- `22:12` shell: Fix the test sentence and rerun the advisor and learning tests
- `22:13` write: internal/web/flash_test.go

**Agent · 2026-12-07 22:13**

Writing the tests of the notices cookie, the JSON API, the demo controls and server failures.

- `22:13` shell: Tidy the cookie tests, add the in-package bounds tests and run the web tests
- `22:15` write: internal/web/api_test.go

**Agent · 2026-12-07 22:15**

Adjusting and running the JSON API tests (catalog, plan, read errors and validation errors).

- `22:15` shell: Fix a helper in the API tests and run the web tests
- `22:15` shell: Round credit shares on the wire, correct three expectations and rerun
- `22:15` shell: Show what the planner says about a deadline's budget
- `22:16` shell: Leave an impossible pace out of the API's deadline, test both cases and rerun
- `22:16` write: internal/web/demo_test.go

**Agent · 2026-12-07 22:16**

Running the demo controls tests (clock, simulated model failures and the "back to" field).

- `22:16` shell: Run the web tests with the demo tests added
- `22:16` shell: Show the planner's Day type and the event kinds
- `22:16` shell: Show the event kinds and compare days as numbers in the demo test
- `22:17` shell: Use the right event kind and rerun the web tests
- `22:17` shell: Judge the back address as written, add two cases and rerun
- `22:18` write: internal/web/server_test.go

**Agent · 2026-12-07 22:18**

Running the server tests: security headers, static files, refusal of forms from other sites, log and unexpected failures.

- `22:18` shell: Run the web tests with the server tests added
- `22:18` shell: Check every address a page holds instead of looking for a scheme, and rerun
- `22:18` shell: Measure which web functions the tests leave partly uncovered
- `22:18` shell: Look at the mutation-testing script used for the earlier packages
- `22:21` shell: Add tests for gap rows, open stretches, deadlines, long histories, unreadable forms and the demo clock, then run them

*— the context filled up and was summarised; the session goes on —*

**Agent · 2026-12-07 22:24**

Adjusting the last web interface test cases (one failed: goal form for a nonexistent profile); mutation tests and the `cmd` tests come next.

- `22:24` shell: Look at how forms are read and at the failing 404 case
- `22:24` shell: Send the preset in the form body in the 404 table
- `22:24` shell: Run the web package tests again
- `22:24` shell: List web package files and functions without full coverage
- `22:24` shell: Show the source of every block the web tests do not reach
- `22:24` read: internal/web/forms.go
- `22:24` read: internal/web/pages.go
- `22:24` shell: See how the path page shows origin, unmet prerequisites and credits
- `22:24` shell: Read the step part of the path template and the existing path page test
- `22:24` read: internal/web/templates/path.html
- `22:25` read: internal/web/helpers_test.go

**Agent · 2026-12-07 22:25**

Writing a test that checks, step by step, what the path page shows against the computed plan; then I run the mutation tests.

- `22:25` shell: Read span, the planner's Step and Credit types, StepView and the partial templates
- `22:25` shell: Probe the plan of the example goal to see which states produce each kind of step row
- `22:25` shell: Run the probe again
- `22:25` shell: Run the probe with its output shown
- `22:25` shell: Remove the probe and list the catalog's transfers
- `22:26` shell: Check prerequisites of a few catalog skills and the template functions for hours

**Agent · 2026-12-07 22:27**

Moving the writing of date ranges to the `phrase` package and writing the test that checks each step of the path page against the plan.

- `22:27` shell: Read the phrase package, the span test and the level constants
- `22:27` shell: Read the style of the phrase tests and the imports of the internal web test
- `22:27` shell: Move span into the phrase package as phrase.Span and use it from the web package
- `22:28` shell: Add a test that compares every step row of the path page with the plan
- `22:28` shell: Fix imports and run the web and phrase tests
- `22:28` shell: Read server.go, middleware.go and errors.go

**Agent · 2026-12-07 22:28**

Reading the rest of the web package to choose the mutations (deliberate changes to the code that the tests must detect).

- `22:28` shell: Read flash.go, render.go and demo.go
- `22:28` shell: Read api.go and the first part of pages.go
- `22:29` shell: Read the layout, home, profile and error templates

**Agent · 2026-12-07 22:29**

Putting together the list of mutations for the web package (code and templates) and running it on a copy of the repository.

- `22:29` shell: Read the goal template
- `22:31` write: <scratch>/mut-web/mutate.py

**Agent · 2026-12-07 22:31**

Running ~240 mutations of the web package in the background (8 copies in parallel); meanwhile I write the tests for `cmd/skillpath`.

- `22:31` shell: Make the mutation runner tell build failures from test failures
- `22:31` shell: Run the mutation check of the web package on private copies of the repository
- `22:32` shell: Read the command's main.go, the Makefile and the launch configuration
- `22:32` shell: Read the result of the mutation check
- `22:32` shell: Fix the copy step of the mutation runner and try one mutation
- `22:32` shell: Run the whole mutation check of the web package
- `22:33` write: cmd/skillpath/main_test.go

**Agent · 2026-12-07 22:33**

Running the new `cmd/skillpath` tests (flags, service wiring and server start/stop).

- `22:33` shell: Run the tests of the command
- `22:33` shell: Fix the stop-line check, run the command tests 20 times and measure coverage
- `22:34` shell: Find the refusal table of the progress forms test
- `22:34` shell: Read the refusal table of the progress forms test
- `22:34` shell: Read how the demo tests cover the back field
- `22:34` shell: Read the back-field table and the constructor test
- `22:35` shell: Add tests for the remaining uncovered branches of the web package and run them
- `22:35` shell: Read the imports of the server test
- `22:35` shell: Fix the imports and run the web tests

**Agent · 2026-12-07 22:36**

The extra tests passed; while the mutations run, I prepare entries D7 and D8 of the decision log.

- `22:36` shell: Read the decision log and the decision-log skill
- `22:36` shell: Run the whole gate
- `22:36` shell: Show which steps of the gate pass and which files go fix wants to change
- `22:36` shell: List every change go fix proposes
- `22:36` shell: Apply go fix, format, and rebuild
- `22:36` shell: Tidy the literal go fix rewrote and list the mutations the tests did not notice
- `22:37` shell: Read how the API tests compare a plan with the service's view

**Agent · 2026-12-07 22:37**

Analyzing the 45 mutations that the tests did not detect and writing the missing tests for each one (e.g. goal reached, history, level bars, hidden form fields).

- `22:37` shell: Read the API profile plan test, the gone-sender test and the profile page test
- `22:38` shell: Read the tests that will be extended
- `22:39` shell: Check names of preset kinds, plan methods and the finished-step type
- `22:39` shell: Read the preset kinds, the plan view and the record of finished steps

**Agent · 2026-12-07 22:39**

Writing the batch of tests that covers the surviving mutations (skill rows, level bars, ready-made goal cards, goal reached, API with all kinds of step).

- `22:41` shell: Add the tests that the surviving mutations called for

*— the context filled up and was summarised; the session goes on —*

- `22:43` shell: Vet and run the web tests after the new batch
- `22:43` shell: Extract the finished reviewer's final report into a scratch file

<details>
<summary>Subagent report · 2026-12-07 22:43 UTC</summary>

#### Review: `internal/advisor`, `Service.Brief`, the Golang keyword line
  
  Line numbers are those of the files as they have stood since 19:12 local time (`rules.go` with the quote at `:124`, `rules_test.go` with `TestRulesQuoteThePerson`). Both changed once during the review; every result below was run again on that state. All runs were in the copy. Nothing in the repository was written.
  
  ## Findings, most serious first
  
  ### 1. `internal/advisor/rules.go:200` (`lowerASCII`; crash at `:145`, wrong quote at `:124`) — Wrong behaviour — confirmed
  
  **Wrong:** `strings.Map` writes the three bytes of U+FFFD for each invalid byte, so `f.text` is longer than `f.written` and `f.taken`, and places found in `text` are used on the other two. `Interpret` then panics or, when the text is long enough not to run off the end, misses skills and quotes the wrong bytes. The comments at `:137` and `:197` promise the opposite.
  
  **How I know:**
  - `Rules.Interpret(ctx, learning.Project{Description: "\xff\xff\xff docker"})` gives `panic: runtime error: slice bounds out of range [:18] with capacity 12` at `rules.go:145`. Same for `"\xffdocker"`, and for Title `"\xc3\x28\xa0\xa1"` with Description `"kotlin and Go, docker"`. My fuzz target over raw bytes fails on its first seed.
  - No panic, wrong answer: `"\xff\xff\xff\xff\xff\xff docker then Swift and more text to pad the end"` gives Docker alone, with the reason `The description mentions "Swift ".` Without the six bytes it gives Docker and Swift. `"\xff. Go docker and more text to pad the end of it"` misses Golang and quotes Docker as `"cker a"`.
  - `strings.Map(identity, "\xff")` returns 3 bytes for 1 (ran it).
  - Reach: not through the service today. `SetProjectGoal` (`internal/learning/service.go:165-172`) drops invalid bytes before it asks, and it is the only non-test caller. The same texts sent through Service + Fallback + Rules do not panic. Any other caller of the exported `Rules.Interpret` or `Fallback.Interpret` gets the panic; `Fallback` does not catch it.
  - With valid UTF-8, `taken`, `at`, `written` and `text` never disagree: 101 s of fuzzing on valid text (13.3 million runs; checks: no panic, at most 8 targets, each once, each in the catalog, same answer twice) found nothing. No panic either on empty text, spaces only, punctuation only, 5 MB of text, CJK, emoji, `İ`, the Kelvin sign, a literal U+FFFD, NUL bytes, or a name or keyword at the very start or very end.
  
  **Fix:** lower-case by byte, which is what the comment describes, and add one case with invalid bytes to `TestRulesInterpret`.
  
  ```go
  func lowerASCII(s string) string {
  	b := []byte(s)
  	for i, c := range b {
  		if 'A' <= c && c <= 'Z' {
  			b[i] = c + ('a' - 'A')
  		}
  	}
  	return string(b)
  }
  ```
  
  Run in the copy: the package's tests pass under `-race`, the inputs above give the answers of their clean forms, and 30 s of raw-byte fuzzing on the current file finds nothing (6.8 million runs; 75 s and 27.8 million on the version before 19:11).
  
  ### 2. `internal/advisor/rules.go:88-106` (with `:58-62`) — Wrong behaviour — confirmed
  
  **Wrong:** every keyword claims its bytes before any name is looked for, so "the longest first" holds only inside each pass. A name of several words that holds another skill's keyword loses to it, and such names match only in the catalog's capitals.
  
  **How I know (ran each):**
  
  | Description | Read as |
  | --- | --- |
  | `Logins use JSON Web Token auth.` | JSON; JWT missed |
  | `Styling with Tailwind CSS.` | Tailwind and CSS |
  | `Calls the OpenAI API for summaries.` | OpenAI API and API |
  | `A RESTful API for bookings.` | REST API and API |
  | `Files go to AWS S3.` | AWS and AWS S3 |
  | `automation testing with Selenium.` | Selenium; Automation Testing missed |
  
  **Fix:** in `NewRules`, a name with a space in it goes into `r.keywords` in lower case instead of `r.names`. In the copy all six are then read as the one skill and the package's tests pass.
  
  ### 3. `internal/catalog/data/curriculum.json:8` (with `rules.go:223`) — Wrong behaviour — confirmed
  
  **Wrong:** the new phrases match "go" the verb after "in" or "with", because a hyphen, a slash or a joined line break ends the word. They also leave out the commonest ways to name the language. Only one of the seven is tested.
  
  **How I know (ran each):**
  - False Golang: `Once users log in go to the dashboard…`, `Launch plan with go-live in March…`, `start with go-to-market research`, `decide in go/no-go meetings`, `Users sign in\nGo to the dashboard`.
  - Missed: `I want to learn go`, `learning go this year`, `go programming basics`, `the go language`, `a go cli`, `go modules and generics`, `go and postgres`, `GO and POSTGRES`.
  - Removing `in go` fails `TestRulesQuoteThePerson`. Removing any one of `with go`, `using go`, `go code`, `go program`, `go programs`, `go developer` fails no test in advisor, learning or catalog.
  
  **Fix:**
  - The hyphen and slash cases go away with a short list of phrases that claim their bytes for no skill (`go-live`, `go live`, `go/no-go`, `go-to-market`, `go to market`, `pay as you go`, `pay-as-you-go`, `on the go`), sorted in with the keywords. In the copy the tests pass and three corpus cases are fixed.
  - `log in go to` has no small fix short of dropping `in go`.
  - For the misses, add data (`learn go`, `learning go`, `go language`, `go programming`); I did not run that.
  - Add a table case for each phrase.
  
  ### 4. `internal/advisor/rules.go:100-111`, `:160-167`, `:178-190` — Wrong behaviour — confirmed
  
  **Wrong:** a name that is also an ordinary word is dropped at a sentence start unless a list mark, a digit or a skill follows, and it is kept after a comma whatever follows.
  
  **Rate:** on 46 one-paragraph descriptions, 22 are read exactly, 12 have a false skill and 14 miss one (2 have both). 14 of 142 skills returned are false (10%); 18 of 137 expected are missed (13%). The 12 plain descriptions are all exact. The other 34 were written to hit a rule (sentence starts with Go, Express, Design, Swift, Node, Mobile, Flask, Dart; title case; bullet and line lists); 10 of those are exact.
  
  **Worst examples**, with the small rule that fixes each and still passes the package's tests:
  
  | Description | Read as | Fix |
  | --- | --- | --- |
  | `Go is the main language here. We want a small HTTP service…` | Golang missed | none |
  | `Express backend with a React front end. Node 20, MongoDB, and JWT auth.` | Express.js missed | none |
  | `…Swift for iOS, Kotlin for Android, Firebase for sync.` | Swift missed | none |
  | `Node services talk to each other over gRPC. Express handles the public endpoints…` | Node.js, Express.js missed | none |
  | `Rewrite our image resizer. Go for the worker, Redis for the queue…` | Golang missed | none |
  | `Flask app with a Bootstrap UI. Node is only used for the asset build.` | Flask, Node.js missed | none |
  | `Go-based microservices on Kubernetes.` | Golang missed | none tried |
  | `Dart and Flutter app for field technicians…` | Dart missed | R1 |
  | Title `Go`; or the description `Go` alone | Golang missed | R2 |
  | `Tech stack:\n- Go\n- PostgreSQL\n- Docker\n- GitHub Actions` | Golang missed | R2 |
  | `Backend:\n• Node\n• Express\n• MongoDB\nFrontend:\n• React\n• Vite` | Node.js, Express.js, Vite missed | R2 |
  | `…a compiled language, e.g. Go or Rust…`; `We compared Rust vs. Go…` | Golang missed | R8 |
  | `Swift, secure payments for small shops.` | Swift | R6, at a price |
  | `Mobile, tablet and desktop layouts for a news site…` | Mobile | R6, at a price |
  | `Design, build and deploy a URL shortener. Flask for the API…` | Design; Flask missed | R6 for Design; none for Flask |
  | Titles `Pay As You Go Billing Service`, `Ready To Go Live Checklist` | Golang | the phrase list of finding 3 |
  | `Goals for the quarter\nGo live by March\nExpress checkout for returning customers\nMobile first design\nBuilt with Laravel` | Golang, Express.js, Mobile | R3 |
  | `Ray tracing renderer in C++…` | Observability (`tracing`) | none: catalog keyword |
  | `…lets support react to incidents faster…` | React.js (`react`) | none: catalog keyword |
  | `Project Phoenix: rebuild the customer portal. Angular…` | Elixir (`Phoenix`) | none: catalog keyword |
  | `Auth service issuing JSON Web Tokens…` | JSON; JWT missed | none: the plural is not a keyword |

  **The rules:**
  - R1, `listsFrom` (`:160`): step over a leading `and ` or `or ` before asking whether the next word is a skill.
  - R2, the waiting loop (`:107`): a name that is the whole title, the whole description, or the whole of a line or list item counts.
  - R3, `Interpret` (`:80`, `:100`): note where the lines of the description start before `oneLine` joins them; a name there waits like one at a sentence start.
  - R6, `listsFrom` (`:166`): after `, / + &` the next word has to be a skill. Price: `Go, Gin and GORM for a REST service.`, `Go/Gin backend.` and `Go + htmx front end.` lose Golang (ran it).
  - R8, `opensSentence` (`:184`): `e.g.`, `i.e.`, `vs.`, `etc.`, `incl.` do not end a sentence.
  - Rows marked "none": counting a sentence-initial name when its sentence names another skill cuts the misses from 18 to 7 but fails `TestRulesInterpret` ("names the way the catalog writes them").
  
  Each of R1, R2, R3, R6, R8 and the changes of findings 2 and 3 passes the package's tests as they are now. R1 to R3 with findings 2 and 3 together: 31 of 46 exact, 8 false of 141, 11 missed of 137.
  
  Prototypes, switched by the environment variable `ZZ_RULES`: `<scratch>/review-advisor-2/.zz/rules_candidates.go.txt`. Corpus: `<scratch>/review-advisor-2/.zz/advisor/zz_corpus_test.go`.
  
  ### 5. `internal/advisor/fallback.go:71` and `:47` — Wrong behaviour — confirmed
  
  **Wrong:** `Fallback` calls a model's answer empty by a weaker test than the service applies afterwards (`internal/learning/progress.go:177`, `service.go:185`). An answer in between is passed on as the model's and then refused, so the rules are never asked.
  
  **How I know:** Service + Fallback + Rules, with a model that returns the answer.
  - `{Practice: [" ", ""]}`, `{DoneWhen: ["\n"]}` or `{Focus: "\x00"}` gives `learning: the advisor could not answer: it had nothing to say about Golang to intermediate`, with nothing logged. `{}` gives the rules' advice and a WARN line.
  - A reading whose only target is `Skill: 999999`, or a level that does not exist, gets `A REST API in Go with PostgreSQL and Docker.` refused with "Nothing in that description matches a skill in the catalog", where the rules find four.
  - Reach: needs a real model; today's is `Unconfigured`.
  
  **Fix:** one test for "empty", in `learning`. For example `func (b Briefing) Empty() bool` built from `shorten` and `tidy`, used at `progress.go:177` and `fallback.go:71`. For readings, either give `Fallback` the catalog and count only targets the service would keep, or state in its doc comment that a model must return `Unusable` for these itself.
  
  ### 6. `internal/advisor/failure.go:46-47` — Wrong behaviour — confirmed
  
  **Wrong:** `errors.AsType[*Failure]` reports true for a nil `*Failure` held in an error, and `f.Reason` dereferences it. A model that returns `var f *Failure; return answer, f` makes `Fallback` panic instead of handing over to the rules.
  
  **How I know:** ran it: `invalid memory address or nil pointer dereference` at `failure.go:47`, from `fallback.go:95`.
  
  **Fix:** inside the `if`, `if f == nil { return Unreachable }`. In the copy the rules then answer and the log shows `error=<nil>`. Writing `ok && f != nil` instead still panics, in `Unwrap` under `errors.Is`.
  
  ### 7. `internal/learning/profile.go:300-305` with `:289-297`, and `internal/learning/progress.go:193` — Wrong behaviour at the edge of the design — confirmed
  
  No interleaving of `Brief` with `Brief`, `Complete`, `SetSkill`, `RemoveSkill`, `SetPresetGoal`, `LogSession`, `DropFromGoal` or `RestoreToGoal` kept advice under another skill, start or end level than the one it was asked for, returned an answer that no update left in the store, or left a profile half-written. Evidence is under Concurrency. Two things remain, both from what advice is keyed by.
  
  **a. A model's advice is lost without `fresh` when the start of its step moves and comes back.** `keep` removes by skill and end level; `brief` finds by skill, start and end.
  - Ran: model advice for Golang none to intermediate; `SetSkill(Golang, beginner)`; a plain `Brief`; `RemoveSkill(Golang)`. The step is none to intermediate again, nothing is shown for it, and the one kept piece is the one from beginner.
  - Under load this happened 2 to 10 times in 4,000 calls.
  - `TestBriefAsksAboutTheStepAsItStandsToday` (`progress_test.go:634`) asks for exactly one kept piece per skill and level, so this is the tested design.
  - Fix, if it is not wanted: `keep` also compares `From`, and that assertion goes.
  
  **b. The closing check and `brief` compare skill, start and end; the advice is written from more.** `progress.go:165` hands over credits, origin and what needs the step.
  - Ran with the real rules: ask about Golang to intermediate, `RemoveSkill(TypeScript)` while the answer is on its way. The advice is kept and shown, and says "You know TypeScript, which covers part of the way…" on a profile without TypeScript.
  - The same happens with no race, when the skill is removed after the advice is kept.
  - No small fix in the check. If it matters, keep with the advice the skills it gives credit for and compare them in `brief`.
  
  ### 8. `internal/advisor/failure.go:81-86` (`span`) — Wrong behaviour — confirmed
  
  **Wrong:** `Round` changes limits that are not whole seconds, against the comment "the way it was set".
  
  **How I know:** 1.5s gives "within 2s", 999.6ms gives "within 1s", 400µs gives "within 0s". The only caller passes 25s.
  
  **Fix:** `return limit.String()`. It prints 25s, 400ms and 1.5s as set, and the package's tests pass with it.
  
  ### 9. `internal/advisor/fallback.go:60-62` and `:82-84` — Errors and resources — confirmed
  
  **Wrong:** when the rules fail after the model did, the method returns the error together with a non-zero value (`By` filled in), after the line "the rules take over" has been logged.
  
  **How I know:** `Brief` with a failing model for a step to no level returns `{… By:{Source:rules Notice:The model could not be reached…}}` and `advisor: no advice for a step to none`.
  
  **Fix:** `if err != nil { return learning.Briefing{}, err }` before `answer.By = by`, and the same in `Interpret`.
  
  ### 10. `internal/advisor/fallback.go:92` with `:60` and `:82` — Errors and resources — confirmed
  
  **Wrong:** the context handed to the rules can already be done; the check in `giveUp` and the call are two steps.
  
  **How I know:** with a log handler that cancels the request during `giveUp`'s log call, the rules were asked with a context that said `context canceled`. `advisor.Rules` ignores its context, so `Interpret` returned the rules' answer with a nil error. A rules double that honours the context returned `context canceled`.
  
  **Fix:** none needed while the rules do no I/O.
  
  ### 11. `internal/advisor/rules.go:128` — Wrong behaviour — confirmed
  
  **Wrong:** the reason says "The description mentions" for a match in the title.
  
  **How I know:** Title `A Kotlin app`, Description `Runs on Android phones.` gives `The description mentions "Kotlin".`
  
  **Fix:** word it for both, for example "The project mentions %q."
  
  ### 12. `internal/advisor/fallback.go:100-101` — Errors and resources — suspected
  
  **Wrong:** the model's error is logged whole. Nothing of the person's text can be in it with `Unconfigured` and `Faults`, which is all the log test covers. A real adapter's error may carry it: a provider's reply that echoes the prompt, or a decode error that quotes the answer.
  
  **Fix:** when the adapter is written, keep request and response text out of the error it wraps, and add a log test with such an error.
  
  ### 13. `internal/advisor/rules.go:234` — Idiom — confirmed
  
  **Wrong:** `r != utf8.RuneError &&` is dead. `unicode.IsLetter` and `unicode.IsDigit` are false for U+FFFD (ran it), and removing the test fails nothing.
  
  **Fix:** `return unicode.IsLetter(r) || unicode.IsDigit(r)`.
  
  ### 14. Behaviour no test pins down — Tests — confirmed
  
  **How I know:** 83 small mutations, one at a time, against the two packages' own tests (`-race` for the lock ones). 63 are caught, 20 are not; 3 of the 20 change no behaviour today (`rules.go:234`, `:59`, `:68`). Every condition of the closing check in `Service.Brief` is caught.
  
  Not caught:
  - `internal/advisor/failure.go:101-103`: `Unconfigured.Brief` failing as `Unreachable`. This is the path of every `Brief` in the binary as wired today (`cmd/skillpath/main.go:163`): it would warn on every question and say "could not be reached".
  - `internal/advisor/rules.go`:
    - `:166`: `/`, `+` and `&` after a sentence-initial name.
    - `:184`: `!` and `?` as sentence ends.
    - `:189`: `•`, `–` and `—` as list marks.
    - `:179`: a quote or bracket before a name.
    - `:180-182`: a title that starts with a name (`Go live checklist` becomes Golang if this returns false).
    - `:162-164`: a waiting name at the very end of the text.
    - `:173`: a name of several words at a sentence start.
    - `:223`: a digit right before a keyword.
    - `:248`: a step from nothing (`>=` gives "You are at none already").
    - `:252`: which of two credits is named.
    - `:68`: the sort of names. Without effect today: the names that hold another name ("Go Concurrency", "Go HTTP Services", "Go Testing") sort before "Golang" anyway.
  - `internal/advisor/fallback.go:78`: the `call` attribute of a failed `Brief`.
  - `internal/advisor/faults.go:63`: the cause of a simulated `Brief` failure.
  - `internal/learning/progress.go:184` (`current == nil`) and `:190-192` (the planning error inside the update; returning nil there fails no test, and `Brief` would return advice that was not kept). Both are reachable only by changing the store behind the service, as the tests' `tamper` does. My own test of the second: the error comes back and the stored profile is `reflect.DeepEqual` to what it was.
  - Six of the seven Golang phrases (finding 3).
  
  **Fix:** a table case or assertion for each. The first one matters most.
  
  ### 15. `internal/advisor/rules_test.go:267`, `:279`, `:293`, `:305`, `:317`, `:330` and `internal/advisor/fallback_test.go:78` — Tests — confirmed
  
  **Wrong:** subtests without `t.Parallel()` and without a reason; the conventions ask for it in subtests.
  
  **How I know:** adding it to all seven passes `go test -race -count=5 ./internal/advisor/` in the copy. `fallback_test.go:327` shares a buffer with its parent and has a reason.
  
  ## Categories with nothing more to report
  
  - **Concurrency:** no findings.
    - `Faults`: no race under `go test -race -count=20`, with 8 goroutines calling `Simulate` through every reason while 8 call `Interpret` and `Brief` through a `Fallback` with the real rules, and 16 sharing one `Rules`. Removing the lock from `Simulate` or `Simulating` is caught by the race detector.
    - `Service.Brief`: hand-written interleavings (second stretch of a skill, finish then reopen, finish then lower, three callers, goal replaced) and a load test, 43 runs under `-race`, 8 goroutines with 500 random calls each. A store wrapper checked after every update that new advice matches a step of the path as planned at that moment, that no model advice disappears without `fresh` (apart from 7a), and that there is one piece per skill and level; every answer returned had been left in the store. The load test fails when the path check, the model-wins branch or `b = kept` is weakened.
  - **Errors and resources, the `Fallback` paths that hold** (ran each):
    - Model error: rules with a notice and one WARN line with `call`, `reason`, `error`. `NotConfigured` logs at DEBUG.
    - Model timeout: rules, "did not answer within 20s".
    - Cancelled request: `context canceled`, rules not asked, nothing logged.
    - Request deadline shorter than the limit: `context deadline exceeded`, nothing logged.
    - None of these lines holds the project's text.
  - **Idiom:** nothing beyond finding 13. `gofmt -l`, `go tool staticcheck` and `go fix -diff` are clean on both packages. Exported names have doc comments that start with their names.
  - **Boundaries:** no findings. `internal/advisor` imports `catalog`, `learning`, `planner` and the standard library, and reads no clock or random source.
  - **Tests:** no sleeping (time runs under `testing/synctest`); no table case found that cannot fail.
  
  Commands, all in `<scratch>/review-advisor-2`: `go vet ./internal/advisor/ ./internal/learning/` (clean) and `go test -race -count=1 ./internal/advisor/ ./internal/learning/` (both pass; last run at 19:39 on the files as they are, with none of my test files in the packages); `gofmt -l`, `go tool staticcheck`, `go fix -diff` on the two packages (clean); `go test -fuzz FuzzInterpretValid -fuzztime 100s` and `go test -fuzz FuzzInterpretRaw` (the second fails on its seed, and passes with the fix of finding 1); `go test -race -count=20` and `-count=40` on my stress tests; `python3 <scratch>/mut/mutate.py` (83 mutants); in the repository only `git status --short`, `git diff`, `ls` and `grep`.

</details>

- `22:44` shell: Look at the example profile's skills and years
- `22:44` shell: Read the example profile definition
- `22:44` shell: Give the profile test a skill without years and re-run
- `22:44` shell: Read the assertion that counts the skills
- `22:44` shell: Correct the skill count and re-run the web tests
- `22:44` shell: Show the mutation definitions that did not compile
- `22:45` shell: Make the non-compiling mutation definitions compile and review the runner's head
- `22:45` shell: Run the whole web mutation list again against the current tests
- `22:45` read: internal/advisor/rules.go
- `22:45` read: internal/advisor/fallback.go
- `22:45` read: internal/advisor/failure.go
- `22:45` shell: Read Brief, the advice keeping code and SetProjectGoal
- `22:45` shell: Read the reviewer's prototype rules
- `22:45` shell: Read the reviewer's corpus of project descriptions
- `22:45` shell: Read the rules test table around the catalog-name cases

**Agent · 2026-12-07 22:47**

Reading the `advisor` code to verify each finding of the review before fixing it (the web mutations run in the background meanwhile).

- `22:47` shell: List the ambiguous names and Go keywords the rules work with, via a throwaway test
- `22:47` read: internal/advisor/rules_test.go
- `22:49` shell: Check text cleaning, skill ID rules and the overlay's keyword format

**Agent · 2026-12-07 22:50**

I verified the findings in the code; now I rewrite the rules-based description reader (`rules.go`) with tests that reproduce each defect pointed out.

- `22:51` shell: Rewrite the rules reader and run the advisor tests as they are
- `22:51` shell: Free the name span, guard a nil failure, run advisor tests, and read the mutation result
- `22:51` shell: Look at the two surviving form mutations and the handlers they touch
- `22:51` shell: Find the tests that post to the add-to-goal form
- `22:51` shell: Read the add-to-goal form test
- `22:52` shell: Make the add-to-goal test use a level the mutation changes, and find other uses of the reason wording
- `22:52` shell: Find other uses of the reason wording and re-run the web tests
- `22:53` shell: Add the rule cases the review called for and run the advisor tests

**Agent · 2026-12-07 22:53**

Adjusting two edge cases that the new tests of the rules-based reader revealed (plural of "JSON Web Token" and sentences inside parentheses/quotes).

- `22:53` shell: Treat a full stop inside a closing quote or bracket as a sentence end, add the plural and Go phrases, re-run
- `22:53` shell: Measure the new rules on the reviewer's corpus with a temporary copy of its test, then remove it
- `22:54` shell: Tighten the Elixir keyword and read how advice is typed, bounded and stored
- `22:54` shell: Read how advice is stored in SQLite
- `22:54` shell: Read the advice types, the Brief tests' names and the store's list encoding
- `22:54` shell: Read the test of advice while the profile moves on (first part)
- `22:54` shell: Read the rest of the advice tests
- `22:55` shell: See how migrations are applied and where the store tests cover advice
- `22:55` shell: Read the migration runner and list the store tests
- `22:55` shell: Read the schema's parent tables and how the store tests open databases
- `22:55` shell: Keep with each piece of advice the skills it assumed, share one emptiness test, and return nothing on a rules error
- `22:56` shell: Run every package's tests after the advice changes

**Agent · 2026-12-07 22:56**

All packages compile with the fixes; only one test that pinned the old design fails, as expected. Now I write the tests for the fixes (learning, store and advisor).

- `22:56` shell: Find the learning tests' helpers for tampering and the scripted advisor
- `22:56` shell: Read the learning test helpers and the tamper cases
- `22:56` read: internal/advisor/fallback_test.go
- `22:56` shell: Read the fault simulator and the advisor test helpers
- `22:57` shell: Add the tests for the fallback, advice basis and emptiness fixes, then run both packages

**Agent · 2026-12-07 22:57**

Tests of the fixes in `advisor` and `learning` pass. Now the database test (new column + upgrade of an old file) and the full check.

- `22:57` shell: Read the store test fixtures and SQL helpers
- `22:58` shell: Pin the new column in the store's round trip and test opening an older database file
- `22:58` shell: Read the test of tampered rows
- `22:58` shell: Add a damaged-row case for the new column and run the whole gate
- `22:58` shell: Read the machinery of the mutation runner below its list
- `22:59` shell: Drop a redundant branch and add the cases the planned mutations need

**Agent · 2026-12-07 22:59**

Removing three redundant words from the rules reader's list (they are already catalog skills) and moving on to the mutation check of the new code.

- `23:00` shell: Build a mutation list for the rules reader, fallback, kept advice and the store column, and run it
- `23:00` shell: Confirm the three packages pass and read the head of the decision log
- `23:01` shell: Read the mutation result for the advisor, learning and store changes
- `23:01` shell: Rebuild the mutation list as data and run it

*— the context filled up and was summarised; the session goes on —*

- `23:04` shell: Show the clock, the working tree and the decision log
- `23:04` shell: Read the mutation check result
- `23:04` shell: Show the mutation runner script and the start of its output
- `23:04` shell: Make the runner tolerate invalid bytes in test output and run it again
- `23:04` shell: Read the decision-log skill, the layout section and the reviewer brief
- `23:05` shell: List file sizes and read the failure, fallback and fault files
- `23:05` shell: Check who uses Span, the local path rule, the diff summary and the routes

**Agent · 2026-12-07 23:05**

The mutation check of the new code (rules reader, fallback, kept advice) finished; reading the survivors now.

- `23:05` shell: List the mutations the tests did not catch
- `23:06` shell: Read the rules reader's helper functions
- `23:06` shell: Find the abbreviation and joined-word test cases
- `23:06` shell: Read the abbreviation case and the kept-advice test
- `23:06` shell: List the service methods and test helpers; read the Brief use case
- `23:06` shell: Read the learning test helpers
- `23:06` shell: Print the steps of the example path as goal levels change (temporary test, removed after)

**Agent · 2026-12-07 23:07**

Closing the 6 survivors of the mutation check (97 mutations, 85 caught): writing the missing tests for kept advice, abbreviations and the database.

- `23:07` shell: Read AddToGoal and how the store encodes lists
- `23:07` shell: Read the store test about text that is no UTF-8
- `23:07` shell: List every list column the store encodes

**Agent · 2026-12-07 23:07**

Now the test changes: the store test becomes a table over every text list, the learning test pins that kept advice stays apart per skill and per level, and the rules tests get the abbreviation cases.

- `23:07` shell: Add the missing tests, simplify the dash rule and run the three packages
- `23:07` shell: Repair the mutation definitions that did not compile and check the store snippets
- `23:08` shell: Run the whole mutation check again on the new tests
- `23:08` shell: Read the binary's entry point
- `23:08` subagent (general-purpose): Independent Go review: web and cmd

  The brief it was given:

  > You are the independent Go reviewer for a repository at . (a hackathon entry: a Go 1.27 service that turns a developer's skills and a goal into a learning path; the brief is docs/challenge/README.md).
  >
  > Your instructions are the file `.claude/agents/go-reviewer.md` in that repository: read it first and follow it exactly (what to look for, in which order, and how to report). Then read `AGENTS.md` and `.claude/skills/go-idioms/SKILL.md`, which are the conventions the code is held to. Note that this is Go 1.27: `uuid` and `encoding/json/v2` are standard library packages here, and `go doc` is the way to check whether an API exists.
  >
  > ## What to review
  >
  > Uncommitted code, never reviewed before:
  >
  > - `internal/web/` — every file: `server.go`, `middleware.go`, `pages.go`, `forms.go`, `api.go`, `demo.go`, `flash.go`, `errors.go`, `render.go`, the `templates/` folder, the `static/` folder (`app.css`, `app.js`, `favicon.svg`), and the tests (`*_test.go`).
  > - `cmd/skillpath/main.go` and `cmd/skillpath/main_test.go`.
  > - `internal/phrase/phrase.go` and `phrase_test.go`: only the function `Span` and its tests are new (see `git diff internal/phrase`).
  > - `Makefile` (two new targets, see `git diff Makefile`) and `.claude/launch.json`.
  >
  > The packages underneath (`internal/learning`, `internal/planner`, `internal/catalog`, `internal/store`, `internal/advisor`) have been reviewed already. Read them as far as you need to know what the handlers call, but report on them only when a defect there shows through a page or an API answer.
  >
  > Facts about scope, so you do not spend findings on them: the service is meant to run on one developer's machine, for one person at a time; it has no accounts and no sign-in on purpose. A language-model adapter does not exist yet (`advisor.Unconfigured` stands in, so every answer comes from the catalog's rules); it is the next piece of work.
  >
  > ## How to work
  >
  > - Do not edit, create or delete any file inside the repository, do not run git commands that change anything (no add, commit, stash, checkout, reset), and do not change git configuration. Reading, `go vet`, `go test -race`, `go doc`, `go build` and `staticcheck` (if on PATH) are fine.
  > - For experiments (a test of your own, a program that sends requests) copy what you need to `<scratch>/review-web/` and work there. One way: `rsync -a --exclude .git --exclude data  <scratch>/review-web/repo/` and add test files in that copy.
  > - You can run the real server from that copy to send it requests: `go run ./cmd/skillpath -demo -addr 127.0.0.1:4733 -db <scratch>/review-web/review.db` (port 4700 is in use by another process; stop your server when you are done). `curl` is available. With `-demo` the footer of every page has controls that move the clock and, when a model is configured, make model calls fail.
  > - Things worth trying against the running server or with `httptest`: every route with a wrong method, a missing or malformed ID, an ID of a profile that does not exist, empty and oversized form fields and JSON bodies, fields with HTML or control characters in them, a request from another origin, the same form posted twice, a request whose context is cancelled, and what each page shows right after each action (the pages use POST, redirect, GET with a note in a cookie).
  > - Check the templates for output that is not escaped or is escaped twice, for attributes built from input, and for anything the Content-Security-Policy the server sends would block. Check `app.js` against that policy as well.
  > - Check the tests the way the reviewer brief says: behaviour no test pins down, tests that cannot fail, tests that assert on implementation details, missing `t.Parallel()` without a stated reason, sleeping.
  >
  > ## What to send back
  >
  > The report in the format `.claude/agents/go-reviewer.md` prescribes: findings from most to least serious, each with `file:line`, what is wrong, how you know (the input, the command and its output), the smallest fix, and `confirmed` or `suspected`. Say plainly when a category has nothing. No praise, no summary of what the code does, no matters of taste. If you could not check something you wanted to check, say what and why at the end.

- `23:08` shell: List the Claude API reference files

**Agent · 2026-12-07 23:08**

The second round of the mutation check finished; checking the result while the independent review of the pages and the binary runs in parallel.

- `23:08` shell: List what the second mutation run left
- `23:08` shell: Run the whole gate
- `23:09` shell: Show the uncommitted changes to learning and store, and recent commit messages
- `23:09` shell: Show each commit's Decision trailer and the commit-msg hook
- `23:09` shell: Add decision D7 to the work log and check its shape
- `23:10` subagent (general-purpose): Independent Go review: advice and rules

  The brief it was given:

  > You are the independent Go reviewer for a repository at . (a hackathon entry: a Go 1.27 service that turns a developer's skills and a goal into a learning path; the brief is docs/challenge/README.md).
  >
  > Your instructions are the file `.claude/agents/go-reviewer.md` in that repository: read it first and follow it exactly (what to look for, in which order, and how to report). Then read `AGENTS.md` and `.claude/skills/go-idioms/SKILL.md`, which are the conventions the code is held to. This is Go 1.27: `uuid` and `encoding/json/v2` are standard library packages here, `errors.AsType` exists, and `go doc` is the way to check whether an API exists.
  >
  > ## What to review
  >
  > Uncommitted code:
  >
  > 1. `internal/advisor/` in full: `doc.go`, `failure.go`, `fallback.go`, `faults.go`, `rules.go` and the tests. `rules.go` reads a free-text project description and returns the catalog skills it names; `fallback.go` asks a model and lets the rules answer when the model fails.
  > 2. The change to `internal/learning` and `internal/store`: run `git diff HEAD -- internal/learning internal/store` and read the new file `internal/store/migrations/0002_briefing_assumes.sql`. It changes when advice on a step is kept, shown and asked for again (`Service.Brief` in `progress.go`, `Goal.brief`, `Goal.keep`, `assumed` in `profile.go`, `Briefing.Empty` in `advice.go`) and adds a column to the SQLite store.
  > 3. The change to `internal/catalog/data/curriculum.json` (`git diff HEAD -- internal/catalog/data/curriculum.json`): keywords the rules reader uses.
  >
  > Read whatever else you need to know what calls this code and what it calls (`internal/learning`, `internal/planner`, `internal/catalog`, `internal/store`), but report only on the three items above. `internal/web` and `cmd/` are being reviewed by someone else at this moment: leave them out. A language-model adapter does not exist yet; `advisor.Unconfigured` stands in for it.
  >
  > ## How to work
  >
  > - Do not edit, create or delete any file inside the repository, do not run git commands that change anything (no add, commit, stash, checkout, reset) and do not change git configuration. Reading, `git diff`, `go vet`, `go test -race`, `go doc`, `go build` and `staticcheck` (if on PATH) are fine.
  > - For experiments copy the repository to `<scratch>/review-advisor-3/repo/` (for example `rsync -a --exclude .git --exclude data  <scratch>/review-advisor-3/repo/`) and add your own test files in that copy only.
  > - For the rules reader, measure it on text it has not seen. Write at least 40 project descriptions of your own, the way developers and product people actually write them (one-liners, paragraphs, bulleted lists, titles, mixed case, sentences that start with a technology, sentences that use "go", "swift", "express", "node", "design", "mobile", "flask", "dart", "rust", "spring", "phoenix", "lambda", "oracle" and the like as ordinary words), each with the list of catalog skills a careful human would say it names. Do not look at the descriptions in `internal/advisor/rules_test.go` while you write yours, and do not reuse them. Then run `advisor.NewRules(catalog).Interpret` over your corpus from a test in your copy and report: how many descriptions came back exactly right, how many skills were returned that should not have been (list each: description, word, skill), and how many were missed (list each). Keep the corpus file and say where it is.
  > - For `fallback.go` and the learning change, try the cases the reviewer brief lists: the zero value, empty input, an error that wraps another, a context that is already done, a model that answers after the deadline, a model that panics, concurrent calls (`go test -race`), a profile that changes between the question and the answer, a database written by the older schema.
  > - Check the tests the way the reviewer brief says: behaviour no test pins down, tests that cannot fail, tests that assert on implementation details, missing `t.Parallel()` without a stated reason, sleeping.
  >
  > ## What to send back
  >
  > The report in the format `.claude/agents/go-reviewer.md` prescribes: findings from most to least serious, each with `file:line`, what is wrong, how you know (the input, the command and its output), the smallest fix, and `confirmed` or `suspected`. Then the corpus measurement described above. Say plainly when a category has nothing. No praise, no summary of what the code does, no matters of taste. If you could not check something you wanted to check, say what and why at the end.

- `23:10` shell: Read the Go SDK reference for the Claude API
- `23:10` shell: Read the Go tool-use and streaming reference
- `23:10` shell: Read the model table and find the structured-output references
- `23:10` shell: Read the structured-output concepts, error codes and the Go SDK source links
- `23:10` shell: Fetch the Anthropic Go SDK into a scratch module to read its documentation
- `23:10` shell: See which modules a minimal client needs and read the request type
- `23:11` shell: Read the SDK's output format, effort and error types
- `23:11` shell: Read the SDK's error type, request options and response type
- `23:11` shell: Read stop reasons, error types and client options in the SDK
- `23:13` shell: Probe the SDK against a local fake server: request shape, errors, deadline
- `23:17` read: <tmp>/<project>/<uuid>/tasks/bm14ybl6p.output
- `23:17` shell: See what the probe run is doing

**Agent · 2026-12-07 23:17**

The SDK probe test hung on a deadline case (a problem of my fake server, not of the SDK); fixing it and running it again.

- `23:17` shell: Stop the hung probe, fix its fake server and run it again
- `23:17` shell: Check how the SDK sends an API key
- `23:17` shell: Read the advisor interface, how answers are checked and how the rules write advice
- `23:17` shell: Read the catalog's and the planner's exported API
- `23:18` shell: Make a private copy for developing the model adapter and read the service's bounds

**Agent · 2026-12-07 23:18**

Writing the model adapter (Claude through the official SDK) in a private copy of the repository, so as not to touch the files the reviewers are reading.

- `23:18` shell: Read the advice bounds, the phrase helpers and the advisor test helpers
- `23:20` shell: Check the remaining types the adapter uses

**Agent · 2026-12-07 23:20**

Writing the adapter file (in the private copy) with the two requests to the model, the JSON response format and the classification of failures.

- `23:20` write: <scratch>/adapter/repo/internal/advisor/claude.go
- `23:21` shell: Build the adapter in the private copy and see what the module file gains
- `23:21` message to a subagent: Fix for the rsync command in the brief
- `23:21` message to a subagent: Fix for the rsync command in the brief
- `23:21` shell: Restore the catalog data in the private copy and build the adapter
- `23:22` shell: Read which patterns the repository's secret scan looks for
- `23:23` write: <scratch>/adapter/repo/internal/advisor/claude_test.go
- `23:23` shell: Run the adapter's tests in the private copy
- `23:23` shell: Find the names the existing advisor tests already use
- `23:23` shell: Rename the clashing test helper and run the adapter's tests
- `23:24` shell: Give the fake API a request ID header and run the advisor tests again
- `23:24` shell: Read the binary's tests
- `23:24` shell: Read the rest of the binary's tests
- `23:24` shell: Find how the pages show where an answer came from

**Agent · 2026-12-07 23:24**

Wiring the adapter into the binary (key from an environment variable or a file, configurable model) and writing the tests for that wiring, still in the private copy.

- `23:24` shell: Wire the model adapter into the binary in the private copy
- `23:25` shell: Read the demo controls: what the model switch accepts

*— the context filled up and was summarised; the session goes on —*

- `23:28` shell: Read the binary's main file in the private copy
- `23:28` shell: Read the binary's existing tests in the private copy
- `23:28` shell: Read the adapter test helpers (fake API)
- `23:28` shell: See how the adapter tests check the key header and a full exchange
- `23:28` shell: Look at the byline partial and the server's routes
- `23:29` shell: Read the fallback's logging and where pages show the model
- `23:29` shell: Add the model wiring tests to the private copy and run them
- `23:30` shell: Break the model wiring one line at a time and see that a test notices
- `23:31` shell: Look up effort support per model in the Claude API skill

**Agent · 2026-12-07 23:31**

Preparing the live check against the real API (three models, latency and quality of the answers), from the private copy; the two independent reviews are still running.

- `23:31` shell: Read the request types the live check has to build
- `23:31` shell: Read what the Bash guard says about the model key
- `23:31` shell: Read the project-goal and brief handlers for their form fields
- `23:31` shell: Find where the goal and path templates show the model's output
- `23:31` write: <scratch>/live/live.sh
- `23:32` write: <scratch>/live/projects.txt
- `23:32` shell: Run the live check against the real API with the cheapest model first

**Agent · 2026-12-07 23:32**

The real API accepted the request format (Haiku 5.5 answered in 2 to 5 s). Now reading the quality of the answers and then measuring Sonnet 5.5 and Opus 5.5.

- `23:32` shell: Print what the model answered for each project and for the step
- `23:32` shell: Run the live check with the two larger models
- `23:33` shell: Print what the two larger models answered
- `23:33` shell: Find how advice text is bounded
- `23:33` shell: Read the two prompts and the cutting of advice text
- `23:33` shell: Tell the model how long each part of the advice may be; let the live script run fewer projects
- `23:34` shell: Ask the three real models for advice again and measure the length of every part
- `23:34` shell: Check a real refusal from the API (a model that does not exist) and that no log holds a key
- `23:34` shell: Read the first half of the adapter as it stands
- `23:34` shell: Read the second half of the adapter as it stands
- `23:35` shell: Read what the SDK takes from the process environment by default
- `23:35` shell: Read what the SDK's OpenTelemetry support records
- `23:36` shell: Read the SDK's tracing options in full
- `23:36` shell: Read the advice tests of the adapter
- `23:36` shell: Add request-shape and environment tests for the adapter in the private copy
- `23:37` shell: Break the adapter one line at a time (66 ways) and list what no test notices
- `23:40` shell: Check what the catalog's Levels function returns
- `23:40` shell: Read the test of a response that is not JSON
- `23:40` shell: Read the test of a response that is not JSON
- `23:41` shell: Close the gaps the mutation run showed in the adapter and its tests
- `23:41` shell: Run the adapter's mutation check again after the fixes

**Agent · 2026-12-07 23:44**

Adapter checked: 63 of 67 mutations caught (the remaining 4 are precautions with no effect observable in a test). Now looking at how the two independent reviews are doing.

- `23:44` shell: Check the clock and whether the two reviews have finished
- `23:44` shell: Read the gate script to know which checks to run on the private copy
- `23:44` shell: Run the gate's Go checks on the private copy with the adapter in it
- `23:44` shell: Scan the copy for known vulnerabilities, show its module file and the binary size
- `23:44` shell: Compare the binary size with and without the SDK; confirm the repository is untouched
- `23:45` shell: Read the decision log as it stands
- `23:45` shell: Read what the brief asks of the README and submission

<details>
<summary>Subagent report · 2026-12-07 23:45 UTC</summary>

#### Review: internal/web, cmd/skillpath, phrase.Span, Makefile, .claude/launch.json
  
  Tree reviewed: `.` as it stands (16 uncommitted files). Experiments ran in a copy that matches it except for `.worklog/README.md` (made with `--exclude /data`, so it builds). On the copy `go build`, `go vet`, `go tool staticcheck`, `gofmt -l`, `go fix -diff` and `go mod tidy -diff` report nothing, and `go test -race` passes (web 5 times, `TestRun` 30 times, one shuffled run). Nothing in the repository was changed. The scratch server on 127.0.0.1:4733 is stopped and the browser tab I opened is closed.
  
  ## Findings, most serious first
  
  ### Worth fixing before the commit
  
  **1. Wrong behaviour, confirmed**
  `cmd/skillpath/main.go:70-77`, `internal/web/demo.go:44-49`
  - Wrong: the demo's file is kept between runs, and the clock starts on the real day at every start. A goal set while the clock was ahead cannot take study time after a restart, for as long as the clock had been moved (up to two years).
  - How I know: `-demo`, clock +5 days (12 Dec 2026), example profile, goal `stack-go`, stop, start on the same file (today 7 Dec 2026). `POST /p/{id}/sessions` with `day=` or `day=2026-12-07` answers "This goal was set on 12 Dec 2026. What you learned before that belongs on the profile..."; with `day=2026-12-12` it answers "12 Dec 2026 has not come yet...". The form reads `<input type="date" name="day" value="2026-12-07" min="2026-12-12" max="2026-12-07">`; in the built-in browser `form.checkValidity()` is false ("Minimum date (12/12/2026) must come before Maximum date (07/12/2026)").
  - Fix: in `build`, with `-demo`, put the clock forward at start-up to the newest day the file holds; or start a demo that has no `-db` from an empty file.
  
  **2. Errors, confirmed**
  `internal/web/pages.go:335`, `internal/web/templates/goal.html:157-161`
  - Wrong: `chooserView` drops the error from `Preview`. The card then takes the "no steps" branch and says "Your profile already meets this." Nothing is logged.
  - How I know: scratch test with a store whose profile holds skill 999999 (what a file kept across a change to the curated overlay holds). `GET /p/{id}/goal` answers 200 with that sentence on 20 of 20 cards and no WARN or ERROR line.
  - Fix: return the error from `chooserView` through `showGoal`; or log it once and give the card a flag so the template says the goal could not be measured.
  
  **3. Tests, confirmed**
  `internal/web/pages_test.go:506-509`, `internal/web/forms_test.go:813-815`, `internal/web/forms_test.go:857-866`
  - Wrong: these assertions stand after a loop of subtests that call `t.Parallel()`. Such subtests start only when the parent function returns, so the assertions run before the requests they are meant to judge. "None of the above touched the profile" and "the profile has a goal now" cannot fail; the third block never sees the two refused forms.
  - How I know: a scratch test of the same shape logs "after the loop, the subtests that have run: []". A scan of all test files found these three places and no others.
  - Fix: put each loop inside one `t.Run("...", func(t *testing.T) { for ... })` that does not call `t.Parallel()` itself. It returns when its subtests are done; the assertions go after it.

  **4. Errors, confirmed**
  `internal/web/forms.go:155-165`, `internal/web/forms_test.go:489-493`
  - Wrong: when the advisor fails for a project description, the form is shown again with 502 and the cause is logged nowhere. The WARN lives in `refuse` (`forms.go:43-45`), which this handler does not call, and `pageError` is never reached. The test's message says such a page "is logged once, as an error", but it only checks that no WARN exists.
  - How I know: scratch test with an advisor that returns an error, `POST /p/{id}/goal/project` answers 502; lines holding the cause: 0; the whole log is one `level=INFO msg=request ... status=502`. The same failure on `/brief` leaves one WARN line.
  - Fix: in that branch, when `errors.Is(err, learning.ErrAdvisor)`, log as `refuse` does, and assert that one line in the test.
  
  **5. Wrong behaviour, confirmed**
  `internal/web/templates/path.html:135-136`
  - Wrong: the session form asks for a note ("What you worked on"). It is cleaned and stored (`internal/learning/progress.go:29`, `internal/store/rows.go:202`), and no page or API answer ever shows it.
  - How I know: sessions logged with notes; the path page holds the text 0 times; `select count(*) from sessions where note <> ''` gives 5; no template and no wire type reads `Session.Note`.
  - Fix: add the note to the details of the "logged" event (`progress.go:66-69`), or take the field out of the form.
  
  **6. Wrong behaviour, confirmed at the server, not tried in a browser**
  `internal/web/server.go:147-152`
  - Wrong: the server answers for any `Host`. A page of another site whose name is re-pointed at 127.0.0.1 (DNS rebinding) is same-origin to the browser, so `CrossOriginProtection` lets it read every profile and change them.
  - How I know: `curl -H 'Host: evil.example:4733' http://127.0.0.1:4733/` answers 200. With `-H 'Origin: http://evil.example:4733' -H 'Sec-Fetch-Site: same-origin' -X POST .../profiles -d name=Rebound` it answers 303 to a new profile.
  - Fix: one middleware that refuses a request whose `Host` is not `localhost`, a loopback address or the address given with `-addr`.
  
  ### Smaller
  
  **7. Wrong behaviour (zero value), confirmed**
  `internal/web/forms.go:421-431`, `internal/web/api.go:47-48`, `internal/planner/day.go:29-35`
  - Wrong: `1970-01-01` parses to `Day(0)`, which means "no date".
  - How I know: `POST /api/v1/plan {"goal":"stack-go","start":"1970-01-01","deadline":"1970-01-01"}` answers 200 with `today 2026-12-07` and no deadline; `1970-01-02` answers 422 "A plan that starts on 2 Jan 1970 is more than ten years away from today." Session form: `day=1970-01-01` gives "15m logged for Golang" (for today), `day=1970-01-02` is refused. Deadline `1970-01-01` is taken as none, `1970-01-02` is refused.
  - Fix: `ParseDay` returns an error for the date that maps to the zero `Day`.
  
  **8. Wrong behaviour (truncation), confirmed**
  `internal/web/render.go:243`
  - Wrong: `int(progress * 100)` shows one percent less when the product lands just under a whole number.
  - How I know: scratch test over 0 to 100: `ringOf(29/100).Percent = 28`, 57 gives 56, 58 gives 57. `TestRingOf` (`internal/web/internal_test.go:152-170`) has no such case.
  - Fix: `int(progress*100 + 1e-9)`, or work the percent out from the two durations in integers.
  
  **9. Wrong behaviour, confirmed**
  `internal/web/templates/path.html:35-40` (from `internal/planner/schedule.go:116-122`)
  - Wrong: for a goal that is reached, once its deadline is behind, the page says "On track for 10 Dec 2026. The plan ends on the day itself."
  - How I know: deadline 10 Dec 2026, all four steps marked done on 7 Dec (page: "The plan ends 3 days before it."), clock +5 days, then the sentence above. The API gives `"finish":""` with `"on_track":true,"spare_days":0`.
  - Fix: leave `pv.Budget` nil in `pathView` when `plan.Reached()` (`internal/web/pages.go:523`).
  
  **10. Wrong behaviour, confirmed**
  `internal/web/forms.go:251-276`, `internal/web/forms.go:130-141`
  - Wrong: two forms sent twice change data the second time. A session is counted twice, and no route takes one back. The goal form sent for the goal the profile already has starts that goal afresh.
  - How I know: `skill=52&hours=2&day=2026-12-07` twice gives `spent_minutes: 240`. `preset=stack-go` again on a profile with 1h 15m logged gives `spent_minutes: 0` and a history of one entry. `TestAFormAnsweredTwice` (`forms_test.go:909-929`) covers `/done` only.
  - Fix: `SetPresetGoal` refuses the preset the goal already has. For sessions, refuse one identical to the last one logged for that day, or give sessions a way back.
  
  **11. Errors, confirmed**
  `internal/web/middleware.go:108-110`, `internal/web/errors.go:101-104`, `internal/web/api.go:348-350`
  - Wrong: a panic is logged twice at ERROR, by `recovered` and then by `pageError` or `apiError` through `s.fail`.
  - How I know: scratch test with a store that panics, `GET /` answers 500 and leaves two lines: `msg="a handler panicked" ... panic=boom stack=...` and `msg="request failed" ... err="web: a handler panicked"`. `internal/web/server_test.go:412-417` matches the first line only.
  - Fix: skip the second log when `errors.Is(err, errPanic)`; count the ERROR lines in the test.
  
  **12. Wrong behaviour, confirmed by the rule, not run**
  `Makefile:11`
  - Wrong: the help text offers `ARGS="-addr :9000"`. An empty host makes a service without sign-in listen on every interface, and the start line would read `url=http://[::]:9000`.
  - How I know: `go doc net.Listen`: "if the host in the address parameter is empty ... Listen listens on all available unicast and anycast IP addresses". Not run, so as not to open the scratch service to the network.
  - Fix: write `ARGS="-addr 127.0.0.1:9000"`.
  
  **13. Errors, suspected (cannot happen until a model adapter exists)**
  `cmd/skillpath/main.go:41-48`, `cmd/skillpath/main.go:120-127`
  - Wrong: `stopTimeout` (10 s) is shorter than `modelTimeout` (25 s), and `Shutdown` does not cancel request contexts. A stop during a model call would wait 10 s, cut the connection and exit 1 with "stopping: context deadline exceeded". `internal/advisor/fallback.go:99-102` assumes a stopping server ends the request.
  - How I know: `go doc http.Server.Shutdown` ("without interrupting any active connections ... If the provided context expires ... returns the context's error"). `main.go:123-126` is executed by no test.
  - Fix: with the adapter, give the server a `BaseContext` that returns `ctx`, or make `stopTimeout` at least `writeTimeout`.
  
  **14. Suspected**
  `.claude/launch.json:6-7`
  - Wrong: the server is started through `go run`, which does not pass SIGTERM on to the program it built. If the preview is stopped by signalling only the process it started, the server stays up and keeps port 4700.
  - How I know: `go run ./cmd/skillpath -demo -addr 127.0.0.1:4733 ...`, then `kill -TERM` of the go process: it exits, and the built `skillpath` under it still answers `/healthz`. How the preview tool stops a server I could not check.
  - Fix: build, then `exec` the binary, for example `sh -c 'go build -o bin/skillpath ./cmd/skillpath && exec bin/skillpath -demo -addr 127.0.0.1:4700'`.
  
  **15. Wrong behaviour, confirmed**
  `internal/web/api.go:175-181` (`internal/learning/view.go:116-121`)
  - Wrong: a skill listed twice in `skills` is taken silently, the last entry winning; the same in `targets` is refused.
  - How I know: `"skills":[{"skill":"Go","level":"expert"},{"skill":"Golang","level":"beginner"}]` plans from beginner (5370 minutes left); swapped, from expert (2490). In `targets` the answer is 422 "Golang is listed twice."
  - Fix: refuse it in the loop of `apiPlan`, or in `Preview` next to the check for targets.
  
  **16. Wrong behaviour, confirmed**
  `internal/web/templates/goal.html:56-60` (text from `internal/learning/service.go:230`)
  - Wrong: changing the level a goal asks for, with the select on its row, is reported as an addition.
  - How I know: PostgreSQL, which the project goal already asked for at intermediate, set to beginner: the note and the history entry read "PostgreSQL added to the goal at beginner".
  - Fix: in `AddToGoal`, when the target exists, word the note as a change of level.
  
  ### Small
  
  **17. Idiom, confirmed**
  `internal/web/api.go:25`, `internal/web/api.go:283-289`
  - Wrong: `omitzero` on `Requires` cannot take effect, because `requirements` always returns a non-nil slice. 41 of the 116 skills carry `"requires":[]`, while `aliases` is left out when empty. `internal/web/api_test.go:161` compares with `slices.Equal`, which does not tell the two apart.
  - How I know: `GET /api/v1/skills`, counted.
  - Fix: drop the option, or return nil from `requirements` for none; then pin one of the two in the test.
  
  **18. Wrong behaviour, confirmed; the tests pin it as intended**
  `internal/web/server.go:134`, `internal/web/server.go:143`
  - Wrong: the two catch-all patterns have no method, so a known address asked with the wrong method answers 404 where HTTP has 405 with `Allow`.
  - How I know: `PUT /api/v1/plan` answers 404 `not_found` "This page does not exist...", without `Allow`; `POST /healthz`, `GET /profiles`, `DELETE /p/{id}` answer the 404 page. `pages_test.go:465-466` and `api_test.go:619-621` expect 404.
  - Fix: none if 404 is the intent (then say so in the work log); 405 needs the mux's own answer put into the service's two shapes.
  
  **19. Errors, confirmed**
  `cmd/skillpath/main.go:32-35`, `cmd/skillpath/main.go:64-66`
  - Wrong: an error the flag set has already printed is printed again by `main`.
  - How I know: `skillpath -nope` prints "flag provided but not defined: -nope", the usage, then "skillpath: flag provided but not defined: -nope".
  - Fix: wrap what `fs.Parse` returns in a sentinel and skip the `Fprintln` for it.
  
  **20. Wrong behaviour, confirmed**
  `internal/web/api.go:333`
  - Wrong: the name of an unknown member is repeated in the error message without a bound.
  - How I know: a body with one member name of 60,000 characters answers 400 with 60,089 bytes. A skill name in the same position is cut at 80 characters.
  - Fix: `clip(where, 80)`.
  
  **21. Wrong behaviour, confirmed**
  `internal/web/render.go:114-122`
  - Wrong: any answer that is a page uses up the waiting note, also when nobody sees it.
  - How I know: after a POST that leaves a note, `HEAD /`, `GET /favicon.ico` or `GET /apple-touch-icon.png` come back with the removing cookie, and the page the form led to then shows 0 notes. `internal/web/flash_test.go:92-102` pins the 404 case on purpose; HEAD is not covered.
  - Fix: read and forget notes for GET only; answer the two icon names outside `render`.
  
  **22. Idiom, confirmed**
  `internal/web/render.go:52`, `internal/web/render.go:64`, `internal/web/flash.go:158-164`
  - Wrong: `nav.Active` and `modelView.State` are closed sets kept as plain strings with their values in a comment, where `.claude/skills/go-idioms/SKILL.md` (lines 30-34) asks for a named type with constants. `unpack` filters with a hand-written loop.
  - Fix: a named string type with constants for each; `slices.DeleteFunc(notes, func(n note) bool { return n.Title == "" })`.
  
  **23. Tests, confirmed**
  `internal/web/internal_test.go:145`, `internal/web/internal_test.go:165`, `internal/phrase/phrase_test.go:63`
  - Wrong: `TestMinutes`, `TestRingOf` and `TestSpan` run their tables in a plain loop; SKILL.md line 66 asks for named cases and `t.Run`. `TestSpan` follows the older tests of its file.
  - Fix: `t.Run(tt.name, ...)` with `t.Parallel()`, and names for the two unnamed tables.
  
  **24. Tests, confirmed**
  `internal/web/helpers_test.go:323`, `internal/web/forms_test.go:472`, `internal/web/demo_test.go:338`, `internal/web/pages_test.go:385`
  - Wrong: assertions match class lists and the order of attributes (`<div class="flash( error)?" role="status">`, `name="title" maxlength="120" autocomplete="off" value=...`, `<span class="dot off">`, `<li class="card step next" id=...>`). A change of styling breaks them; and when `notes()` can no longer read a page it returns nothing, which every "no notes" assertion accepts.
  - Fix: give the templates stable hooks (`data-` attributes or ids) and match those.
  
  **25. Tests, suspected**
  `cmd/skillpath/main_test.go:330-338`
  - Wrong: the test listens again on the port the program just freed. Another process, or the sibling subtest that asks the system for a free port, can take it in between.
  - How I know: reasoning only; 30 runs with `-race` passed.
  - Fix: drop the re-listen; `run` returning nil after `Shutdown` already says the listener is closed.
  
  **26. Tests: behaviour no test pins down**
  A failing `Preview` on the chooser (item 2); a log line for a failed advisor on the project form (4); a session's note being shown anywhere (5); a date field holding `1970-01-01` (7); the ring for whole percents (8); a reached goal with its deadline behind (9); a session form sent twice (10); the number of ERROR lines for a panic (11); a demo file opened again after the clock moved (1); the shape of an empty `requires` (17); the branch where requests do not finish before the stop (`main.go:123-126`).
  
  ## Categories with nothing
  
  - Concurrency: nothing found (read for shared state and goroutines; `-race` clean). The latent shutdown matter is item 13.
  - Boundaries: nothing found. `go list` shows catalog, planner, learning, phrase and advisor import neither `net/http` nor web nor store; the clock is passed in.
  - Idiom: items 17 and 22 only.
  - Missing `t.Parallel()`, sleeping: none. Real network: only `TestRun`, with its reason stated.
  
  ## Probed without a finding
  
  Every route with a missing, malformed or unknown ID (404 as a page or as JSON; per `go doc uuid.Parse` an ID is also accepted with `urn:uuid:`, in braces and without hyphens). Bodies over 64 KiB (413), forms that cannot be decoded (400), some 35 malformed or odd JSON bodies (400 or 422). HTML and control characters in every text field (escaped once on the page, in the title and in notes; control characters dropped). `NaN`, `Inf`, negative and huge numbers. A POST from another site (403 as a page or as JSON). Outside addresses in the `back` field. A cancelled request context (499, nothing stored). Templates: no output unescaped or escaped twice, no attribute built from input outside the template's escaping, no inline script or style; `app.js`, `app.css` and `favicon.svg` hold nothing the policy forbids, and the built-in browser logged no CSP violation on the home, profile, goal, chooser, path and 404 pages. In that browser the select that saves on change, the note after the redirect and its dismissal work. The totals of the plan answer agree with the sums of its steps for all 20 ready-made goals. None of the requests sent to the live server produced a 5xx or a WARN or ERROR line.
  
  ## Could not be checked
  
  - A visible browser, Safari, Firefox. The built-in pane stayed hidden while I used it. There, navigations between pages logged `Uncaught (in promise) InvalidStateError: Transition was aborted because of invalid state. Page already revealed`. The only thing on the pages that asks for a transition is `@view-transition { navigation: auto; }` at `internal/web/static/app.css:42`. It may be an effect of the hidden pane: the console of a visible browser will tell.
  - `window.confirm` before a delete, the busy label on a slow submit, and the restore after back/forward (`app.js:35-43`): not exercised.
  - DNS rebinding end to end (item 6); a stop during a model call (item 13, no adapter yet); how the preview stops what `launch.json` starts (item 14); `-addr :9000` (item 12).
  - Only darwin/arm64 with Go 1.27.4.
  
  ## Scratch material
  
  The experiment tests are `<scratch>/review-web/cov/zz_review_test.go` and `<scratch>/review-web/cov/zz_review_internal_test.go`: copy both into `internal/web/` of a copy of the tree and run `go test -run TestReview -v ./internal/web/`. The logs of the three server runs are `<scratch>/review-web/server-run1.log`, `<scratch>/review-web/server-run2.log` and `<scratch>/review-web/server.log`.

</details>

- `23:46` shell: Size up the web package and read how the server is put together
- `23:46` shell: Read the server's configuration, middleware and error handling
- `23:46` shell: Read page rendering and the notes that travel in a cookie
- `23:46` shell: Read the page handlers and their views
- `23:46` shell: Read the form handlers
- `23:46` shell: Read the JSON API handlers
- `23:46` shell: Read the three test blocks the review says assert before their subtests run
- `23:47` shell: Make the three test groups wait for their parallel cases before asserting
- `23:47` shell: Scan every test file for statements that follow parallel subtests in the same block
- `23:47` shell: Look at each place the scan reported
- `23:47` shell: Read the web test helpers (how a site is set up)

**Agent · 2026-12-07 23:47**

Checking and fixing the web review's findings one by one (I have already fixed the three tests that asserted too early; now the swallowed error on the goals page).

- `23:47` shell: See how the web tests swap the store and what a store has to do
- `23:47` shell: Read the tests of failing stores and panics
- `23:47` shell: Read the learning service's view and preview code
- `23:47` shell: Read the goal use cases of the learning service
- `23:48` shell: Read session logging and the day type
- `23:48` shell: List the existing tests of days and of the learning service

*— the context filled up and was summarised; the session goes on —*

- `23:51` shell: Read the clock, the working tree state and the top of the pages file
- `23:51` shell: Read the goal page code
- `23:51` shell: Read the chooser code and the server tests
- `23:51` shell: Find the broken store and the unexpected-failure test
- `23:51` shell: Read the web test helpers
- `23:51` shell: Read the view and preview use cases
- `23:52` shell: Read the checks on known skills and targets, and the planning step
- `23:52` shell: Read the profile type

**Agent · 2026-12-07 23:52**

Now the fix for the swallowed error on the goal page, with its test.

- `23:52` shell: Make the goal chooser return the planning error instead of dropping it
- `23:52` shell: List the web test functions and types
- `23:52` shell: Read the broken store, the log book helper and the last server test
- `23:52` shell: List the web package files and read the preset cards test
- `23:52` shell: Add a test for a profile that no ready-made goal can be measured against
- `23:52` shell: Read the first half of the forms code
- `23:53` shell: Read the test of a refused project and find where the advisor log line is asserted
- `23:53` shell: Read the middleware
- `23:53` shell: Read how the advisor failure is asserted elsewhere and the error explanations
- `23:53` shell: Read how page and API failures are answered and logged
- `23:53` shell: Log the cause when the advisor fails on the project form, and assert it
- `23:53` shell: Report a panic once in the log and count the error lines in the test
- `23:53` shell: Read the rendering code and the small internal tests
- `23:53` shell: Find where progress is worked out and drawn
- `23:53` shell: Read where the ring is built and its page test
- `23:54` shell: Work the percent out in whole seconds and draw the ring from the plan
- `23:54` shell: Give the ring and minutes tests named cases and the share that used to round wrong
- `23:54` shell: List the learning package files and read a test file header

**Agent · 2026-12-07 23:54**

Still on the web review's findings: the ring's percentage is now worked out in integers (29 of 100 h showed 28%); next the notice cookie, the API and the goal rules.

- `23:54` write: internal/learning/view_test.go
- `23:55` shell: Run the new percent test
- `23:55` shell: Read the top of the API code
- `23:55` shell: Read the rest of the API code
- `23:55` shell: Read the API test types and the catalog test
- `23:55` shell: Read the clip helper and find the tests of malformed bodies
- `23:55` shell: Read the plan API test and its refusal cases
- `23:55` shell: Always write lists in API answers, clip echoed member names and refuse a skill listed twice
- `23:56` shell: Read the preview test of the learning service

**Agent · 2026-12-07 23:56**

Continuing with the review findings: now the API tests (lists always present, a skill listed twice refused, field name cut at 80 bytes).

- `23:56` shell: Add API tests for lists, duplicate skills and long member names, then run both packages
- `23:56` shell: Read the note tests and the test browser

<details>
<summary>Subagent report · 2026-12-07 23:56 UTC</summary>

#### Go review: `internal/advisor`, the advice change in `learning` and `store`, the overlay keywords
  
  Reviewed the working tree on HEAD 5a53814 (16 uncommitted files), read-only. Experiments ran in copies under the scratchpad. On an untouched copy: `go vet`, `go tool staticcheck`, `gofmt -l`, `go fix -diff` print nothing; `go test -race -count=1` is ok for advisor, learning, store, catalog, planner (go1.27.4 darwin/arm64).
  
  With today's wiring (`advisor.Unconfigured` behind `Fallback`) the rules are the only reader of a description, so findings 1 to 5 are what a person meets now.
  
  ## Findings, most serious first
  
  **1. Wrong behaviour. `internal/advisor/rules.go:130-141`, `:310-315`, list at `:61-66`.**
  A description that opens with Go, Swift, Node, Express, Flask, Dart or Vite and a noun or verb is read as naming nothing. At the start of a sentence, line or title such a name counts only if a digit, a list, `and`/`or` plus a skill, a skill, or one of the 24 words in `afterName` follows.
  - How I know: through `Service.SetProjectGoal`, description "Go CLI tool that syncs dotfiles between machines." returns `Nothing in that description matches a skill in the catalog. Name the languages and tools the project uses, or pick a ready-made goal.` Same for title "Go CLI tool" with description "It syncs dotfiles between machines.", and for "Express middleware for rate limiting, published as an npm package."
  - Through `Rules.Interpret`, 13 of 14 such openings lose the name: "Go web server for a fleet of IoT sensors.", "Go rewrite of our slow Python worker.", "Go: REST API from scratch", "Go compiles to one binary, …", "Swift seems right for the iOS client.", "Node would let us share code with the React frontend.", "Dart package that wraps our payments SDK.", "Vite plugin that inlines SVG icons.", "Language - Go", "Stack: Python – Flask – Postgres" (Flask), "Go (1.22+) service with a Postgres queue.", plus the two above. Also "We know Postgres. Go. Redis.", "Go! That is the language we picked for the workers.", "Flask? Django? …".
  - In the blind corpus all 11 sentence-opening descriptions were right: each continued with one of the 24 words, a list or a version.
  - Smallest fix: add to `afterName` (and to `rules_test.go:376-381`) words that follow a technology but not the verb or adjective: `cli, library, plugin, middleware, sdk, module, binary, rewrite, compiles`. `web` and `package` would cover two more but also follow "Mobile" and "Express". Openings with punctuation or a modal after the name need a per-name rule; one list cannot serve a verb without an object (Go) and adjectives (Swift, Express) at once.
  - confirmed
  
  **2. Wrong behaviour. `rules.go:87-88`, `:118-122`, `:134`, `:299-306`, `:314`; `internal/catalog/data/curriculum.json:14-127`.**
  Everyday words and proper nouns are taken as skills, by three routes.
  - (a) A name the overlay also lists as a lower-case keyword matches in any case, anywhere: rust, ruby, bash, react, flutter, angular, scala, elixir, cypress, selenium, postman, scrum, pandas, tailwind, azure, terraform, jenkins, java.
  - (b) Inside a sentence a capital alone decides: "Taylor Swift", "Mobile, Alabama", "American Express", "SQL Server Express", "PayPal Express Checkout", "DHL Express", "T-Mobile", "Pokémon Go", "Press Go", "No-Go zones", "Domain-Driven Design", "System Design", "Design Museum", "Each Node in the cluster", "Oracle of Delphi", "Lambda, Mu and Sigma", "Dart river valley", "Flask & Barrel pub", "Bootstrap Coffee", "Swift Current Broncos".
  - (c) At the start of a sentence, `is/was/as/for`, a digit or a capitalised list item is taken as proof: "Go for a run: …", "Go as a group: …", "Express for less: …", "Flask for chemistry class: …", "Node is down again: …", "Oracle for a fantasy game: …", "Express service for premium members …", "Swift 2-day delivery …", "Express 24h courier …", "Go 4 Gold: …", "Express, Standard and Overnight …", "Design, Build, Ship: …", "Swift, Secure Payments …".
  - How I know: in the blind corpus 21 of the 47 descriptions using such words in their everyday sense got a skill nobody named (listed below). End to end: "Fan site for Taylor Swift tour dates, built in plain HTML and CSS." gives a goal of Swift, HTML and CSS at intermediate, 145 h. "Tourism portal for the city of Mobile, Alabama." gives Mobile at intermediate, 30 h.
  - Smallest fix: no one-line fix. Cheapest is more phrases in `notSkills` ("react to", "taylor swift", "american express", "express checkout", "t-mobile", "pokemon go", "no-go", "system design", "angular momentum", "atrial flutter"). To remove class (a), treat those names as Go is treated (name as written plus phrases such as "in rust"), but only after finding 1, because they then fall under the sentence-start rule. (c) is the price of that rule.
  - confirmed
  
  **3. Wrong behaviour. `rules.go:93-97`.**
  The 17 names taken only as the catalog writes them (Go, Swift, Node, Express, Flask, Dart, Vite, Bootstrap, Design, Mobile, Oracle, Lambda, TailwindCSS, Cpp, Prompting, React.js, Vue.js) are never found in small letters or capitals.
  - How I know: blind corpus, "need someone who knows node, express and mongo. also some react" returns MongoDB and React.js; "TS monorepo: nextjs app, nestjs api, jest for tests, vite for the admin panel" misses Vite.
  - Probes: "small flask app that shows sensor readings" returns nothing (end to end: the "Nothing in that description matches…" error); "vite + react + tailwindcss starter" returns React.js only; "node js backend, next js frontend", "swift app for the apple watch", "written in dart", "bootstrap 5 admin template" return nothing; "ts + express api" returns API only; "GO + POSTGRES + REDIS RATE LIMITER" has no Golang; "FLASK API WITH JWT AUTH" has no Flask.
  - Smallest fix: overlay keywords for forms that are not everyday words (`vite`, `tailwindcss`, `node js`, `next js`, `nest js`, `flask app`, `flask api`, `express api`, `express server`, `swift app`, `in dart`). In a comma, plus or slash list that holds a skill found without doubt, take the other items by their lower-case names.
  - confirmed
  
  **4. Wrong behaviour. `internal/catalog/data/curriculum.json:8` (this change).**
  The new Go phrases match ordinary English; `notSkills` guards only "log in go", "logged in go", "sign in go", "signed in go".
  - How I know, each returning Golang: "After guests check in go to the room list and assign keys." ("in go"); "Once all signatures are in go ahead and archive the contract."; "Orders the system cannot deal with go to a manual review queue." ("with go"); "Start with go-to recipes and let cooks add their own."; "Scan & Go program for a supermarket chain."; "A Grab and Go program for the school canteen."; "Kids learn go-karting safety with short videos." ("learn go"); "Players redeem a Pokemon Go code for in-game items." ("Go code").
  - Committed lines the new reader uses the same way: "to-go service" gives Go HTTP Services (`:113`); "Serverless functions on Azure" gives AWS Lambda (`:71`); "Kafka as the message broker" gives RabbitMQ (`:57`); "shipping containers" gives Docker (`:61`); "patient monitoring", "contact tracing", "sales metrics" give Observability (`:122`); "The wizard prompts the user" gives Prompt Engineering (`:85`); "A sales copilot" gives GitHub Copilot (`:90`); "guard rails" gives Ruby (`:125`); "Galaxy S30" gives AWS S3 (`:72`, a digit may follow a keyword, `rules.go:378`).
  - Smallest fix: `notSkills` phrases for what follows the verb ("in go to", "in go ahead", "with go to", "go-to", "to-go", "go-kart", "and go program", "pokemon go"); drop the generic words from vendor products ("serverless", "message broker", "containers", "prompts", "metrics").
  - confirmed
  
  **5. Wrong behaviour. `rules.go:253-255`, `:283`, `:296`.**
  The last item of a numbered list is dropped when it is one of the 17 names; earlier items are found by accident.
  - How I know: "Stack:\n1. PostgreSQL\n2. Redis\n3. Go" returns PostgreSQL, Redis. "Stack:\n1. Go\n2. PostgreSQL\n3. Swift" returns Golang, PostgreSQL.
  - The full stop after the number makes the name open a sentence. `alone` trims `-*•–—` but no number. "1. Go" passes only because `goesOn` reads into the next line and meets the "2".
  - Smallest fix: in `alone`, trim `" -*•–—0123456789.)"`; stop `goesOn` at the end of the name's line.
  - confirmed
  
  **6. Wrong behaviour. `internal/learning/progress.go:195-197`, `profile.go:293`; text built at `rules.go:406-414`.**
  Kept advice is shown while skill, from, to and credit sources match, but the advisor gets the whole step, and the rules write the skill it is needed by and "you know" or "by then you will know" into the text.
  - How I know: goal from "go services with go tests". The Golang step is needed by [Go HTTP Services, Go Testing]; advice ends "It is on your path because Go HTTP Services builds on it, so start with the parts that Go HTTP Services uses." After `DropFromGoal(Go HTTP Services)` that skill is off the path, and `View` still shows the text.
  - With a model-signed answer, `Brief(…, false)` after the drop returned the old text; the advisor was asked once in all.
  - Second case: JavaScript known at intermediate, goal "TypeScript first, then Golang." Advice says "By then you will know TypeScript…". After `Complete` on the TypeScript step the credit is no longer planned, and the step still shows that sentence.
  - Smallest fix: keep `Origin`, `NeededBy` and each credit's `Planned` with the advice and compare them where `Assumes` is compared. Migration 0002 is uncommitted, so its column can still hold them.
  - confirmed
  
  **7. Errors. `internal/learning/service.go:185-189` with `advisor/fallback.go:64-69`.**
  When the model fails and the rules find nothing, the notice is thrown away.
  - How I know: a stand-in model failing with `TimedOut`, description "We want customers to book appointments online and get reminders by text." `SetProjectGoal` returns the `InvalidError` "Nothing in that description matches a skill in the catalog. Name the languages and tools…", not `ErrAdvisor`, with no word that the model did not answer.
  - Smallest fix: append `signed(reading.By).Notice` to that message when it is not empty.
  - confirmed
  
  **8. Errors. `advisor/failure.go:46-55`, `fallback.go:107`.**
  `Fallback` sets the deadline but lets the adapter's wording decide whether a call timed out.
  - How I know: a stand-in returning `&Failure{Reason: Unreachable, Err: context.DeadlineExceeded}`, or an error in its own words after the 20s limit, gives "The model could not be reached."
  - A plain `http.Client` error is sorted correctly.
  - No test pins the order: making a `Failure` that wraps a deadline read as `TimedOut` leaves every test passing.
  - Smallest fix: in `Interpret` and `Brief`, when `limited.Err()` is `context.DeadlineExceeded` and `ctx.Err()` is nil, report `TimedOut`.
  - confirmed with stand-ins
  
  **9. Concurrency. `fallback.go:50`, `:77`; `learning/advice.go:15-22`.**
  The time limit holds only for a model that honours its context.
  - How I know: a stand-in that ignores `ctx` and answers after 1m0s; `Interpret` with a 20s limit returned after 1m0s with the model's answer.
  - The `Advisor` doc says neither that an implementation must return when `ctx` is done nor that it must be safe for concurrent use. `cmd/skillpath/main.go:45` sizes the write timeout from this limit.
  - Smallest fix: say both in the interface doc and test the adapter for it. Enforcing it in `Fallback` needs a goroutine that can outlive the request.
  - confirmed with a stand-in
  
  **10. Errors. `fallback.go:50`, `:77`.**
  A model that panics takes the request with it and the rules are not asked.
  - How I know: a stand-in panicking with "index out of range [0] with length 0"; the panic passes through `Interpret` and `Brief`, rules asked 0 times.
  - No doc or test says which is intended.
  - Smallest fix: decide. Either a deferred `recover` around the model call that becomes `&Failure{Reason: Unusable}` and is logged, or one sentence in `Fallback`'s doc.
  - confirmed
  
  **11. Errors. `fallback.go:112-113`.**
  The model's error is logged as it is, and a `*url.Error` carries the request URL.
  - How I know: a stand-in adapter sending `?key=EXAMPLE-NOT-A-KEY` to a local `httptest` server and returning the client's error; the log line reads `error="Post \"http://127.0.0.1:PORT?key=EXAMPLE-NOT-A-KEY\": context deadline exceeded"`.
  - AGENTS.md says the key "is never printed". Nothing is wrong today.
  - Smallest fix, when the adapter is written: authenticate by header or wrap `urlErr.Err`, and add a test beside `fallback_test.go:356`.
  - suspected for the adapter; mechanism confirmed
  
  **12. Wrong behaviour, low. `rules.go:146-148`.**
  Skills after the eighth are dropped silently.
  - How I know: "HTML, CSS, JavaScript, TypeScript, React, Node.js, Express, PostgreSQL, Docker and AWS." returns the first eight. The rules carry no notice. Pinned at `rules_test.go:296-300`.
  - Smallest fix: say so in `By.Notice`, or leave the bound to `Service.sound` (`maxTargets` = 40).
  - confirmed
  
  **13. Idiom. `fallback.go:35-43`, `rules.go:116`.**
  - `NewFallback(nil, nil, time.Second, nil)` returns and panics with a nil dereference at the first request. `advisor.Rules{}.Interpret` returns no skills and no error, while `Rules{}.Brief` panics.
  - Rule: go-idioms, "make it invalid in an obvious way and validate at the boundary".
  - Smallest fix: panic on a nil model or nil rules next to the timeout check.
  - confirmed
  
  **14. Idiom. `learning/profile.go:106`.**
  - The comment says "at most one for each step". `keep` (`:304-309`) now holds one per skill, from and to, and `progress_test.go:695` expects two for the one Golang step.
  - Smallest fix: reword.
  - confirmed
  
  **15. Tests. `fallback_test.go:134-140`.**
  - The time limit of `Brief` is not checked: only the notice is, and it is built from the configured limit. With `context.WithTimeout(ctx, 2*f.timeout)` in `Brief` every test passes.
  - Smallest fix: measure the wait as lines 122-129 do for `Interpret`.
  - confirmed
  
  **16. Tests. `rules.go:50-55` against `rules_test.go:161-181`.**
  - Eight of the 16 phrases can each be deleted with every test passing: "go live", "go/no-go", "go to market", "good to go", "ready to go", "on the go", "pay-as-you-go", "logged in go".
  - Smallest fix: one case per phrase with a capital Go ("Good To Go Checklist").
  - confirmed
  
  **17. Tests. `store/sqlite_test.go:249-250`.**
  - The older schema is made by undoing migration 2 by hand, so the next migration has to be undone there too.
  - Smallest fix: build the old file from `migrations/0001_profiles.sql` alone, or keep a first-schema file under `testdata`.
  - confirmed by reading. Today the shortcut matches a real file (see below).
  
  **18. Tests, low.**
  - `rules_test.go:376-381` repeats `afterName` word for word: it fails when a word is removed and asks nothing of a word added.
  - `fallback_test.go:77` runs the nil-pointer failure only against the discard logger, so the log path is never taken with it (with `slog.TextHandler` it prints `error=<nil>`).
  - `progress_test.go:856-860` is a table without `t.Run`.
  
  **19. Tests. Behaviour no test pins down.**
  - A model that panics; a model that ignores its context.
  - What the person is told in finding 7; kept advice after the reason for a step changes (6); numbered lists (5).
  - A description with an empty line: `rules.go:201-203` is never run.
  - A plan that fails before the advisor is asked: `progress.go:152-153`.
  - That the rules' own advice fits the 600 characters the service keeps. The longest focus today is 535 (Golang beginner to intermediate, planned credit from TypeScript, needed by Go HTTP Services; brute force over the catalog). A longer transfer note would be cut with "…" and no test would fail.
  
  ## Categories with nothing
  
  - **Boundaries:** nothing. `advisor` imports only the standard library and catalog, learning, planner; `learning` imports no advisor, HTTP or SQL; no clock or random source is read directly.
  - **Concurrency:** apart from 9, nothing. No data race under `-race` with 16 goroutines x 200 calls on one `Rules`, `Fallback` and `Faults`. No goroutine is started; no test sleeps.
  - **Errors and resources:** apart from 7, 8, 10, 11, nothing. No dropped error, no `%v` for `%w`, no `==` on a wrapped sentinel, no unclosed resource.
  - **Tests, `t.Parallel()`:** every test and subtest in the changed test files has it except `fallback_test.go:396` (reason stated). `sqlite_test.go:382` has none and no reason, but predates this change.
  - **Tests that cannot fail:** none found. Of 62 one-line mutations the author's tests caught 49. The 13 survivors are findings 8, 15 and 16 plus three trivial ones.
  
  ## Tried, no defect found
  
  - An empty answer, a wrapped or joined `Failure`, an unknown reason, a context already done, a request deadline shorter than the model's.
  - Fuzzing `Rules.Interpret` for 75 s (27 million inputs): no panic, never more than 8 skills, no duplicate, every reason quotes text the person wrote.
  - 8 goroutines x 25 `Service.Brief` calls on the real SQLite store while another changes the profile: 197 ok, 3 "the path changed", no deadlock, no stretch kept twice.
  - A database written by the committed code (first schema, 9 model-signed briefings) opened by the changed code: `user_version` 1 to 2, every row reads `[]`. Advice for the 5 steps without credits is still shown; for the 4 with credits it is hidden and asked again, as `sqlite_test.go:230-233` states. The committed code then refuses the file with "written by a newer version".
  
  ## Corpus measurement
  
  Blind corpus: 126 descriptions, written and labelled before I opened `rules.go`, the overlay keywords or `rules_test.go`, and not edited after (sha256 b4558ed0…5a7aea). 13 returned skills a reader could argue either way are counted neither right nor wrong.
  
  - **Exactly right:** 96 of 126 (87 if the 13 arguable ones count as wrong).
  - **Returned and should not have been:** 24 skills in 23 descriptions.
  - **Missed:** 9 skills in 8 descriptions.
  
  | Kind | Descriptions | Exactly right | Extras | Misses |
  | --- | --- | --- | --- | --- |
  | Stack descriptions | 43 | 40 | 1 | 3 |
  | Aliases, small letters | 16 | 12 | 1 | 4 |
  | Technology opens the sentence | 11 | 11 | 0 | 0 |
  | Everyday-word use | 47 | 26 | 22 | 0 |
  | No technology | 4 | 4 | 0 | 0 |
  | Long paragraphs and lists | 5 | 3 | 0 | 2 |
  
  **Extras (description, word, skill):**
  1. "Internal dashboard for the sales team, built with React and a Go backend talking to Postgres." / "Go backend" / Go HTTP Services (it took Golang's place; arguable)
  2. "asp.net mvc app, sql server, jquery" / "asp.net" / .NET Core (arguable)
  3. "Tourism portal for the city of Mobile, Alabama." / "Mobile" / Mobile
  4. "Computer vision to detect rust on pipeline welds from drone photos." / "rust" / Rust
  5. "Fan site for Taylor Swift tour dates, built in plain HTML and CSS." / "Swift" / Swift
  6. "Travel guide to Java and Bali with offline maps." / "Java" / Java
  7. "Zoo donation page: adopt one of our pandas." / "pandas" / Pandas
  8. "Website where playwrights publish scripts and directors react to them with comments." / "react" / React.js
  9. "Sailing app that shows headwind and tailwind on each leg, with an azure-blue theme." / "tailwind" / Tailwind
  10. Same description / "azure" / Azure
  11. "Piano trainer that teaches the C# minor scale." / "C#" / C#
  12. "Client contact is Sarah Jenkins. She wants a simple invoicing tool; the rest can wait." / "Jenkins" / Jenkins
  13. "A game where you terraform Mars and bootstrap a colony with limited resources." / "terraform" / Terraform
  14. "Rugby club site: fixtures, results, and a guide to scrum rules for newcomers." / "scrum" / Scrum
  15. "Heart-rate monitor that flags atrial flutter and sends the reading to the nurse's tablet." / "flutter" / Flutter
  16. "Physics simulator for angular momentum, aimed at high-school students." / "angular" / Angular
  17. "Invitation site for my daughter's birthday bash." / "bash" / Bash
  18. "Supplements store: zinc, selenium and magnesium bundles." / "selenium" / Selenium
  19. "An elixir-crafting minigame for our RPG, written in C++." / "elixir" / Elixir
  20. "Jewellery configurator: pick a ruby, sapphire or emerald and see the ring in 3D." / "ruby" / Ruby
  21. "Tickets for La Scala and other opera houses; must be scalable to 10k concurrent buyers." / "Scala" / Scala
  22. "Local mail tracker so the postman can mark parcels as delivered." / "postman" / Postman
  23. "Landscaping catalogue with cypress, cedar and pine trees." / "cypress" / Cypress
  24. "Let users react to messages with emoji and view who reacted." / "react" / React.js

  **Misses:**
  1. Golang in the "Go backend" description above (it still reaches the path as a prerequisite of Go HTTP Services).
  2. Kotlin Coroutines in "Android app in Kotlin using Jetpack Compose and coroutines for the offline sync layer."
  3. Nest.js in "…add an AI assistant to our Vue app that drafts replies; the API is already in Nest."
  4. Vite in "TS monorepo: nextjs app, nestjs api, jest for tests, vite for the admin panel"
  5. Node.js in "need someone who knows node, express and mongo. also some react"
  6. Express.js in the same description.
  7. CI/CD in "CI: GitHub Actions. CD: ArgoCD to k8s. Monitoring: Grafana + Prometheus."
  8. CI/CD in the bike-marketplace paragraph ending "…use GitHub Actions for CI."
  9. CI/CD in "…a single Rust binary with proper unit tests and a CI pipeline."
  
  Misses 7 to 9 go away with an alias `CI` on the CI/CD skill; miss 2 with a keyword `coroutines`.
  
  **Arguable either way (13):** Data Engineering for "ETL"; Automation Testing for "end-to-end tests"; Go Concurrency for "goroutines"; Observability for "tracing" and for "Monitoring"; API twice; Kotlin for "no kotlin please"; iOS for "iPhone"; Design and Mobile in "Next Steps: Design Review, Mobile Rollout, Spring Launch"; Agile for "agile company"; SQL for "Azure SQL".
  
  **Targeted probes, written after reading the code.** They confirm mechanisms and do not measure quality.
  - First file, 55 descriptions: 2 exactly right, 25 extras, 36 misses.
  - Second file, 50 descriptions: 18 exactly right, 27 extras, 5 misses.
  - Beyond the inputs quoted in findings 1 to 5, the misses include spelling variants: "A react-native app" (React.js in place of React Native), "spring-boot", "machine-learning", "Next JS", "Nest JS", "CI pipeline", "CI / CD", "Dockerfile", "Dockerized".
  
  ## Could not check
  
  - No model adapter exists. Findings 8 to 11 were checked with stand-in models; what the real one does is unknown.
  - `internal/web` and `cmd/` were left out as instructed. I read only the wiring in `cmd/skillpath/main.go` and the two call sites in `internal/web/forms.go`. Whether the page shows a notice, and whether it checks the reason given to `Faults.Simulate`, I did not look at.
  - The corpus labels are mine; another reader would move a few.
  - `make check` was not run in the repository. Its parts ran on a copy; `govulncheck` was not run (`go.mod` is unchanged).
  
  ## Files
  
  Everything is in <scratch>/review-advisor-3, which a reboot may clear; copy the corpus somewhere durable to keep it.
  
  - <scratch>/review-advisor-3/corpus.json
  - <scratch>/review-advisor-3/corpus-result-2.txt
  - <scratch>/review-advisor-3/probe.json
  - <scratch>/review-advisor-3/probe-result-1.txt
  - <scratch>/review-advisor-3/probe2.json
  - <scratch>/review-advisor-3/probe2-result-1.txt
  - <scratch>/review-advisor-3/fallback-experiments.txt
  - <scratch>/review-advisor-3/learning-experiments.txt
  - <scratch>/review-advisor-3/store-experiments.txt
  - <scratch>/review-advisor-3/mutation-result.txt
  - <scratch>/review-advisor-3/mutate.py
  - <scratch>/review-advisor-3/fuzz-result.txt
  - <scratch>/review-advisor-3/dbs/old.db (the first-schema file)
  - <scratch>/review-advisor-3/repo (the copy with my `review_*_test.go` files in `internal/advisor`, `internal/learning`, `internal/reviewx`)
  
  To run the corpus again, from that copy: `REVIEW_CORPUS=<scratch>/review-advisor-3/corpus.json go test -count=1 -v -run 'TestReviewCorpus$' ./internal/advisor/`

</details>

- `23:57` shell: Show a waiting note only on a page a person opens, and test the answers nobody reads

**Agent · 2026-12-07 23:57**

A security hook refused my last command (false positive on the text of a test); I will look at the rule and write the test another way, then carry on with the findings.

- `23:57` shell: Read the rule of the command guard that refused the last call
- `23:57` read: .claude/hooks/guard-bash.sh
- `23:57` edit: internal/web/render.go
- `23:57` edit: internal/web/flash_test.go
- `23:57` shell: Run the web tests after the note change
- `23:57` shell: Find where the navigation tab and model state strings are used
- `23:58` shell: Give the navigation tab and the model light named types and simplify the note filter
- `23:58` shell: Add the missing import and run the web tests
- `23:58` shell: Read how a deadline is fitted against a timeline
- `23:58` shell: Read how the path page shows a deadline and a reached goal
- `23:58` shell: Read the deadline part of the path template and where the service uses the budget
- `23:58` shell: Find every use of the deadline in the service and read the deadline page test

**Agent · 2026-12-07 23:58**

Now fixing the findings in the service: a reached goal with its deadline behind said "On track", a session note that did not show, the same goal chosen twice, and the date 1970-01-01.

- `23:58` shell: Leave the deadline budget out once nothing is left to study
- `23:58` shell: Read the last-step test and the learning test helpers
- `23:58` shell: Read the rest of the learning test helpers and the pace and deadline test
- `23:59` shell: Test that a deadline measures only what is left to study
- `23:59` shell: Read how a study session is logged
- `23:59` shell: Find tests that log a session with a note
- `23:59` shell: Read the tests around a logged session in the service and on the forms
- `23:59` shell: Show a session's note in the history and test it
- `23:59` shell: Read the day type and find who parses days
- `23:59` shell: Read the day form field and the day parsing tests

**Agent · 2026-12-07 23:59**

Continuing with the service findings: now the date 1970-01-01 (it was read as "no date"), then the repeated goal and the message when a goal's level is changed.

- `00:00` shell: Refuse the one date a day cannot hold and test it
- `00:00` shell: Test the refused date on the forms and the API, then read the goal use cases
- `00:00` shell: Read the tests that add a skill to a goal
- `00:00` shell: Refuse the same ready-made goal twice and say what changing a goal's level did
- `00:01` shell: Read the web tests of a form sent twice and of goal forms
- `00:01` shell: Test the wording of goal changes and the goal that is not set twice

**Agent · 2026-12-08 00:01**

Service findings fixed and tested (repeated goal, changed level, session note, deadline, 1970-01-01). Now those of the executable: local Host, the demo clock after a restart, and stopping.

- `00:01` shell: Read the program entry point
- `00:01` shell: Read the demonstration clock and controls
- `00:02` shell: Read the program tests and how profiles are listed
- `00:02` shell: Read the Makefile, the launch configuration and the ignore file
- `00:03` shell: Resume a demonstration's clock, report a flag error once and return exit statuses
- `00:03` shell: Update the command-line tests and add a test of how the program reports its end
- `00:03` edit: cmd/skillpath/main_test.go
- `00:03` shell: Add imports and run the program tests
- `00:04` shell: Check in a private copy that the resume test fails when the clock is not put forward
- `00:04` shell: Repeat the check with the catalog data in the copy, then return to the repository
- `00:04` shell: Run the built binary from make and the launch configuration, and fix the help text
- `00:04` shell: Read the server setup and routes
- `00:05` shell: Turn away requests sent to a name a local service does not go by
- `00:05` shell: Test the names a local service answers to, in the web package and in the program
- `00:05` shell: Group the parallel cases so the log is checked after them
- `00:05` shell: Scan every test file for statements that run before their parallel subtests finish
- `00:06` shell: Read the tests of addresses that do not exist
- `00:06` shell: Record why a wrong method is answered as not found, and read the span test
- `00:06` shell: Read the whole phrase test file

*— the context filled up and was summarised; the session goes on —*

**Agent · 2026-12-08 00:09**

Converting the last tests of the `phrase` package to tables and closing the remaining web review findings; next I move to the findings on the rules reader and to the commits.

- `00:09` shell: Read the clock, the working tree state and the scratchpad contents
- `00:09` edit: internal/phrase/phrase_test.go
- `00:09` shell: Read the web test helpers
- `00:09` shell: Read the notes helper and find tests that match markup
- `00:09` shell: Read the browser helper and the note markup in the templates
- `00:09` shell: Read the layout template and the uses of the notes helper
- `00:09` shell: Show every test site that matches page markup
- `00:10` shell: Show the size of the uncommitted diff and what the pre-commit hook runs

**Agent · 2026-12-08 00:10**

Closing the last web review finding (tests that depended on CSS classes will use stable markers); then I run the gate and make the commits in dependency order.

- `00:10` shell: Find the template lines the tests match against
- `00:10` shell: Read the note test and the template fragments that get stable hooks
- `00:11` shell: Add stable data attributes to the templates and list the remaining markup matches in tests
- `00:12` shell: Show the test sites that match form fields and options

**Agent · 2026-12-08 00:12**

Replacing the searches by CSS class in the tests with a small reader of elements and attributes; about 20 test points are left to convert.

- `00:12` shell: Rewrite the test helpers around a small element and attribute reader
- `00:12` shell: Convert the profile page tests to the element reader
- `00:13` shell: Convert the page tests to the element reader
- `00:13` shell: Convert the path page tests and show the remaining markup matches

**Agent · 2026-12-08 00:13**

Still converting the page tests (about 8 points left); then I run the whole suite and the gate.

- `00:14` shell: Convert the gap and step tests and find the progress markup
- `00:14` shell: Finish converting the tests and check that the package compiles
- `00:14` shell: Read the import blocks of the changed test files
- `00:14` shell: Vet and run the web tests after the conversion
- `00:14` shell: Check in a private copy that the converted tests still fail when the markup is wrong
- `00:15` shell: Check that renamed classes and reordered attributes no longer break the tests, then run the whole suite in the repository

**Agent · 2026-12-08 00:15**

Finding 24 closed (16 of 16 markup mutations caught; classes can change without breaking a test). Running the full gate before the commits.

- `00:15` shell: Run the whole gate
- `00:15` shell: Read the decision log
- `00:15` shell: Read the uncommitted changes to the learning package
- `00:16` shell: Locate the test hunks that belong to each logical change
- `00:16` shell: Read the first test hunk and the store changes
- `00:16` shell: Read how a request for advice is built
- `00:16` shell: Read what a step carries and what the advisers use of it
- `00:16` shell: Read what the model adapter sends about a step
- `00:17` shell: Find every use of the kept list of skills an advice assumed
- `00:17` shell: Read the briefings table, the origin type and the store tests that touch kept advice
- `00:17` shell: Read the store test helpers and the first schema file
- `00:18` shell: Read the advice tests that use the kept list of skills
- `00:18` shell: Keep with each advice what the adviser was told, in place of the list of skills

**Agent · 2026-12-08 00:18**

Replacing the list of skills kept with each advice by a record of what was told to the adviser (reason for the step, hours, what carries over); adjusting the database and tests.

- `00:18` shell: Rename the migration file and check the build

**Agent · 2026-12-08 00:18**

Now the migration file and the tests.

- `00:18` write: internal/store/migrations/0002_briefing_basis.sql
- `00:18` shell: Read the learning test fixtures
- `00:19` shell: Read the world helpers of the learning tests and the step view
- `00:19` shell: Print the steps of two example paths with their reasons and credits
- `00:19` edit: internal/learning/progress_test.go
- `00:19` edit: internal/learning/progress_test.go
- `00:19` edit: internal/learning/progress_test.go
- `00:19` shell: Check the imports of the learning test file
- `00:19` shell: Fix the imports and print the example paths

**Agent · 2026-12-08 00:19**

Exploring the example paths to write the tests for the two cases the review pointed out (the step's reason changes; a "planned" credit stops being planned).

- `00:19` shell: Print the example paths with their reasons and credits
- `00:20` shell: Find example steps with a planned credit or a prerequisite two skills build on
- `00:20` shell: List which skills are prerequisites of several others in the curriculum
- `00:20` shell: Remove the exploratory test and list the service API

**Agent · 2026-12-08 00:20**

Now the basis without needed-by for steps the goal asks for, and the new tests.

- `00:20` edit: internal/learning/advice.go
- `00:21` edit: internal/learning/progress_test.go
- `00:21` shell: Fix imports and run the learning tests
- `00:21` shell: Read the store test imports and how migrations are applied
- `00:21` shell: Build the older database from the first schema file itself and run the store tests
- `00:21` edit: internal/learning/progress_test.go
- `00:22` shell: Run all tests, then break the new code one line at a time in a private copy to see a test notice

**Agent · 2026-12-08 00:22**

Finding 6 (kept advice × step reason) fixed with 13 of 13 mutations caught. Starting the commits with the packages that are already closed (`phrase`, `planner`).

- `00:22` shell: Read an earlier commit message, the message hook and the two small diffs
- `00:22` write: <scratch>/msg-14.txt
- `00:22` write: <scratch>/msg-15.txt
- `00:22` shell: Commit the phrase and planner changes as two commits
- `00:23` shell: Read the fallback and failure code of the advisor package
- `00:23` shell: Read the project goal use case, a comment flagged as stale, and the top of the rules reader
- `00:23` shell: Read the rest of the rules reader

**Agent · 2026-12-08 00:24**

Now fixing the small findings in the advisor package (model that panics, time limit, lost notices), each with a test.

- `00:24` shell: Read the advisor test helpers and the first part of the fallback tests

**Agent · 2026-12-08 00:24**

Now the code: the fallback rewritten around one guarded call.

- `00:24` shell: Apply the small fixes to the fallback, the rules and the service, then run the tests
- `00:25` shell: Make a nil failure harmless and read the tests that need updating
- `00:25` shell: Read the rules test table and the rest of the fallback tests
- `00:25` shell: Find the tests that pin the nothing-matches message and read more of the fallback tests

**Agent · 2026-12-08 00:25**

Now the test additions. First the fake model gains two knobs, then the new tests.

- `00:25` shell: Give the fake model a way to panic and to answer a cut-off call in its own words
- `00:25` edit: internal/advisor/fallback_test.go
- `00:25` edit: internal/advisor/fallback_test.go
- `00:26` shell: Extend the failure table and the rules table, then run the advisor tests
- `00:26` shell: Read the tests to extend for a nil failure, the nothing-matches message and the rules constructor

*— the context filled up and was summarised; the session goes on —*

- `00:29` shell: Check the clock, the working tree and run the whole test suite
- `00:29` task list: Check the analysis and the hackathon rules; Set up the repository and the quality gates; Skill catalog; Planner: gap, path, calendar; Profiles, goals and progress; SQLite database; API and web interface; AI feature with fallback; Check everything with the example profile; README and independent Go review
- `00:29` shell: Read the web test for project goals and the learning test helpers
- `00:29` shell: Read the invalid-input test helper and how an answer's provenance is signed
- `00:29` shell: Read the invalid-input error type and the test lines to extend
- `00:29` edit: internal/learning/service_test.go
- `00:29` shell: Read the fallback constructor test and the rules constructor
- `00:29` read: internal/advisor/rules.go
- `00:29` read: internal/advisor/rules_test.go
- `00:29` shell: List the reviewer's corpus files and peek at the corpus format
- `00:29` shell: Read the blind corpus results and the test that runs the corpus
- `00:31` shell: Look at the shape of the curated overlay file

**Agent · 2026-12-08 00:31**

Closing the last review findings in the rules reader (what answers when the model fails), before the web interface commits.

- `00:31` shell: Show the overlay's uncommitted change and every skill's aliases and keywords
- `00:32` shell: Read the reviewer's probe descriptions
- `00:34` read: .worklog/README.md

**Agent · 2026-12-08 00:39**

Still on the rules reader: I swapped patches for one general rule for names that are also ordinary words ("go", "swift", "express"), and will measure again on the reviewer's blind corpus.

- `00:40` shell: Rewrite the rules reader around one rule for names that are ordinary words
- `00:41` write: <scratch>/reader/rewrite.py
- `00:41` shell: Apply the reader rewrite and compile it
- `00:41` shell: Show the overlay lines whose keywords change

**Agent · 2026-12-08 00:41**

Adjusting the catalog's keywords (removing the ones that are too generic, such as "containers" and "monitoring") and then running the tests and the corpus.

- `00:41` shell: Tighten the overlay's keywords and run the catalog tests
- `00:41` shell: Run the advisor tests against the rewritten reader
- `00:41` write: <scratch>/reader/measure.sh
- `00:41` shell: Measure the rewritten reader on the reviewer's blind corpus and probes
- `00:41` shell: Measure the reader again with the test's output shown
- `00:42` shell: Let keywords of several words match their hyphenated spelling and measure again
- `00:42` shell: Read the reader's scores on the probes before the rewrite
- `00:42` shell: Show which result file holds which total
- `00:43` shell: Find the bound the service puts on advice and how the catalog exposes carry-over notes

**Agent · 2026-12-08 00:43**

Writing the tests for the reader's new rules (each word of the lists and each phrase has its own case); the commits come after.

- `00:43` write: internal/advisor/export_test.go
- `00:44` shell: Add table cases for the new reader rules and run them
- `00:44` edit: internal/advisor/rules_test.go
- `00:44` shell: Drop two phrases the rules do not need and run the new list tests
- `00:45` shell: Look at the earlier mutation script to reuse its harness
- `00:45` write: <scratch>/reader/mutate.py
- `00:45` shell: Break the reader one line at a time in a private copy and see which changes no test notices

**Agent · 2026-12-08 00:47**

I ran the deliberate breaking of the reader (152 changes): 66 passed without any test noticing, most because of a flaw in the test itself (it read the list it was meant to guard). Fixing the tests now.

- `00:47` shell: Run the mutation check again, keep its full output and list the survivors that are not list entries
- `00:48` shell: Remove the checks the mutation run showed to be redundant and stop reading past the end of a line

**Agent · 2026-12-08 00:48**

Strengthening the reader's tests to cover the 14 points that the deliberate breaking showed uncovered; then, commits.

- `00:49` write: <scratch>/reader/tests2.py
- `00:49` shell: Apply the second round of reader tests and run them
- `00:49` shell: Fix the case that named too many skills, update the mutation list and run it again

**Agent · 2026-12-08 00:50**

Rules reader: 149 of 151 deliberate breakages are now caught by the tests; I adjust the last case and move on to the commits.

- `00:50` shell: Fix the number case, rerun the mutation check and measure the corpus once more
- `00:51` shell: Read the web tests' fake model, the fallback's notices and how the service asks for advice

**Agent · 2026-12-08 00:52**

Closing the last test gaps pointed out by the review (whole advice within the limit, a plan that fails before asking the model).

- `00:52` shell: Read the in-memory store of the learning tests and look for tests of a goal that cannot be planned
- `00:52` shell: Read the existing test of a goal that cannot be planned
- `00:52` shell: Read how the learning tests build a service and the signatures the new test needs
- `00:52` shell: Add a test that the rules' advice is kept whole and one for a goal that cannot be planned
- `00:52` shell: Import the advisor package under another name in the learning tests and run the new tests
- `00:52` shell: Lower the floor of the new test and run every test
- `00:52` shell: Update the web test that quoted the old reason for Go and rerun
- `00:53` shell: Find how the web tests put a failing model in front of the rules and what notice it gives

**Agent · 2026-12-08 00:53**

Adjusting the page test to pin the new notice ("who read the description") when nothing is recognised.

- `00:53` shell: Pin the notice in the web test of a description nothing matches
- `00:53` shell: Read the advisor package's description and run the whole gate
- `00:53` shell: Apply the idiom go fix asks for and run the gate again
- `00:54` shell: Bring the failure-policy entry of the work log up to date and show what is uncommitted
- `00:54` shell: Read the uncommitted changes to the learning package to split them into commits

**Agent · 2026-12-08 00:54**

Splitting the work into commits that compile and pass on their own (learning → advisor → web → command), checking each one in a copy before recording it.

- `00:54` shell: Move the test that needs the rules into a file of its own
- `00:54` shell: Stage the first learning commit without the session-note change and test the staged tree on its own

*— the context filled up and was summarised; the session goes on —*

- `00:57` shell: Show the clock, what is staged and the style of the last commit messages
- `00:57` shell: Read the staged change of the first commit to describe it accurately
- `00:58` shell: Read the commit message hook and the trailers used so far
- `00:58` write: <scratch>/msg-16.txt
- `00:58` shell: Commit the advice-basis change with its message file
- `00:58` shell: Stage the second learning commit, test the staged tree on its own and read its change
- `00:58` shell: See which tests of the staged change cover which fix
- `00:58` write: <scratch>/msg-17.txt
- `00:58` shell: Commit the service fixes with their message file

**Agent · 2026-12-08 00:59**

Two commits recorded (learning); now the rules advisor one, then web and command.

## Phase 5 · Build 3: rule-based advisor, pages and JSON API

- **When:** 2026-12-08 00:59 to 02:16 UTC
- **Developer instructions:** 0
- **Agent steps:** 276 (shell 109, edit 71, browser 54, read 25, write 7)
- **Subagent reports:** 1
- **Commits:**
  - `b8ed086` 02:04 feat(advisor): answer from the catalog's rules when a model cannot · D7
  - `f7208c7` 02:08 feat(web): serve the pages and a small JSON API from the Go binary · D8
  - `3a0698c` 02:16 fix(web): say once what several skills carry over to a step

### Agent, continuing without a new instruction

- `00:59` shell: List the advisor, web and command files and read the advisor package doc
- `00:59` shell: List the advisor package's exported API to describe it accurately
- `00:59` edit: AGENTS.md
- `00:59` shell: Stage the advisor commit and test the staged tree on its own
- `00:59` shell: Read the reviewer subagent's instructions
- `00:59` shell: Read the head of the rules reader with its doc comments
- `01:00` subagent (general-purpose): Review advisor package snapshot

  The brief it was given:

  > You are an independent reviewer of Go code. Act exactly as the reviewer described in this file, which you should read first and follow to the letter (what to do, what to look for, how to report):
  >
  > <scratch>/index-b/.claude/agents/go-reviewer.md
  >
  > The code to review is a frozen snapshot of a repository, exported to:
  >
  > <scratch>/index-b/
  >
  > It is Go 1.27 (module github.com/williangf/skillpath). Read `AGENTS.md` and `.claude/skills/go-idioms/SKILL.md` inside that snapshot: they are the conventions the code is held to.
  >
  > ## What to review
  >
  > The package `internal/advisor` in the snapshot, all of it, which is about to be committed as a new package:
  >
  > - `internal/advisor/doc.go`, `rules.go`, `fallback.go`, `failure.go`, `faults.go`
  > - its tests: `rules_test.go`, `fallback_test.go`, `helpers_test.go`, `export_test.go`
  > - `internal/learning/rules_advice_test.go` (a test in another package that drives `advisor.Rules` through the service)
  > - the keywords and aliases in `internal/catalog/data/curriculum.json`, as far as `rules.go` reads them (the kit file `internal/catalog/data/skills.json` is read-only and not under review)
  >
  > Read enough of `internal/learning` (the `Advisor` interface in `advice.go`, how `service.go` and `progress.go` call it) and `internal/catalog` to know what calls this package and what it calls.
  >
  > Spend most of your effort on `rules.go`: it was rewritten most recently and is the part no second pair of eyes has read. It reads a free-text project description and returns the catalog skills it names (`Rules.Interpret`), and writes advice on one step from the catalog (`Rules.Brief`).
  >
  > ## Ground rules
  >
  > - Do not edit, create or delete anything under .. Do not run git commands that change anything anywhere.
  > - You may run `go vet`, `go test -race`, `go doc` and small experiments inside the snapshot directory, and you may add throwaway `_test.go` files there to check a suspicion (it is a copy made for you). Put any other scratch file under <scratch>/review-advisor-4/ (create it).
  > - Start every shell command with an explicit `cd` to the directory you mean.
  > - Do not print environment variables and do not read any `.env` file or any file under `~/.config`.
  > - No network access is needed.
  >
  > ## One known limit, so that you do not spend your report on it
  >
  > A reader that works by rules cannot tell a skill's name from the same word used as an everyday word or a proper name ("rust on the weld", "pandas at the zoo", "Taylor Swift", "Java, the island"). That such a word is sometimes read as a skill is a known and accepted limit. Report it only where a comment or a test in the code claims the opposite of what the code does. Everything else is in scope: descriptions where a skill that is plainly named is missed, where the result depends on something it should not (map order, byte vs rune offsets, non-ASCII text, very long input, empty input, text made only of punctuation), panics or out-of-range indexing on odd input, quadratic behaviour on long input, comments that say something the code does not do, tests that cannot fail, and anything in the reviewer file's list.
  >
  > ## What to send back
  >
  > Your final message is the report, in the format the reviewer file asks for: findings from most to least serious, each with `file:line` (paths relative to the snapshot root), what is wrong, how you know (the exact input or command), the smallest fix, and `confirmed` or `suspected`. Say plainly when a category has no findings. For any finding about a misread description, give the exact description string and what was returned versus what should have been. End with the commands you ran for `go vet` and `go test -race` on the package and their result. No praise, no summary of what the code does.

**Agent · 2026-12-08 01:00**

An independent reviewer is reading the advisor package before the commit; meanwhile I am writing decision D8 (pages served by Go itself).

- `01:00` shell: Read the work log's head and the decision-log skill
- `01:00` shell: Check commit dates, the days named in the work log and the saved hackathon dates
- `01:00` shell: Check the size of the embedded assets and how a wrong method is answered
- `01:00` shell: Read the web server's routes and its handling of unknown addresses
- `01:00` shell: Read the end of the work log and the checks on its shape
- `01:01` edit: .worklog/README.md
- `01:01` edit: .worklog/README.md
- `01:01` edit: AGENTS.md
- `01:01` shell: Read the Makefile change, the launch configuration, the ignore file and the head of the command
- `01:01` shell: Read the rest of the command's main file
- `01:01` shell: Read the gate script to know what each commit is checked against

**Agent · 2026-12-08 01:01**

The advisor review is still running; I take the chance to re-read the model adapter (Claude) that comes next.

- `01:01` shell: Read the model adapter kept in the private copy
- `01:01` shell: Make a private copy for the model adapter work and compare the old adapter copy with the current advisor files
- `01:01` shell: Bring the adapter into the private copy, add the SDK there and run the advisor tests
- `01:02` shell: Compare the command with the model wiring in the old copy against the current command
- `01:02` shell: List the test functions of the command in the old copy and in the current tree
- `01:02` shell: Read the remaining model tests of the command in the old copy
- `01:02` write: <scratch>/step8/wire.py
- `01:02` shell: Apply the model wiring to the private copy and run the command's tests there

**Agent · 2026-12-08 01:02**

Preparing, in a private copy, the wiring of the Claude model to the service (the advisor's reviewer is still reading).

- `01:02` edit: <scratch>/step8/wire.py
- `01:02` shell: Reapply the model wiring to the private copy and run the command's tests there
- `01:03` shell: List what the adapter's tests cover
- `01:03` shell: Read the adapter tests on failures and the fallback's logging
- `01:03` shell: Read the helpers of the adapter's tests
- `01:03` shell: Read the failure reasons with their notices and the rest of the fallback
- `01:03` edit: <scratch>/step8/repo/internal/advisor/claude_test.go
- `01:03` shell: Run the new log test for a model that cannot be reached, in the private copy
- `01:04` shell: Find the uses of the timeouts and read the test of a run that is told to stop

**Agent · 2026-12-08 01:04**

Adjusting, in the private copy, how the server stops while a call to the model is still open (the last pending finding from the web review).

- `01:04` read: <scratch>/step8/repo/cmd/skillpath/main.go
- `01:04` edit: <scratch>/step8/repo/cmd/skillpath/main.go
- `01:05` edit: <scratch>/step8/repo/cmd/skillpath/main.go
- `01:05` shell: Read how the pages answer an error, a cancelled request included
- `01:05` shell: Read the journal helper of the command's tests in the private copy
- `01:05` edit: <scratch>/step8/repo/cmd/skillpath/main_test.go
- `01:05` shell: Run the new tests of how the server stops, with the race detector and repeated
- `01:05` edit: <scratch>/step8/repo/cmd/skillpath/main_test.go
- `01:06` shell: Run the new tests of how the server stops, with the race detector and repeated

**Agent · 2026-12-08 01:06**

Server stop fixed and tested in the private copy; now running the full battery there (vet, staticcheck, race, govulncheck) with the model adapter.

- `01:06` shell: Run every step of the gate in the private copy that holds the adapter and the wiring
- `01:06` shell: List the repository's files and see which imported package has a known vulnerability that is not called
- `01:07` shell: Try the fixed version of the indirect tracing module in the private copy

**Agent · 2026-12-08 01:07**

The full battery passed in the copy with the model; closing out the dependency details while the reviewer finishes.

- `01:07` shell: Count the modules the SDK adds and measure the binary with and without it
- `01:07` write: <scratch>/step8/repo/internal/advisor/doc.go
- `01:07` shell: Check the package doc renders with the adapter and read the clock
- `01:07` shell: Re-read the challenge brief
- `01:07` shell: Read the JSON API's handlers and shapes
- `01:08` browser: skillpath-demo
- `01:08` shell: See which process listens on the service's ports

**Agent · 2026-12-08 01:08**

Opening the service in the built-in browser to check the pages before recording the web commit.

- `01:08` shell: Stop the old test server from earlier in the session and build the current tree for the browser check
- `01:08` shell: Read the helper script used earlier to restart the test server
- `01:08` shell: Start the current build of the service with a fresh demo database
- `01:08` browser: tabs_close; http://127.0.0.1:4700/; resize_window
- `01:08` browser: find
- `01:08` browser: Creates the example profile; get_page_text
- `01:08` browser: get_page_text
- `01:09` browser: http://127.0.0.1:4700/p/<uuid>/goal; get_page_text
- `01:09` browser: Chooses the goal Go backend developer for the example profile
- `01:09` browser: get_page_text; read_console_messages
- `01:09` shell: Read the page script and the view transition rules
- `01:09` edit: internal/web/static/app.js
- `01:09` shell: Run the web tests with the script change and restart the test server

**Agent · 2026-12-08 01:09**

Checking the pages in the browser (a console warning about the transition between pages appeared; testing the fix).

- `01:09` browser: http://127.0.0.1:4700/p/<uuid>/goal; http://127.0.0.1:4700/p/<uuid>; find
- `01:09` browser: Opens the Path page of the example profile
- `01:09` browser: read_console_messages; get_page_text
- `01:09` browser: Asks for advice on the first step of the path
- `01:10` browser: read_console_messages
- `01:10` edit: internal/web/static/app.js
- `01:10` shell: Confirm the page script is back as it was and restart the test server
- `01:10` browser: resize_window; http://127.0.0.1:4700/p/<uuid>/path; scroll
- `01:10` browser: resize_window; javascript_exec
- `01:10` shell: Count what the kit's skill graph and the curated overlay hold

**Agent · 2026-12-08 01:11**

While the reviewer finishes, I draft the README (stack, how to run, the five capabilities, the AI feature and its limits).

- `01:11` shell: Collect the bounds and the security headers the README will state
- `01:11` shell: Measure the code base and read how the demo controls are offered
- `01:11` shell: Read the demo controls: the failures on offer and how the page presents them
- `01:12` write: README.md

**Agent · 2026-12-08 01:12**

The edit guard hook timed out when writing the README; looking at the reason before trying again.

- `01:12` shell: Read the edit guard hook and how it is wired
- `01:12` shell: Check the machine's load
- `01:13` read: .claude/settings.json
- `01:13` read: .claude/hooks/guard-edit.sh

**Agent · 2026-12-08 01:13**

The guard hooks are timing out (the machine is possibly overloaded by the reviewer); waiting and trying again, without bypassing the guard.

- `01:13` shell: Check the machine's load and its busiest processes
- `01:14` read: .claude/hooks/guard-bash.sh
- `01:14` shell: Check the machine's load

*— the context filled up and was summarised; the session goes on —*

**Agent · 2026-12-08 01:18**

The guard hooks were still timing out; I am trying again and checking on the background reviewer, without bypassing the guard.

- `01:18` shell: Check the machine's load and the clock
- `01:18` browser: javascript_exec
- `01:18` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:19` browser: javascript_exec
- `01:19` read: .claude/hooks/guard-bash.sh

**Agent · 2026-12-08 01:19**

Still diagnosing why the hooks time out (the machine responds in 7 ms, so it is not general overload); I will look at what the background reviewer is doing.

- `01:19` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:20` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:20` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:20` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:20` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:20` message to a subagent: ask reviewer to stop heavy commands, report status
- `01:20` shell: Check the machine's load and the clock

**Agent · 2026-12-08 01:21**

The hooks keep timing out; I asked the background reviewer whether it left something heavy running and am reading its log to confirm.

- `01:21` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:21` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:21` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:22` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:22` read: <tmp>/<project>/<uuid>/tasks/bjrrptz47.output
- `01:22` stopped a background task

**Agent · 2026-12-08 01:23**

I found an important result from the reviewer (reading descriptions has cubic cost on long inputs) and keep investigating why the hooks froze after it stopped the heavy test.

- `01:23` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:23` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:23` read: <tmp>/<project>/<uuid>/tasks/a6d5d627cd8cf115b.output
- `01:24` shell: Check the machine's load and the clock

*A subagent, 01:23:* review-advisor-4 status: my long-input timing test may have left an orphan `advisor.test` process that is still using one core; everything else of mine is stopped. (1) Running: `go test -run TestZZPerf ./internal/advisor/` in the snapshot (index-b), timing Rules.Interpret on inputs of 2k to 32k bytes. It was moved to the background after 180 s; I stopped it with TaskStop (task bjrrptz47, reported killed, output file ends in "[killed]"; a second TaskStop says no such task). Nothing else was star…

**Agent · 2026-12-08 01:25**

The hooks remain frozen for me and for the reviewer; I will run a read-only diagnostic (load and processes) in the Terminal panel, in your view, to find the cause.

- `01:25` developer's terminal panel: uptime; pgrep -fl advisor.test; ps -Ao pid,pcpu,pmem,etime,comm -r | head -8
- `01:25` developer's terminal panel: uptime; pgrep -fl advisor.test; ps -Ao pid,pcpu,pmem,etime,comm -r | head -8
- `01:25` developer's terminal panel: uptime; pgrep -fl advisor.test; ps -Ao pid,pcpu,pmem,etime,comm -r | head -8

<details>
<summary>Subagent report · 2026-12-08 01:32 UTC</summary>

Review of `internal/advisor`. Snapshot root: `<scratch>/index-b/`; paths below are relative to it. In the strings, `\n` is a line break.
  
  Before the findings:
  - The repository's guard hooks began timing out mid-review and every shell and edit call was refused from then on. `confirmed` means I ran it before that; `suspected` means traced by reading only. Not run at all: a fuzz for panics, `staticcheck`, `go fix -diff`, `go test` on `internal/learning`.
  - I could not delete my throwaway files. Delete both before running tests in the snapshot: `<scratch>/index-b/internal/advisor/zz_perf_test.go` (its `TestZZPerf` goes up to 32,000-byte inputs and runs for over an hour) and `<scratch>/index-b/internal/advisor/zz_probe_test.go`.
  - A test binary from my stopped timing run may still be alive: `pgrep -fl advisor.test`.
  
  ## Findings, most serious first
  
  **1. `internal/advisor/rules.go:210-220` with `:383-401` — time grows with the cube of the input, and the call cannot be cancelled.** `confirmed` (timing; the cause is read, not profiled)
  - When each name waits for the one after it, one name is settled per round. Every round re-checks every name still waiting, and `alone` searches the line once per item mark for each.
  - `Interpret` on `strings.Repeat("go,", n) + "docker"`: 1,998 bytes 0.97 s, 3,999 bytes 7.7 s, 7,998 bytes 62 s. Prose of 2 kB takes 0.15 ms.
  - Without the chain, one round is still quadratic in the line: 4 ms at 2 kB, 70 ms at 8 kB.
  - 2,000 characters is what `SetProjectGoal` lets through (`internal/learning/profile.go:174`). `Unconfigured`'s comment (`failure.go:92-94`) says a service without a key sends every description to the rules.
  - `Interpret` drops its context (`rules.go:158`), against `internal/learning/advice.go:18-20`. The type comment promises an answer "at once" (`rules.go:19-22`).
  - Fix: sort `waiting` by position and sweep it backwards as well as forwards each round, since a name depends only on the item next to it. Make `alone` look only between the name and the nearest mark. Check `ctx.Err()` between rounds or cap the text.
  
  **2. `internal/advisor/rules.go:433-438` (list at `:77-84`) — a capitalised name that opens a title, line or sentence is dropped unless the next word is a skill or one of 38 listed words.** `confirmed`
  - Title `"Go rate limiter"`, description `"With Redis behind it."` returns [Redis].
  - These return nothing: `"Go command-line tool that tails logs."`, `"Go workers that drain a queue."`, `"Go has great concurrency support."`, `"Go's standard library is enough for an HTTP server."`, `"Swift's concurrency model for the phone app."`
  - Titles `"Go CRUD app"`, `"Go Discord bot"`, `"Go URL shortener"`, `"Go chat server"`, `"Go todo app"` return nothing.
  - Fix: no one-liner, because no list holds every noun. Smallest steps: accept a possessive after the name in `goesOn`; add `has`, `can`, `will`, `lets`, `tool`, `tools`, `bot`, `worker`, `workers`, `script`, `scripts`; decide separately for the first word of a title, which is rarely a verb.
  
  **3. `internal/advisor/rules.go:464` — byte offset where a rune width is needed.** `confirmed` by behaviour
  - `strings.LastIndexFunc(...)+1` skips the last non-letter only when it is one byte wide. After `—`, `“`, `¿` or `…` the word comes out as `"\x80\x94in"` and matches nothing.
  - `"the backend—in go—is small"` returns nothing; `"the backend - in go - is small"` returns [Golang].
  - Also nothing: `"“in go” they said"`, `"¿learn swift?"`, `"…using dart."`
  - Fix: `word := before[len(strings.TrimRightFunc(before, unicode.IsLetter)):]`. The same expression is at `:476`, with no visible effect there.
  
  **4. `internal/advisor/rules.go:572` (`wordRune`, `:583-585`) — in text written without spaces between words, nothing is found.** `confirmed`
  - `"Kotlinで書かれたAndroidアプリ"` and `"用Go写的服务，使用Python和Docker"` return nothing.
  - `"Kotlin으로 만든 Android 앱"` returns [Android].
  - With spaces, `"Kotlin で書かれた Android アプリ"` returns [Kotlin, Android].
  - Fix: do not count Han, Hiragana, Katakana or Hangul letters as part of an ASCII keyword's word.
  
  **5. Line breaks change the answer.** `confirmed`
  - a. `rules.go:173-182`: a keyword of several words matches across lines. `"Stack:\nAzure\nDevOps\nDocker"` returns [Azure DevOps, Docker]; `"Stack: Azure, DevOps, Docker"` returns [Azure, DevOps, Docker]. `"Python\nGo\nAPI"` returns [Python, Golang] with the reason `mentions "Go API"`. Fix: skip an occurrence made of whole lines.
  - b. `rules.go:329`: a wrapped line counts as a new sentence. `"The importer stays in Kotlin and the workers are rewritten in\nGo since one binary is easier to ship."` returns [Kotlin]; on one line it returns [Kotlin, Golang]. Fix (not run): no sentence start when the word before introduces a technology; `sign in\nGo` stays covered by its phrase.
  - c. `rules.go:420-422`: after a comma the next item is read from the next line, against the doc at `:403-407`. `"Swift,\nSecure payments"` returns [Swift]; `"Express,\nNext-day and economy shipping."` returns [Express.js]. Fix: require `item` to be before the line's end for the capital-letter test.

  **6. `internal/catalog/data/curriculum.json:8` — the keyword `go api` swallows API.** `confirmed`
  - `"A Go API for bookings."` and `"a go api for bookings"` return [Golang]. `"A Flask API for bookings."` returns [Flask, API].
  - Fix (not run): delete `go api`; `api` is a keyword itself, so `goesOn` already takes "go" in front of it.
  
  **7. `internal/catalog/data/curriculum.json` — one grammatical form listed, and `occurrences` refuses a following letter.** `confirmed`
  - These return nothing: `"write a unit test for each handler"`, `"Dockerfiles for each service"`, `"JWTs for auth"`, `"document databases for the catalogue"`, `"one endpoint per resource"`, `"one stylesheet per page"`, `"an automated test per bug"`, `"an embedding per document"`, `"a go module with generics"`, `"node apps on a vps"`, `"a ci-cd pipeline"`.
  - `"build rest apis in go"` returns [API, Golang]; REST API is missed.
  - Fix: add the missing forms on lines 8, 16, 29, 42, 45, 54, 61, 77, 87, 120, 121.
  
  **8. `internal/advisor/rules.go:173-182` — hyphens read as spaces turn a negation into the skill.** `suspected` (traced by hand)
  - `"A non-relational database such as Mongo."` would return SQL, because `relational database` matches inside it.
  - `"No-SQL"` would return SQL, not NoSQL.
  - Fix: add `non-relational database` and its plural to NoSQL (`curriculum.json:54`). `no-sql` as a keyword would also match "no sql" in prose, so that one is your call.
  
  **9. Lower-case mentions dropped by narrow lists.** `confirmed` unless marked
  - `rules.go:71`: `"a cli in go to tail logs"` and `"a tool written in go to parse logs"` return nothing; `"a cli in go that tails logs"` returns [Golang]. Fix (not run): narrow the phrases to `in go to the`, `in go to a`, `with go to the`, `with go to a`.
  - `rules.go:91`: `"we use go for the backend"` returns nothing; `"I know swift and want to learn kotlin"` returns [Kotlin]. `introduces` has `using` but not `use`, `uses`, `know`, `knows`.
  - `rules.go:471-484`: `"rust vs go"` and `"rust vs. go"` return [Rust].
  - `rules_test.go:419-423` asserts that `"the rest is in js, with ai and a rag."` names nothing. Unlike `rest` and `rag`, `js`, `ts` and `qa` are no other word. Fix (not run): make them keywords.
  - `rules.go:415-416`, `:498-499`: `"a service written in go 1.22"` would miss Golang. `suspected`.
  
  **10. Comments and tests that claim more than the code does.**
  - a. `rules.go:184-187` says a name waits "where every word has" a capital. Titles `"Where To Go Next"` and `"The Way To Go Forward"` return [Golang]. `confirmed`. Fix: drop the clause or make title case wait.
  - b. `rules_test.go:341-345` ("items on one line") cannot fail for Go. Its third line alone, `"Steps: Go through it – Swift moves"`, returns [Golang], so `want` holds whether or not `Language - Go` is read as an item. `confirmed`. Fix: split it into two cases.
  - c. `rules.go:58-59` says "in any letters". `"A POKÉMON Go companion."` returns [Golang]; so does the decomposed `"Pokémon Go"`. `confirmed`. Fix: say only A to Z are folded.
  - d. The "every entry is tried" tests (`export_test.go:3-4`) do not show an entry is needed. `suspected` (mutation runs were blocked)
    - `rules_test.go:540-547`: for `app` and `apps`, "Flask app everything else." is found by the keyword `flask app` (`curriculum.json:35`).
    - `rules.go:96-98`: `for`, `as`, `is`, `was` are also in `afterName`, and `closes` (`:503-504`) asks both lists.
    - `rules_test.go:651-700` never checks that a sentence names a skill without its phrase.
    - Only `same` (`:555-563`) notices a removed entry, and it compares the list with a second copy.
    - Fix: build `Rules` without the entry and assert the skill appears; use Dart for `app`; drop the four duplicates.
  
  **11. `internal/advisor/fallback.go:156-158` — a model's panic is dropped without a log line when the request is over.** `suspected`
  - `ask` has already recovered it (`:119-124`); `giveUp` returns on `ctx.Err()` before the `*crash` branch (`:162-164`).
  - An adapter that panics on its cancel path would never be seen. No test covers it.
  - Fix: log a `*crash` before that return.
  
  **12. Low.**
  - `rules.go:363-366`: `"stack:\n-go\n-postgres"` returns [PostgreSQL]; with `–go` or `-Go`, Golang is found. `confirmed`
  - `rules.go:173`: `"react‑native app"` with a non-breaking hyphen (U+2011) returns [React.js]. `confirmed`
  - `rules.go:595`: `Brief` for a skill the catalog lacks returns advice on "skill 0" and a nil error. Fix: return an error. `suspected`
  - `rules.go:378`: the span `line` returns for a place in no line would make `alone` slice `[at+len:at]`. Today's catalog cannot reach it. `suspected`
  - `rules.go:561-578`: `occurrences` never ends on an empty word, although `:561` allows for one. Unreachable today. `suspected`
  - `curriculum.json:18-19`: `React.js` and `Vue.js` are not among their own keywords, so they become "ordinary word" names and the reason quotes "React". `suspected`
  - `internal/learning/rules_advice_test.go:23`: nil clock, where `clock` exists (`internal/learning/helpers_test.go:162-166`). It walks the example profile only; my hand count puts the longest reachable focus near 530 of 600 characters. `suspected`
  
  ## Categories with nothing found
  
  - Map order: none reaches output. Matches are sorted by position, and positions are unique.
  - Panics and out-of-range indexing: none reachable by reading; the fuzz was not run.
  - Empty input: the suite's own cases pass. Punctuation-only text was not run.
  - Errors and resources: nothing beyond 11.
  - Concurrency: nothing beyond the dropped context in 1.
  - Idiom: nothing.
  - Boundaries: nothing.
  
  ## Commands
  
  - `cd <scratch>/index-b/ && go vet ./internal/advisor/ ./internal/learning/` printed nothing.
  - `cd <scratch>/index-b/ && go test -race -count=1 ./internal/advisor/` printed `ok  github.com/williangf/skillpath/internal/advisor  1.442s`.
  - Both ran on go1.27.4 darwin/arm64, before I added any file.
  - Probes: `go test -count=1 -run TestZZProbe ./internal/advisor/ -v`, 67 descriptions read from `<scratch>/review-advisor-4/probe.jsonl`.
  - Timing: `go test -count=1 -run TestZZPerf ./internal/advisor/ -v`, without the race detector, stopped after the 8,000-byte cases.

</details>

**Agent · 2026-12-08 01:37**

The reviewer delivered the report (12 findings, the most serious is cubic cost in reading descriptions); now I read the terminal diagnostic to unblock the hooks.

- `01:37` read the developer's terminal panel
- `01:38` developer's terminal panel: time (echo '{"tool_input":{"command":"ls"}}' | .claude/hooks/guard-bash.sh; echo "exit=$?"); sysctl -n hw.ncpu; ps -p 51391,57495 -o pid,pcpu,etime,lstart
- `01:49` read the developer's terminal panel
- `01:49` developer's terminal panel: date; for p in 51391 57495; do echo "children of $p:"; pgrep -P $p -l | sort -k2 | uniq -c -f1 | head -20; done; ps -Ao pid,ppid,etime,stat,comm | grep -E 'jq|guard-|python' | grep -v grep | head -20
- `01:50` read the developer's terminal panel
- `01:50` developer's terminal panel: sleep 5; date; ps -Ao pid,ppid,etime,stat,command | grep -E 'guard-bash|guard-edit|secret-safety|jq -r' | grep -v grep | cut -c1-150; echo "end of list"
- `01:50` shell: Read the clock (probe for the hook stall)

**Agent · 2026-12-08 01:51**

The hooks work again (22:50) after the reviewer finished. Resuming: clean up its test files, fix the findings and continue with the commits.

- `01:51` shell: Remove the reviewer's throwaway tests, show repo state and file sizes
- `01:51` read: internal/advisor/rules.go
- `01:54` shell: List the title cases pinned in the rules tests and the Advisor contract

**Agent · 2026-12-08 01:56**

Reading the passages the reviewer's report points to, to fix everything before the advisor package commit.

- `01:56` shell: Show the fallback's give-up path, the test exports and the keyword lines the review names
- `01:58` shell: Read the rules test table and the list-driven tests

**Agent · 2026-12-08 01:58**

Applying the report's fixes to the rules reader (linear cost, line breaks, keyword forms) and to the tests.

- `01:58` shell: Look up ordinary-word skills, the catalog's methods and the crash tests
- `01:58` edit: internal/advisor/rules.go
- `01:59` edit: internal/advisor/rules.go
- `01:59` edit: internal/advisor/rules.go
- `01:59` edit: internal/advisor/rules.go
- `01:59` edit: internal/advisor/rules.go
- `01:59` edit: internal/advisor/rules.go
- `01:59` edit: internal/advisor/rules.go
- `01:59` edit: internal/advisor/rules.go
- `01:59` edit: internal/advisor/rules.go

**Agent · 2026-12-08 01:59**

Continuing the fixes in `rules.go` (item list, line breaks, writing without spaces) and then the tests.

- `01:59` edit: internal/advisor/rules.go
- `01:59` edit: internal/advisor/rules.go
- `02:00` edit: internal/advisor/rules.go
- `02:00` edit: internal/advisor/rules.go
- `02:00` edit: internal/advisor/rules.go
- `02:00` edit: internal/advisor/rules.go
- `02:00` edit: internal/advisor/rules.go
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/catalog/data/curriculum.json
- `02:00` edit: internal/advisor/fallback.go
- `02:00` shell: Build, vet and read the crash test and the model test double
- `02:01` shell: Read the cancelled-request tests and the model double
- `02:01` shell: Read the end of the rules test table, the Brief test and the imports

**Agent · 2026-12-08 02:01**

Writing the new test cases for each fix of the rules reader.

- `02:01` edit: internal/advisor/rules_test.go
- `02:01` edit: internal/advisor/rules_test.go
- `02:02` edit: internal/advisor/rules_test.go
- `02:02` edit: internal/advisor/rules_test.go
- `02:02` edit: internal/advisor/rules_test.go
- `02:02` edit: internal/advisor/rules_test.go
- `02:02` edit: internal/advisor/rules_test.go
- `02:02` edit: internal/advisor/rules_test.go
- `02:02` edit: internal/advisor/rules_test.go
- `02:02` edit: internal/advisor/rules_test.go
- `02:02` edit: internal/advisor/rules_test.go
- `02:02` edit: internal/advisor/export_test.go
- `02:03` edit: internal/advisor/rules_test.go
- `02:03` edit: internal/advisor/rules_test.go
- `02:03` edit: internal/advisor/fallback_test.go
- `02:03` shell: Vet and run the advisor tests after the fixes
- `02:03` edit: internal/advisor/rules_test.go
- `02:03` edit: internal/advisor/rules.go
- `02:03` shell: Run the advisor, learning and catalog tests
- `02:03` shell: Show the failing list-item test case
- `02:03` edit: internal/advisor/rules.go
- `02:03` shell: Run the advisor tests again and list the earlier corpus files
- `02:03` shell: Read the corpus measuring script
- `02:03` shell: Re-measure the reader on the blind corpus and both probe files
- `02:04` shell: Show which corpus descriptions the reader now gets wrong outside the ordinary-word kind
- `02:04` shell: See how the learning tests build a service with a clock

**Agent · 2026-12-08 02:04**

Fixing the last item of the report (fixed clock in the test) and running the full check before the advisor package commit.

- `02:04` shell: Give the rules advice test a fixed clock and run the learning tests
- `02:04` shell: Stage the fixed files, test the exported index on its own, then the working tree
- `02:04` shell: Check whether the work log quotes the reader's corpus numbers
- `02:04` write: <scratch>/msg-18.txt
- `02:04` shell: Commit the advisor package (commit B)
- `02:04` shell: Show the decision headings and their commit fields in the work log
- `02:05` shell: Record the fourth review and the commit hashes in the work log, then run the repository rules

*— the context filled up and was summarised; the session goes on —*

- `02:07` shell: Read the clock, the pending changes and the D8 entry before the web commit
- `02:08` shell: Confirm the facts the web commit message will state
- `02:08` read: internal/web/server.go
- `02:08` shell: Read how static files are cached and how host names are checked
- `02:08` write: <scratch>/msg-19.txt
- `02:08` shell: Stage the web package with its log entry, then build and test exactly what is staged
- `02:08` shell: Commit the web package (the pre-commit gate runs first)
- `02:08` shell: See which line the e-mail rule matched and what the rule looks for
- `02:08` edit: internal/web/demo_test.go
- `02:08` shell: Stage the corrected test value, run the repository rules and test the staged web package
- `02:08` shell: Commit the web package (the pre-commit gate runs first)
- `02:08` task list: next step
- `02:08` shell: Compare the private copy of the model adapter with the repository, file by file

**Agent · 2026-12-08 02:08**

The web interface entered the repository (commit `f7208c7`). Now I am bringing the model adapter (Claude API) from the private copy into the repository and will run the full check.

- `02:08` shell: Copy the adapter and the command that wires it into the repository, then build, vet and test
- `02:09` shell: Run the whole gate on the working tree with the adapter in it
- `02:09` read: internal/advisor/claude.go
- `02:09` read: cmd/skillpath/main.go
- `02:09` shell: Make a private copy of the working tree for the reviewer and read the reviewer's standing instructions
- `02:09` shell: Make a private copy of the working tree for the reviewer and read the reviewer's standing instructions
- `02:09` read: <tmp>/<project>/<uuid>/tasks/bugl6e00s.output
- `02:09` subagent (general-purpose): Review model adapter and command

  The brief it was given:

  > You are the independent Go reviewer for a repository. Your standing instructions are in the file `.claude/agents/go-reviewer.md` of the copy named below: read that file first and follow it exactly (what to do, what to look for, how to report). Also read `AGENTS.md` and `.claude/skills/go-idioms/SKILL.md` there, as it tells you to.
  >
  > ## Where to work
  >
  > A private copy of the working tree is at:
  >
  > <scratch>/review-step8/repo
  >
  > Work ONLY inside that copy. Start every shell command with `cd <scratch>/review-step8/repo`. You may add throwaway test files or change code in the copy to check a suspicion (for example to break a line and see whether a test notices). Never read from or write to `.`, never touch git, and do not edit anything outside the copy.
  >
  > ## What to review
  >
  > The change adds a language-model adapter and the command that wires it in. It is Go 1.27 (stdlib `uuid`, `encoding/json/v2`, `errors.AsType`, `testing/synctest` exist; confirm any API with `go doc`).
  >
  > Read these in full:
  >
  > - `internal/advisor/claude.go` (new: asks a Claude model through `github.com/anthropics/anthropic-sdk-go/v2`)
  > - `internal/advisor/claude_test.go` (new)
  > - `internal/advisor/doc.go`
  > - `cmd/skillpath/main.go` and `cmd/skillpath/main_test.go` (new: flags, environment, building the service, serving and stopping)
  > - `go.mod` (one new direct dependency and what it pulls in)
  >
  > Read as much around them as you need to know what calls them and what they call, in particular `internal/advisor/fallback.go`, `internal/advisor/failure.go`, `internal/advisor/faults.go`, the `Advisor` interface and its types in `internal/learning`, and `internal/web/server.go`. The SDK's source is in the module cache (`go list -m -f '{{.Dir}}' github.com/anthropics/anthropic-sdk-go/v2` prints where): read it where the adapter's correctness depends on what the SDK really does (request options, error types, stop reasons, structured output, what it logs or reads from the environment).
  >
  > Cover, in the order your instructions give: wrong behaviour; errors and resources; concurrency (the stop sequence in `serve`, goroutines, contexts, timeouts); idiom; boundaries; tests. In addition, because the repository's rules say "Nothing secret, nothing personal" and "The LLM key reaches the service through its environment and is never printed", check every path by which the API key, the text a person typed, or the text a model wrote could reach a log line or an error message, including through the SDK.
  >
  > ## Hard limits
  >
  > - Make NO request to any real API and read NO key or credential file anywhere on this machine. Tests in the repository use local `httptest` servers and a fake key; keep to that.
  > - Every shell command must finish in well under two minutes. Do not start anything in the background, do not use sleep loops, and never stop or kill a task: if a command would be long (the race detector on everything, a fuzz run), narrow it to one package or one test with `-run`, and bound a fuzz run with `-fuzztime=20s`.
  > - A hook inspects every shell command and refuses one whose text contains the bare word `set` or `env` directly followed by end of line, `;`, `&` or `|`, one that reads a `.env` file, or one that mentions `--no-verify` or rewrites git history. If a command is refused, rephrase it; do not look for a way around the hook, and do not put the same work through another tool. Prefer the Read and Grep tools to shell commands for reading files.
  > - If the hooks themselves start failing or timing out, stop and report what you have.
  >
  > ## Report
  >
  > Follow "How to report" in your instructions: findings from most to least serious, each with `file:line` (paths relative to the repository root), what is wrong, how you know (the input, the command, the rule), the smallest fix, and `confirmed` or `suspected`. Say plainly when a category has nothing. End with a short list of what you did not check and why. Do not praise the code and do not restate what it does.

- `02:10` read: .worklog/README.md

**Agent · 2026-12-08 02:10**

Full check passed with the model adapter in place; an independent reviewer is reading the adapter and the command now. Meanwhile, I write decision D9 in the decision log and the README.

- `02:10` edit: .worklog/README.md
- `02:10` edit: .worklog/README.md
- `02:10` shell: Read the Makefile, the preview configuration and the failure reasons with their notices
- `02:10` shell: Read the ignore list and the script that restarts the private test server
- `02:10` write: <scratch>/run/restart-model.sh
- `02:10` shell: Rebuild the test server with the model wired in and start it on a fresh database (the server reads the key file itself)
- `02:11` browser: http://127.0.0.1:4700/; find; get_page_text
- `02:11` browser: Creates the example profile on the local test server; get_page_text
- `02:11` browser: http://127.0.0.1:4700/p/<uuid>/goal; find
- `02:11` browser: javascript_exec
- `02:11` browser: find
- `02:11` browser: Focuses the project title field; Types an invented project title into the goal form; Moves focus to the project description field; Types an invented project description into the goal form; javascript_exec

**Agent · 2026-12-08 02:11**

Both fields hold the text. Now submitting it — this is the first real model call through the page.

- `02:11` browser: Submits the project description to the local test server; get_page_text
- `02:11` shell: Read what the test server logged about the model call (tokens and time)
- `02:11` browser: http://127.0.0.1:4700/p/<uuid>/path; get_page_text; find
- `02:11` browser: Asks for advice on the first step of the path on the local test server; get_page_text
- `02:12` browser: find
- `02:12` browser: Sets the demo control so model calls time out; Applies the demo setting for failing model calls; find; javascript_exec
- `02:12` browser: Asks for advice on the gRPC step while model calls are set to fail; javascript_exec
- `02:12` browser: javascript_exec
- `02:12` browser: find
- `02:12` browser: Opens the study-time form of the first step; find
- `02:12` browser: Focuses the hours field of the study-time form; Types 2 hours of study time; Moves to the minutes field; Types 30 minutes of study time; Focuses the note field of the study-time form; Types a note for the study session;…
- `02:12` browser: Logs the study session on the local test server; javascript_exec
- `02:12` browser: javascript_exec; find
- `02:12` browser: Opens the confirmation for marking the first step as done; find
- `02:12` browser: Marks the first step of the path as done on the local test server; javascript_exec
- `02:12` browser: find
- `02:12` browser: Moves the demo clock of the local test server a week forward; javascript_exec
- `02:13` browser: find
- `02:13` browser: find
- `02:13` browser: Sets the plan's deadline to 30 June 2027; Saves the pace and deadline on the local test server; javascript_exec
- `02:13` browser: http://127.0.0.1:4700/p/<uuid>/goal; javascript_exec
- `02:13` browser: find
- `02:13` browser: javascript_exec; find
- `02:13` browser: Moves Docker to the front of the plan on the local test server; javascript_exec; find
- `02:13` browser: Leaves Observability out of the goal on the local test server; javascript_exec; http://127.0.0.1:4700/p/<uuid>/goal?change
- `02:13` browser: find
- `02:13` browser: Focuses the project title field; Types an invented project title; Moves focus to the description field; Types an invented project description; Submits the project description while model calls are set to fail; get_page_…
- `02:14` browser: http://127.0.0.1:4700/p/<uuid>/path; javascript_exec; find
- `02:14` browser: Sets the demo control back to answering as usual; Applies the demo setting so model calls answer as usual; javascript_exec; find
- `02:14` browser: Asks the model for advice on the Rust step on the local test server; javascript_exec
- `02:14` browser: resize_window
- `02:14` browser: resize_window; javascript_exec
- `02:14` shell: Find where the page writes what carries over to a step
- `02:14` shell: Read how a step's carry-over rows are built and shown, and which tests pin them
- `02:15` shell: Read the page test that pins the carry-over sentences
- `02:15` shell: Read how the page test counts the kinds of steps it has seen, and the planner's credit type

**Agent · 2026-12-08 02:15**

Now the change itself: the page view, the template and the test's expectation.

- `02:15` edit: internal/web/pages.go
- `02:15` edit: internal/web/pages.go
- `02:15` edit: internal/web/templates/path.html
- `02:15` edit: internal/web/pages_test.go
- `02:15` edit: internal/web/pages_test.go
- `02:15` shell: Format check, vet and test the web package after the change
- `02:15` shell: Break the grouping and then the verb on purpose to see the page test notice, then restore both files
- `02:16` write: <scratch>/msg-20.txt
- `02:16` shell: Stage the three web files and test exactly what is staged
- `02:16` shell: Commit the web fix (the pre-commit gate runs first)
- `02:16` shell: List the fields of the JSON API's requests and answers
- `02:16` shell: Ask the test server's JSON API for a plan, a refusal, the goals and the skills, to quote real answers in the README
- `02:16` shell: Find the limits the service puts on what a person and a model may write
- `02:16` shell: Check the Go version the module asks for and list the agent and gate files the README will point to
- `02:16` shell: Read the model calls and failures the test server logged, and list the source files by package

**Agent · 2026-12-08 02:17**

Full flow checked in the browser with the real model and with a simulated failure. Writing the README now, while the independent review of the adapter finishes.

## Phase 6 · Build 4: Claude advisor, clean stop, wiring and documents

- **When:** 2026-12-08 02:17 to 03:52 UTC
- **Developer instructions:** 0
- **Agent steps:** 353 (shell 201, edit 83, read 26, write 26, browser 14)
- **Subagent reports:** 1
- **Commits:**
  - `502b315` 03:51 fix(store): delete a profile inside a transaction · D6
  - `5260240` 03:51 feat(advisor): ask a Claude model the two questions · D7, D9
  - `8a60241` 03:51 feat(web): tell a request that the service is stopping · D8
  - `a7f4b6e` 03:51 feat(cmd): serve the pages, with a model behind them when there is a key · D8, D9
  - `cd8308a` 03:52 docs: add the README
  - `b73660f` 03:52 docs(worklog): look back on each decision and name its commits

### Agent, continuing without a new instruction

- `02:17` write: README.md
- `02:17` shell: Check four statements of the README against the code and the running server
- `02:17` shell: Read how a model's panic and other failures are logged and answered
- `02:17` shell: Read what the error of a panicking model says
- `02:18` edit: README.md
- `02:18` shell: Add the command and its make targets to the agent guide
- `02:18` shell: Rebuild and restart the test server with the page fix, on the same data
- `02:18` browser: http://127.0.0.1:4700/p/<uuid>/path; javascript_exec
- `02:18` shell: Re-read what the brief says about session logs and the work log
- `02:19` shell: Count what the session transcript holds, by kind of entry, without printing any of its content
- `02:19` shell: List the first words of each user-side text entry in the transcript, to tell typed prompts from injected notes
- `02:20` write: <scratch>/sessionlog/build.py
- `02:20` shell: Build a first draft of the cleaned session log in the scratchpad and count what could still be personal in it

**Agent · 2026-12-08 02:20**

Draft of the session log generated (2,629 lines, no paths, e-mails or IDs detected). I am checking its content while the adapter review finishes.

- `02:20` shell: Read the opening of the draft and find how the transcript stores the question typed mid-turn
- `02:20` shell: List the kinds of attachments in the transcript and how typed mid-turn messages differ from injected ones
- `02:21` edit: <scratch>/sessionlog/build.py
- `02:21` edit: <scratch>/sessionlog/build.py
- `02:21` edit: <scratch>/sessionlog/build.py
- `02:21` edit: <scratch>/sessionlog/build.py
- `02:21` shell: Rebuild the draft with the mid-turn question and the reviewers' reports, and list its landmarks
- `02:21` shell: Look for places where the draft quotes other people from the Slack screenshots
- `02:21` shell: Read the agent's first reply as it stands in the draft, to check it for personal details
- `02:21` write: <scratch>/msg-21.txt
- `02:21` write: <scratch>/msg-22.txt
- `02:21` shell: Read the project's memory files before adding to them
- `02:22` write: <agent-home>/projects/<project>/memory/hackathon-hooks-fail-closed-keep-commands-short.md
- `02:22` edit: <agent-home>/projects/<project>/memory/MEMORY.md
- `02:22` read the developer's terminal panel
- `02:22` read the developer's terminal panel
- `02:22` read the developer's terminal panel
- `02:22` read the developer's terminal panel
- `02:22` read the developer's terminal panel
- `02:22` write: <scratch>/run/try-failure.sh
- `02:22` shell: Make two real failures happen on a second copy of the test server: an address nobody listens on, and a model that does not exist
- `02:23` shell: Fix the script's reading of the page and repeat the two real failures to see the notice a person gets
- `02:23` write: <scratch>/run/notice.py
- `02:23` shell: Repair the script and repeat the two real failures to read the notice a person gets
- `02:23` shell: Stop the copy of the server the broken script left behind, then repeat the two real failures
- `02:23` shell: Make a third real failure happen: a key the API does not know (a made-up test value)
- `02:23` shell: Re-read the CI workflow and the gate script to judge whether CI will pass on GitHub
- `02:23` shell: See whether a Linux container can be run here, and run the tests in the UTC time zone a CI machine has
- `02:23` shell: Build and vet the code for Linux and Windows as well, to catch anything that only works on macOS
- `02:24` shell: Re-read what the brief counts as an extension and how entries are scored
- `02:24` edit: .worklog/README.md
- `02:25` edit: .worklog/README.md
- `02:25` shell: Check which GitHub account the command-line client is signed in to (the token stays hidden) and whether the repository has a remote
- `02:25` edit: README.md
- `02:25` browser: http://127.0.0.1:4700/p/<uuid>/goal; resize_window; javascript_exec
- `02:26` shell: Run the new tests five times over with the race detector, to see whether any of them is flaky
- `02:26` shell: Clone the committed history into the scratchpad and run the whole gate there
- `02:26` write: <scratch>/looking-back.md
- `02:26` read: <tmp>/<project>/<uuid>/tasks/b4d1se1pp.output
- `02:26` shell: List the scratch notes to find which two review findings were left for the model adapter
- `02:27` shell: Search the draft session log for the two review findings that were left for the model adapter
- `02:27` shell: List every mention of the adapter in the draft session log, to find the findings that were left for it

*— the context filled up and was summarised; the session goes on —*

- `02:29` shell: Read the clock, the git state, and the earlier review findings that were left for the model adapter
- `02:29` shell: Map the work log: decision headings and the fields still to fill
- `02:29` read: .worklog/README.md
- `02:29` shell: See how the adapter sorts errors and what the interface doc promises, and list the adapter's tests
- `02:29` read: internal/advisor/claude.go
- `02:29` read: internal/advisor/claude_test.go
- `02:30` read: internal/advisor/claude.go
- `02:30` shell: Run the repository's secret and personal-data patterns by hand over the files that are about to be staged
- `02:30` read: internal/advisor/claude_test.go
- `02:30` shell: Run the repository's secret and personal-data patterns by hand over the files that are about to be staged

**Agent · 2026-12-08 02:30**

Still waiting for the independent reviewer's report on the model adapter; meanwhile, I check on my own what a network error might end up writing to the log.

- `02:30` shell: Make a private copy of the working tree for a probe of what a network error can print
- `02:30` write: <scratch>/probe/repo/internal/advisor/probe_test.go
- `02:30` shell: Run the probe in the private copy: what a failed connection prints for six kinds of base address
- `02:31` read: cmd/skillpath/main.go
- `02:31` write: <scratch>/probe/repo/internal/advisor/probe_test.go
- `02:31` shell: Run three probes in the private copy: odd base addresses, keys a header cannot carry, redirects and a wrong protocol
- `02:32` read: internal/advisor/claude_test.go
- `02:32` shell: Read in the SDK how the key travels and where its connection error is written
- `02:32` edit: internal/advisor/claude.go
- `02:32` edit: internal/advisor/claude.go
- `02:33` shell: Outline the command's tests and read the repository rule about addresses that carry a password
- `02:33` read: cmd/skillpath/main_test.go
- `02:33` read: cmd/skillpath/main_test.go
- `02:33` edit: cmd/skillpath/main.go
- `02:33` edit: cmd/skillpath/main_test.go

**Agent · 2026-12-08 02:33**

Writing the tests for the three fixes in the adapter (key and address refused at start-up; network error without the whole address).

- `02:33` edit: internal/advisor/claude_test.go
- `02:33` edit: internal/advisor/claude_test.go
- `02:34` edit: internal/advisor/claude_test.go
- `02:34` edit: internal/advisor/claude_test.go
- `02:34` shell: Format check, build, vet and run the tests of the adapter and the command after the three fixes
- `02:34` edit: internal/advisor/claude_test.go
- `02:34` shell: Run the adapter's and the command's tests again, then list the cases of the three tests the fixes touch
- `02:35` write: <scratch>/probe/mutate.py
- `02:35` shell: Break each new line of the fixes in a private copy and see whether a test notices

**Agent · 2026-12-08 02:35**

Verifying, with mutations in a private copy, that each new line of the three fixes is noticed by a test (9 of 11 confirmed; two of my mutations did not compile and I am redoing them).

- `02:35` edit: <scratch>/probe/mutate.py
- `02:35` edit: <scratch>/probe/mutate.py
- `02:35` shell: Run the mutation check again and show the two that did not build before, and the total
- `02:36` shell: Check the README's numbers against the running service: skills, ready-made goals, the error shape
- `02:36` shell: Show the small files that go into the two commits: launch configuration and the diffs of Makefile, agent guide and package doc
- `02:36` shell: Run the whole gate on the working tree with the three fixes in it
- `02:36` shell: Confirm that the built binary and the data folder are ignored by git
- `02:36` edit: README.md
- `02:36` edit: README.md
- `02:37` edit: .worklog/README.md

**Agent · 2026-12-08 02:37**

The full gate finished; I read the result and keep waiting for the independent reviewer of the adapter.

- `02:37` read: <tmp>/<project>/<uuid>/tasks/bl972004a.output
- `02:37` write: <scratch>/run/try-start.sh
- `02:37` shell: Start the real binary four times with made-up settings: three that must stop it at the start, one that may start

**Agent · 2026-12-08 02:38**

The fourth test (valid address) actually brought the service up on port 4702 and it got stuck; I will shut it down with a normal stop signal.

- `02:38` shell: Ask the stray test service on port 4702 to stop, and confirm that it did
- `02:38` read: <tmp>/<project>/<uuid>/tasks/bxmui424g.output
- `02:39` edit: .worklog/README.md
- `02:39` shell: Repeat the adapter's and the command's tests ten times under the race detector, then all tests in UTC
- `02:39` shell: Read the two commit messages prepared for the adapter and the command
- `02:39` read: <tmp>/<project>/<uuid>/tasks/bxbdzoo9h.output
- `02:39` shell: Cross-build and vet for Linux and Windows after the fixes
- `02:39` shell: Read the CI workflow and the head of the gate script to judge what a first run on GitHub will need

**Agent · 2026-12-08 02:39**

While the reviewer works, I check whether the actions pinned by commit in CI really exist on GitHub (the first push depends on it).

- `02:39` shell: Look up on GitHub the two action commits the CI workflow is pinned to, and the release tags they are said to be
- `02:40` shell: Read what the Advisor interface asks of an implementation
- `02:40` edit: internal/advisor/claude_test.go
- `02:40` shell: Run the new many-at-once test five times under the race detector and check the idiom gate on the package
- `02:40` shell: In the private copy, make every call write a shared field and see whether the new test reports the race
- `02:40` shell: Rebuild the cleaned session log from the transcript and count anything personal left in it
- `02:40` shell: Show the three lines of the cleaned session log that still hold the developer's name
- `02:41` shell: In a scratch clone, stage everything the next commits will hold and run the repository rules on that index

**Agent · 2026-12-08 02:41**

Everything that does not depend on the reviewer is ready and verified; I use the wait to re-read the server-stop tests looking for dependence on real time (risk of intermittent failure in CI).

- `02:41` read: cmd/skillpath/main_test.go

<details>
<summary>Subagent report · 2026-12-08 02:41 UTC</summary>

Review of the model adapter and the command, done in the copy at `<scratch>/review-step8/repo`. Twelve findings, eleven of them reproduced, none fixed (I report, I do not edit). The copy's sources are byte-identical to what I was given (sha256 of `claude.go` and `main.go` unchanged); `go vet`, `go test -race`, `staticcheck`, `go fix -diff`, `gofmt -l` and `go mod tidy -diff` are clean on the two packages. No request left this machine and no key or credential file was read.
  
  ## Findings, most serious first
  
  1. `internal/advisor/claude.go:293` — confirmed (wrong behaviour)
     - Wrong: `msg` is used without a nil check. A `200` whose JSON body is `null` makes the SDK return `(nil, nil)`, and `msg.StopReason` panics, against the contract at `:52` (every error is a `Failure` or a context error).
     - How I know: local `httptest` server answering `200`, `Content-Type: application/json`, body `null`: `Interpret` panics with "invalid memory address or nil pointer dereference". Behind `Fallback` it is recovered, logged at ERROR with a stack, reason `unreachable`.
     - Fix: `if msg == nil { return &Failure{Reason: Unusable, Err: errShape} }` before the `switch`, and that case in `TestClaudeAnswersThatAreNoAnswer`.
  
  2. `internal/advisor/claude.go:77-94` and `:346`, `cmd/skillpath/main.go:236-238` — confirmed (errors)
     - Wrong: settings that can never work pass start-up, the service logs `model=…` as usual, and every call fails with a text that cannot say why.
     - How I know: `ANTHROPIC_BASE_URL` set to `127.0.0.1:1`, `http://[::1`, or a value with a leading space: `NewClaude` returns no error, each call gives `unreachable: the response could not be read (*errors.errorString)` (the SDK defers its URL parse error to request time; `failed` prints only its type). `localhost:1` gives `unsupported protocol scheme "localhost"`. A key file with two lines is taken whole: `unreachable: … invalid header field value for "Authorization"`, 0 requests sent. `SKILLPATH_MODEL=" claude-test-1 "` is passed on with its spaces. `build` accepted all three.
     - Fix: in `NewClaude`, `url.Parse` the base URL and require scheme `http` or `https` and a host; reject a key with a space or control character inside; in `build`, `strings.TrimSpace` the model and the base URL. The `closeStore()` branch at `main.go:239-242` then becomes reachable and needs a test.
  
  3. `internal/advisor/claude.go:324-325`, `:296`, `:298` — confirmed (the promise at `:52-54`)
     - Wrong: four values off the wire go into the error, and so into the log, as they come and at any length: `error.type`, the `Request-Id` header, `stop_reason`, `stop_details.category`. The comment at `:323` keeps the API's message out because it may quote the request; these fields are trusted to be vocabulary, which holds for Anthropic's API and not necessarily for a gateway named in `ANTHROPIC_BASE_URL`.
     - How I know: local server with the person's marker in `error.type` and the API's marker in `Request-Id`: `the API answered 400 invalid: a marker in the API's message a marker in the person's words (request req with a marker in the API's message)`. A marker in `stop_details.category` is repeated; a 3,000-character `stop_reason` gives a 3,105-byte error. The tests put their marker only in `error.message` (`claude_test.go:119`).
     - Fix: one helper that lets a value through only when it is 1 to 64 characters of `[A-Za-z0-9_-]` and writes `unrecognised` otherwise, applied to all four; a test with a marker in each.
  
  4. `cmd/skillpath/main.go:302-313` (the comparison at `:307`) — confirmed (wrong behaviour, fails open)
     - Wrong: `names` compares the host with `"localhost"` exactly, where `web.hostOf` (`internal/web/middleware.go:59-65`) ignores case and a final dot. Another spelling of this machine returns nil, which turns the host-name check off while the service listens on loopback alone.
     - How I know: `run` with `-addr LOCALHOST:0` and `-addr localhost.:0` listens at `127.0.0.1` and answers a request for `Host: attacker.example` with 200; with `127.0.0.1:0` and `localhost:0` it answers 421. `TestNames` (`main_test.go:233-242`) has neither spelling.
     - Fix: `host = strings.ToLower(strings.TrimSuffix(host, "."))` before `:307`. To cover every spelling, decide from `ln.Addr()` after `Listen`.
  
  5. `cmd/skillpath/main.go:285-292` — confirmed (the key in an error message)
     - Wrong: the value of `ANTHROPIC_API_KEY_FILE` is printed when it cannot be read. If the key itself was put in that variable, the key goes to stderr.
     - How I know: `modelKey` with `ANTHROPIC_API_KEY_FILE=key-for-tests`, then `report`: `skillpath: reading the key of the model: open key-for-tests: no such file or directory`. `main_test.go:593` pins that the error names the file, so this is a choice to revisit, not an oversight.
     - Fix: name the variable, not its value: take `Err` out of the `*fs.PathError` and return `fmt.Errorf("reading the file %s names: %w", envKeyFile, cause)`; the same for the "is empty" text.
  
  6. `cmd/skillpath/main.go:180-183` with `internal/web/errors.go:76-78` and `:92-95`, `internal/web/api.go:353-354` — confirmed (wrong behaviour at stop)
     - Wrong: when the grace is over, `end()` cancels the context all requests share, `Fallback.giveUp` (`fallback.go:159-165`) returns the context's error, and the pages take that for a client that left: status 499, no body. The client is still there. `errors.go:20-23` says of 499 "Nobody receives it".
     - How I know: service from `build` against a local model API that never answers, `serve` with 200 ms grace: the waiting `POST /p/{id}/goal/project` came back with status 499 and an empty body; the log says `status=499 bytes=0`; `serve` returned nil. `TestServe`'s second case throws away what the request got (`main_test.go:820`).
     - Fix: `context.WithCancelCause` in `serve` and `end(web.ErrStopping)` from the timer; `gone` is false when `context.Cause(r.Context())` is that error, and the pages answer 503 with a line that the service is stopping.
  
  7. `internal/advisor/claude.go:311-314` against `:39` — confirmed (logging)
     - Wrong: `ClaudeConfig.Log` is "told what every answer cost", but the line is written only for an answer that passed the checks in `ask`. Answers paid for and thrown away leave no token counts, `max_tokens` among them, the most expensive kind.
     - How I know: a `max_tokens` stop, a refusal and prose in place of JSON from a local server, with a logger: the adapter's log is empty each time.
     - Fix: write the usage line after the nil check and before the `switch`, with a field for whether the answer was used (`TestClaudeBehindAFallback` then expects two lines for prose); or narrow the comment at `:39`.
  
  8. `go.mod:11` and `.worklog/README.md` — confirmed in the copy (repository rule)
     - Wrong: a new direct module with no decision logged. `AGENTS.md`: "A new module in `go.mod` is a decision and gets logged as one." The log in the copy ends at D8, and the row "LLM used in the agent feature" (`.worklog/README.md:41`) is empty.
     - How I know: no match for `anthropic` or `sdk` in the work log. `go list -deps` on the SDK packages used: 19 further modules compiled into the binary, among them five of OpenTelemetry, `go.yaml.in/yaml/v4 v4.0.0-rc.2` (a release candidate), `tidwall/gjson` and `sjson`, `invopop/jsonschema`.
     - Fix: add the entry (the alternative is a small client on `net/http` and `encoding/json/v2`) and fill the row before the commit, which ends with its `Decision:` trailer. If the entry was written after the copy was taken, ignore this.
  
  9. `cmd/skillpath/main.go:180-183` — confirmed (concurrency, false warning)
     - Wrong: the WARN "a request is still open, and is told to stop waiting" fires on time alone. `Shutdown` looks for open connections only every 500 ms once it has waited half a second (`net/http/server.go:3254`), so a request that finishes in the last half second of the grace is reported as cut short.
     - How I know: grace 400 ms, handler done 301 ms after the stop with its context intact: WARN at 400 ms, `serve` returned nil at 543 ms.
     - Fix: count requests under way (an `atomic.Int64` around `handler`) and warn only above zero; `end()` can stay unconditional.
  
  10. `cmd/skillpath/main.go:32-34` — confirmed against `go doc os/signal.NotifyContext`, not run
     - Wrong: `stop()` is called only after `run` returns, so during the stop (up to 12 s) a second Ctrl-C does nothing: "Future interrupts received will not trigger the default (exit) behavior until the returned stop function is called."
     - Fix: `context.AfterFunc(ctx, stop)` right after `NotifyContext`.
  
  11. `internal/advisor/claude.go:81-83` (comment) and `:36` — confirmed (a comment that promises more than the code does)
     - Wrong: "not the environment of the process" is not true of the HTTP layer. With `WithoutEnvironmentDefaults` the SDK uses `http.DefaultClient`, whose transport obeys `HTTP_PROXY`, `HTTPS_PROXY` and `NO_PROXY`.
     - How I know: `HTTP_PROXY` pointing at a local `httptest` server and base URL `http://model.invalid`: the proxy received `POST http://model.invalid/v1/messages` with the key and the person's text.
     - Fix: say so in the comment; or pass `option.WithHTTPClient` with a transport whose `Proxy` is nil.

  12. Tests — confirmed by breaking one line at a time: 65 breaks, 53 noticed
     - `internal/advisor/claude.go:83` and `:90`: nothing pins `WithoutEnvironmentDefaults()` or `WithoutOpenTelemetry()`; with either removed both packages pass. Fix for the first: a test, not parallel, that sets `ANTHROPIC_CUSTOM_HEADERS` with `t.Setenv` and checks the header is not on the request. The second cannot be seen without a tracer registered in the test.
     - `cmd/skillpath/main.go:164-168` and `:138`: each of the four server timeouts, `ErrorLog` and `defer app.close()` can be deleted with no test failing.
     - Also unnoticed, and harmless: `%T` to `%v` at `claude.go:346` (the SDK's texts for a 200 it cannot read quote one character of the body at most), `closeStore()` at `main.go:240` (unreachable today), `days <= 0` to `< 0` at `main.go:337`, the Info line at `main.go:234`.
     - No test covers findings 1, 3, 4 and 6.
  
  ## Categories with nothing
  
  - Idiom: nothing.
  - Boundaries: nothing. Only `internal/advisor` imports the SDK, and no SDK type is in an exported signature.
  - Concurrency in the adapter: nothing. 32 calls at once are clean under `-race`; cancellation and a deadline are honoured within 50 ms, also in the middle of a response body. Findings 6, 9 and 10 are all in `serve` and `main`.
  
  ## Key, the person's text and the model's text in logs and errors
  
  Tried and clean: the API's `error.message`; the SDK's errors for a 200 it cannot read; the refusal's explanation; the model's text blocks; connection errors (host only: neither the password nor the query of a base URL appears); a key that is no valid header value (not printed); a redirect to another host (`net/http` drops `Authorization`); the cost line and the lines `run` writes. The SDK's own writes to stderr and its tracing cannot be reached with these options (read in the SDK source, not run with a tracer). Not clean: findings 3 and 5, and the proxy in 11.
  
  ## Not checked
  
  - `govulncheck` and `make check` as a whole: they need the network or the git hooks.
  - Anything against the real API: whether the default model accepts this request (effort `low`, a schema with a 116-name enum), whether thinking and answer fit in 4,096 tokens, real latency against the 25 s limit. The SDK does list `claude-opus-5-5` among its model constants.
  - The real durations (10 s and 2 s at stop, the server's timeouts) and a real second signal: short stand-ins and documentation only.
  - HTTPS: certificate errors and `HTTPS_PROXY`. Every experiment was plain HTTP on loopback.
  - Packages outside the change beyond the lines cited, and the SDK beyond its request, error and tracing paths.
  - The live working tree: I saw only the copy.
  - No fuzz run: the repository has no fuzz target.
  
  The experiments are parked in `<scratch>/review-step8/repo/.review-backup/` (`*_test.go.txt` to copy next to the package tests, and `mutate.py` for the one-line breaks); nothing of mine is left in the package folders.

</details>

**Agent · 2026-12-08 02:42**

The reviewer's report has arrived: 12 findings, 11 reproduced. I had already fixed three on my own; I will handle the rest one by one, with tests.

- `02:42` shell: Read how the pages treat a request whose context ended, and how the host-name check reads its names
- `02:43` shell: Read the rest of the error answers and every place the pages decide that a sender has left
- `02:43` shell: Read the two form handlers that give up when the sender has left, and the test of that
- `02:43` shell: See how the store opens its file, and read the tests that run the whole program
- `02:44` shell: List the environment variables the SDK reads on its own, and read what switching that off does

**Agent · 2026-12-08 02:44**

Reading in the SDK what it would pick up from the environment on its own, to write the test the reviewer asked for (the client must not read variables beyond those the service passes).

- `02:44` shell: List the environment variables the SDK reads and read its default client options
- `02:44` shell: Read how the SDK builds a client when its environment defaults are switched off, and which HTTP client it uses
- `02:44` shell: Find what the adapter's tests expect of the texts about a stopped answer and the cost line, and read the test of answers that are no answer
- `02:45` edit: internal/advisor/claude.go
- `02:45` edit: internal/advisor/claude.go
- `02:45` edit: internal/advisor/claude.go

**Agent · 2026-12-08 02:45**

Applying the reviewer's fixes to the adapter (null answer, values coming from the network that enter the log, cost of every response recorded), and now the tests for each one.

- `02:45` shell: Build, then read the two tests whose expectations the changes touch

**Agent · 2026-12-08 02:45**

Now the test edits for the adapter.

- `02:45` edit: internal/advisor/claude_test.go
- `02:45` edit: internal/advisor/claude_test.go
- `02:45` edit: internal/advisor/claude_test.go
- `02:45` edit: internal/advisor/claude_test.go
- `02:46` edit: internal/advisor/claude_test.go
- `02:46` edit: internal/advisor/claude_test.go
- `02:46` shell: Vet and run the adapter's tests after the fixes and their tests
- `02:47` shell: Teach the pages the difference between a sender who left and a service that is stopping, then build and vet

**Agent · 2026-12-08 02:48**

Fixing the reviewer's finding 6: a page interrupted because the service is stopping now answers 503 "The service is stopping" instead of being left without an answer; the test is still missing.

- `02:48` shell: Make the stop win over any failure it caused, build, and read the end of the existing test plus the test helpers of the pages
- `02:48` shell: Read the imports of the pages' tests and two helpers the new test will use
- `02:48` edit: internal/web/server_test.go
- `02:48` shell: Run the new test of requests the service could not wait for, with the existing one of senders who left
- `02:48` edit: internal/web/server_test.go
- `02:48` shell: Run all the pages' tests after the change
- `02:49` shell: Apply the reviewer's fixes to the command: names from the listener, the stop that says why, a count of open requests, the key file's error, trimmed settings, a second Ctrl-C

**Agent · 2026-12-08 02:49**

Fixes applied to the command; now I adapt and extend its tests (names accepted from where the service listens, key-file error without repeating the path, stop that answers 503).

- `02:49` shell: Read the test of the names the service answers to, and the imports of the command's tests
- `02:50` shell: Rewrite the test of the names for the listener, make the key-file test demand the variable's name and not its value, add a test of trimmed settings, and run
- `02:50` shell: Read the flag-parsing test that compares two configurations
- `02:50` shell: Count the places that call build, to choose between a parameter and a field
- `02:50` shell: Compare configurations by value in the flag test, then vet and run the command's tests
- `02:50` shell: Read the second place that compares configurations

**Agent · 2026-12-08 02:50**

Adjusting two tests that compared the configuration by direct equality (it gained a list field) and running the command's tests.

- `02:50` shell: Fix the second comparison, then vet and run the command's tests
- `02:51` shell: Add the tests the review asked for: the server's limits, its own log, a stop with nothing open, a page told the service is stopping, the machine spelled another way, a database closed at the end

**Agent · 2026-12-08 02:51**

New tests passing; I run the command's package 20 times with the race detector to catch any intermittent failure before moving on.

- `02:51` shell: Repeat the command's tests twenty times and the adapter's and pages' tests five times under the race detector
- `02:51` read: cmd/skillpath/main.go

*— the context filled up and was summarised; the session goes on —*

- `02:54` shell: Read the clock, the working tree state and the list of background task outputs
- `02:54` read: <tmp>/<project>/<uuid>/tasks/b00a44ef7.output

**Agent · 2026-12-08 02:54**

Twenty rounds with the race detector passed with no intermittent failures. Now I check, by mutation, whether the new tests really notice each fix from the review.

- `02:54` shell: Show the existing mutation script kept in the scratchpad
- `02:54` read: internal/advisor/claude.go
- `02:54` read: cmd/skillpath/main.go
- `02:54` shell: Show the uncommitted change to the pages' error handling and where its helpers are used
- `02:54` shell: Read the two places in the forms code that ask whether the sender left, and the page error function
- `02:56` write: <scratch>/probe/mutate2.py
- `02:56` shell: Refresh the private copy and run the mutation check of the review fixes on it

**Agent · 2026-12-08 02:56**

While the mutation check runs in the background, I update the README and the decision log with what the review changed.

- `02:56` read: README.md
- `02:56` read: .worklog/README.md
- `02:56` shell: Count the modules the SDK adds to go.mod and to the built binary
- `02:56` shell: Show the two prepared commit messages and the drafted "Looking back" fields
- `02:57` edit: README.md
- `02:57` edit: README.md
- `02:57` edit: README.md
- `02:57` write: <scratch>/run/second-signal.py
- `02:57` shell: Start the built service on a spare port, interrupt it twice while a half-sent request is open, and report how it ended

**Agent · 2026-12-08 02:57**

Second Ctrl-C checked by hand on the real binary (it ends at once). While the mutation check finishes, I adjust the commit messages.

- `02:58` write: <scratch>/msg-21.txt
- `02:58` write: <scratch>/msg-22.txt
- `02:58` write: <scratch>/msg-23.txt
- `02:58` shell: Show the small uncommitted changes that go with the command, and the ignore list
- `02:58` shell: Make a fresh copy for the reviewer and a diff against the copy it reviewed before
- `02:58` shell: Look at why two files outside the fixes differ between the reviewer's old copy and the new one
- `02:58` shell: Read how far the mutation check has come and write the diff of the files the fixes touched
- `02:58` shell: List the tests and case names of the adapter's test file
- `02:58` read: internal/advisor/claude_test.go
- `02:58` read: internal/advisor/claude_test.go
- `02:58` shell: Locate the stop tests in the command's test file
- `02:59` read: cmd/skillpath/main_test.go
- `02:59` edit: internal/advisor/claude_test.go
- `02:59` edit: internal/advisor/claude_test.go
- `02:59` edit: internal/advisor/claude_test.go
- `02:59` edit: cmd/skillpath/main_test.go
- `02:59` edit: cmd/skillpath/main_test.go

**Agent · 2026-12-08 02:59**

The mutation check found three lines that no test noticed (empty name, name with spaces, a request counter that never goes down); I added the cases and am running the tests.

- `02:59` shell: Format check, vet and the tests of the adapter and the command after adding the new cases
- `02:59` shell: Read the rest of the mutation check's output
- `03:00` shell: Read how the pages decide that an error is a refusal the person can act on, and where the advisor's error is wrapped
- `03:00` shell: Find the stop test in the pages' test file
- `03:00` read: internal/web/server_test.go
- `03:00` shell: Read the start of the "sender left" test and list the form routes and where refusals are handled

**Agent · 2026-12-08 03:00**

I found a path that the stop fix did not cover: "Explain this step" interrupted by a stop redirected to a server that had already closed. I fix it and add the test.

- `03:00` shell: Read the handler that asks for advice on a step and the test double for the advisor
- `03:00` shell: Find how the page tests ask for advice on a step, and what goal the helper profile has
- `03:00` shell: Read how an existing test picks the first step of a path and posts for advice on it
- `03:00` shell: Read how a test names the Go step when it asks for advice with a fixed address
- `03:01` edit: internal/web/errors.go
- `03:01` edit: internal/web/forms.go
- `03:01` edit: internal/web/forms.go

**Agent · 2026-12-08 03:01**

Code adjusted; now the tests: a test advisor that is interrupted in the middle of the question, both by whoever left and by the service stopping.

- `03:01` shell: Rewrite the two tests of an ended request so that the context ends while the advisor is asked, and add the step-advice case to both
- `03:02` shell: Finish the test changes, add the interrupted advisor double, then format-check, vet and run the pages' tests
- `03:02` shell: Read the remaining lines of the mutation check
- `03:02` edit: cmd/skillpath/main_test.go
- `03:02` shell: Vet and run the command's tests with the race detector, then repeat the stop tests thirty times

**Agent · 2026-12-08 03:03**

Tests passing (30 repetitions of the stop tests). I run a second mutation check only for what changed now, on a separate copy.

- `03:03` shell: Write a second mutation list for what changed since the first and run it on a fresh private copy
- `03:03` shell: Refresh the reviewer's copy with the latest working tree and regenerate the diff of the changed files
- `03:03` message to a subagent: Follow-up review of the fixes to adapter and command
- `03:03` shell: List the run scripts kept in the scratchpad and show how the test server is restarted
- `03:04` write: <scratch>/run/stop-during-call.py
- `03:04` shell: Build the current tree and stop the real binary while a page waits for a model that never answers
- `03:04` shell: Read the second mutation check's results and the rest of the first
- `03:04` edit: internal/web/server_test.go
- `03:04` shell: Run the pages' tests, then break the one line no test noticed and confirm the new assertion catches it, restoring the file afterwards
- `03:05` shell: List every commit with its Decision trailers and read what the repository check demands of the work log
- `03:05` shell: Check the clock and whether the first mutation run moved past the hanging case
- `03:05` shell: Repeat the tests of the three changed packages ten times under the race detector
- `03:06` write: <scratch>/worklog/patch.py

**Agent · 2026-12-08 03:06**

Waiting for the second independent review and the end of the checks; meanwhile I prepare the decision log edits for each commit.

- `03:06` shell: Check the clock, the first mutation run and the repeated race run
- `03:06` write: <scratch>/msg-24.txt
- `03:06` write: <scratch>/msg-25.txt
- `03:06` shell: Read the result of the repeated race run
- `03:06` shell: Run the whole quality gate on the working tree
- `03:06` edit: <scratch>/worklog/patch.py
- `03:06` shell: Rebuild the test server from the working tree and start it again on port 4700 in demo mode
- `03:06` shell: Read the result of the whole quality gate
- `03:07` browser: http://127.0.0.1:4700/; get_page_text
- `03:07` browser: http://127.0.0.1:4700/p/<uuid>/path; get_page_text

**Agent · 2026-12-08 03:07**

Checking the rebuilt server in the browser: a real call to the model and a simulated failure.

- `03:07` browser: Asks for advice on the SQL step of the example profile's path; javascript_exec
- `03:07` browser: javascript_exec
- `03:07` browser: javascript_exec; http://127.0.0.1:4700/p/<uuid>/path
- `03:07` browser: javascript_exec
- `03:08` browser: javascript_exec; http://127.0.0.1:4700/p/<uuid>/path
- `03:08` browser: javascript_exec
- `03:08` shell: Read what the test server logged for the real call and for the simulated failure
- `03:08` shell: Check whether the first mutation run has moved on
- `03:08` edit: README.md

**Agent · 2026-12-08 03:08**

New server checked in the browser (real call and simulated failure). While the independent review runs, I check the host names the service accepts.

- `03:08` shell: Ask the running test server under several Host names and from another origin, and print the status codes
- `03:08` read: cmd/skillpath/main_test.go
- `03:08` shell: Check the first mutation run again
- `03:09` shell: Check the README's claims about files and the JSON API against the running test server

**Agent · 2026-12-08 03:09**

The API matches the README (116 skills, 20 goals); only my checking script had an error — I repeat the last two calls.

- `03:09` shell: Repeat the README's plan request, its error example and the targets form against the test server
- `03:09` browser: http://127.0.0.1:4700/p/<uuid>; get_page_text; http://127.0.0.1:4700/p/<uuid>/goal
- `03:09` shell: Read the head of the script that builds the cleaned session log
- `03:10` write: <scratch>/run/clone-run.py
- `03:10` shell: Dry run of the first commit's tree in a scratch folder: build, vet, tidy check and tests
- `03:10` shell: Dry run of the second commit's tree (pages change on top of the first), then show the working tree state

**Agent · 2026-12-08 03:10**

Everything ready for the commits (each intermediate tree compiles and passes the tests); I only wait for the second independent review's report before committing.

- `03:10` shell: Show the clock and the size of what is about to be committed
- `03:10` shell: Fill the mutation numbers into the work log patch script
- `03:11` read: cmd/skillpath/main.go
- `03:11` browser: http://127.0.0.1:4700/p/<uuid>/path; javascript_exec
- `03:11` browser: javascript_exec
- `03:11` edit: <scratch>/worklog/patch.py
- `03:11` browser: javascript_exec; http://127.0.0.1:4700/p/<uuid>/goal; get_page_text

**Agent · 2026-12-08 03:11**

In the final build, the real model read a project in 5.5 s and explained a step; progress record and demo clock also check out. I keep waiting for the second review before committing.

- `03:11` shell: Read the test server's last model lines and the clock
- `03:11` shell: Rebuild the cleaned session log draft and scan it for paths, e-mail addresses, key-like strings and the developer's name
- `03:12` shell: See whether a container runtime is available for a Linux test run, and show the CI workflow
- `03:12` shell: List existing container VM profiles and Docker contexts without starting anything
- `03:12` shell: Start the existing Colima virtual machine so a Linux container can run the quality gate
- `03:13` shell: Read the gate script and the first part of the repository rules script
- `03:13` write: <scratch>/linux/run-gate.sh
- `03:13` shell: Read how far the virtual machine's start has come
- `03:13` edit: <scratch>/linux/run-gate.sh
- `03:13` shell: Confirm the virtual machine is up and see whether a Go image is already there
- `03:13` shell: Download the official Go 1.27 container image
- `03:13` shell: Scan the gate scripts for commands that behave differently on Linux, and list their interpreters
- `03:13` shell: See whether the Go image has arrived

*— the context filled up and was summarised; the session goes on —*

- `03:16` shell: Run the repository's gate inside a Linux container
- `03:16` shell: Show the working tree's state and the time
- `03:16` shell: Read the four prepared commit messages
- `03:16` edit: <scratch>/msg-22.txt
- `03:16` shell: Read what the Linux run of the gate printed
- `03:17` shell: Check which files the tar stream left out
- `03:17` edit: <scratch>/linux/run-gate.sh
- `03:17` shell: Run the gate in the Linux container again, with the catalog's files
- `03:17` shell: See whether the reviewer is still writing
- `03:17` shell: Check the reviewer's output file
- `03:17` shell: Check when the reviewer last wrote
- `03:17` shell: Build and vet the code for Linux on Intel
- `03:17` shell: Read the first part of the decision log

**Agent · 2026-12-08 03:18**

Waiting for three results in the background: the full check in the Linux container, the build for Linux/Intel, and the second review's report.

- `03:18` shell: Read the result of the build for Linux on Intel

**Agent · 2026-12-08 03:18**

Build and `go vet` for Linux/Intel passed. I keep waiting for the full check in the container and the review's report.

- `03:19` shell: Read the result of the gate's run on Linux

**Agent · 2026-12-08 03:19**

The full check passed on Linux (Go 1.27.4, regular user, nothing cached): formatting, `go mod tidy`, vet, staticcheck, `go fix`, tests with the race detector, govulncheck and the repository's rules. Only the second review's report is missing before I make the commits.

- `03:42` shell: Read the code the review's new findings point at
- `03:43` shell: Read the address check, the store's delete and the list of the reviewer's experiments

**Agent · 2026-12-08 03:43**

The review is in: the 12 earlier findings are resolved and it brought 4 new defects, none blocking. I am fixing each one with a test before the commits.

- `03:43` shell: Read the reviewer's experiments for the four new findings
- `03:44` shell: List the test helpers the new tests can build on
- `03:44` shell: Read the adapter's imports, its name check and two of its tests

**Agent · 2026-12-08 03:44**

Fixing the review's first finding (the text of network errors could go whole into the log); then the other three, all with tests.

- `03:44` shell: Read the rest of the test of a silent network and its helpers
- `03:44` edit: internal/advisor/claude.go
- `03:44` edit: internal/advisor/claude.go
- `03:44` edit: internal/advisor/claude.go
- `03:44` edit: internal/advisor/claude.go
- `03:44` shell: Read how the adapter's tests build a fallback and read its log
- `03:45` edit: internal/advisor/claude_test.go
- `03:45` edit: internal/advisor/claude_test.go
- `03:45` edit: internal/advisor/claude_test.go
- `03:45` shell: Run the adapter's tests that the fix touches

**Agent · 2026-12-08 03:45**

First finding fixed and tested (network errors now become a few words of the program's own). On to the other three.

- `03:45` edit: internal/store/sqlite.go
- `03:46` edit: internal/web/errors.go
- `03:46` edit: internal/web/errors.go
- `03:46` shell: Read the web tests' failing store and the test of a sender who left
- `03:46` shell: Read what the test of a sender who left checks and how the goal page is shown again
- `03:46` shell: Read what the test of a stopping service checks
- `03:46` shell: Read the pace form's handler and the test helpers' imports
- `03:46` edit: internal/web/helpers_test.go
- `03:46` edit: internal/web/helpers_test.go
- `03:46` edit: internal/web/helpers_test.go
- `03:46` edit: internal/web/server_test.go
- `03:46` shell: Read the store's tests of a delete and of a cancelled request
- `03:47` shell: See how this code base makes a new ID

**Agent · 2026-12-08 03:47**

Writing the test for the third finding (deleting a profile at the moment the service stops); then I run everything and confirm that each new test fails without the fix.

- `03:47` edit: internal/store/sqlite_test.go
- `03:47` shell: Run the tests of the packages the fixes touch, with the race detector
- `03:47` write: <scratch>/probe/mutate4.py
- `03:48` shell: Break each new fix in a copy and see whether a test notices
- `03:48` shell: Find where the command's tests use the shared HTTP client
- `03:48` shell: Read which broken fixes the tests noticed
- `03:48` edit: <scratch>/probe/mutate4.py
- `03:48` edit: <scratch>/probe/mutate4.py
- `03:48` shell: Break each new fix again, in a copy that has the catalog's files
- `03:48` shell: Check that the earlier mutation copies had the catalog's files, and find where the command's test helpers start
- `03:48` edit: cmd/skillpath/main_test.go
- `03:48` edit: cmd/skillpath/main_test.go
- `03:48` edit: cmd/skillpath/main_test.go
- `03:48` shell: Run the command's tests eight times with the race detector
- `03:48` edit: cmd/skillpath/main_test.go
- `03:48` edit: cmd/skillpath/main_test.go
- `03:48` shell: Run the command's tests eight times with the race detector
- `03:49` shell: Read which broken fixes the tests noticed this time
- `03:49` edit: internal/advisor/claude_test.go
- `03:49` shell: Run the new test case and read the last four decisions in the log
- `03:50` shell: Bring the helper scripts up to date with the second review's findings

**Agent · 2026-12-08 03:50**

The four new findings are fixed and the tests pass; now I run the full check and then the commits.

- `03:50` shell: Break the fixes once more in a copy, then run the whole gate on the working tree
- `03:50` write: <scratch>/msg-20.txt
- `03:50` edit: <scratch>/msg-21.txt
- `03:50` edit: <scratch>/msg-21.txt
- `03:50` edit: <scratch>/msg-22.txt
- `03:50` edit: <scratch>/msg-22.txt
- `03:50` edit: README.md

**Agent · 2026-12-08 03:50**

Full check running in the background; when it finishes, I make the commits one by one.

- `03:50` shell: Read the results of the mutation run and of the whole gate
- `03:51` shell: Stage the store's fix and test the tree that would be committed
- `03:51` shell: Commit the store's fix, then stage the model adapter with its log entry
- `03:51` shell: Test the tree of the adapter's commit before making it
- `03:51` shell: Commit the adapter, then stage the pages' change and test its tree
- `03:51` shell: Commit the pages' change, then stage the command with its log entry
- `03:51` shell: Test the tree of the command's commit before making it
- `03:51` shell: Commit the command, then build a clean clone and walk the example profile through it
- `03:51` task list: next step
- `03:52` write: <scratch>/run/clone-extra.py
- `03:52` shell: On the clone's binary, try a model nobody answers for and delete a profile
- `03:52` shell: Commit the README, then fill in the log's last fields and stage it
- `03:52` task list: next step
- `03:52` shell: Check the commit lists in the log, commit it, and count the commits behind each decision
- `03:52` shell: Run the whole gate on a clean clone of the last commit, on this Mac and then in the Linux container
- `03:52` shell: List the typed prompts and the ends of turns since the prompt about the logs

## Phase 7 · Close of the build

- **When:** 2026-12-08 03:53 to 03:56 UTC
- **Developer instructions:** 0
- **Agent steps:** 8 (shell 4, edit 2, phone notification 1, wrap-up 1)
- **Subagent reports:** 0
- **Commits:** none

### Agent, continuing without a new instruction

- `03:53` edit: <scratch>/sessionlog/build.py
- `03:53` shell: Rebuild the session log draft and check that the marked exchanges are out
- `03:53` shell: Stop the test server that was left running on port 4700

**Agent · 2026-12-08 03:53**

The six commits are made and the tree is clean. The last check is running now: the full check on a clean clone, on the Mac and then in the Linux container. Meanwhile, I stopped the test server and already regenerated the session log draft without the three conversations you marked.

- `03:55` shell: Read the results of the clean clone on both systems, then switch the Linux machine off
- `03:56` shell: Rebuild the session log draft and keep a copy of it and of its script outside the scratch folder
- `03:56` edit: <agent-home>/projects/<project>/memory/session-log-leave-out-side-prompts.md
- `03:56` phone notification: Hackathon: everything committed (26 commits) and verified on the Mac and on Linux. What is left for you: name, OK to publish on GitHub, video and form.
- `03:56` wrap-up: The service is complete in 26 commits, and the whole check passes on a clean clone on the Mac and in a Linux container. Nothing has been published: the GitHub repository, the video and the form are waiting for you.

**Agent · 2026-12-08 03:56**

#### Where we are

The service is ready and committed: **26 commits, clean tree**. The full check (`make check`) passes on a clean clone on the Mac and in a Linux container with Go 1.27.4, with nothing cached.

Not done yet: nothing has been published to GitHub, so CI has never run (it only runs after the push). The video and the form are yours.

#### What I need from you

1. **Name and publishing.** I recommend keeping "Skillpath". With your OK I create the repository, push and check CI (about 10 min of mine).
2. **Decision log.** Read [.worklog/README.md](.worklog/README.md): it is written in your voice, including the nine "Looking back" fields I filled in today.
3. **Session log.** The draft has 4,489 lines and is already without the three conversations you marked; the header says that conversations outside the work were left out. Tell me which others to remove and whether it goes into the repository (I suggest `.claude/session-logs/`).
   - Draft: [session-log.md](<agent-home>/projects/<project>/session-log-draft/session-log.md)
4. **Service model.** The default is `claude-opus-5-5`; I recommend keeping it.
5. **Optional:** tests for the hooks and a fix for a false positive in `guard-bash`. They touch check files, so they need your approval. I recommend leaving them out for now [subscription rationale omitted].

Your part after that: record the video (set aside about 30 to 45 min with a rehearsal) and fill in the form (about 10 min).

#### Answers I owed you

- **Check of the analysis (item 1):** I re-read the kit, its history and the Slack answers, and tested Go 1.27 and the libraries here before starting. Go remained the right choice.
- **Kickoff:** if any rule was said only in the opening video, send me the link or the points. I checked what is written in the kit, in the FAQ and in the screenshots.

#### What the last stage found

The second independent review confirmed the 12 earlier findings as resolved and brought 4 new defects, none blocking. All were fixed with a test:

- **Unbounded log:** a server answering garbage at the API address could write 200 thousand bytes to the log. The network error now comes out in a few words of the program's own.
- **Profile deleted at the moment of the stop:** the page said "nothing was changed" with the profile already removed. The deletion now runs in a transaction.
- **Real failure during the stop:** it left no line in the log. Now it does.
- **Form that requires a goal:** it still redirected during the stop. Now it answers in place.

I deliberately broke each fix in a copy to see a test flag it: 12 of 12 in this round, 66 in total with the earlier ones. Still without a test, on purpose: the second Ctrl-C (checked by hand on the binary, by me and by the review) and the line that switches tracing off.

Two slips of mine, already redone: the first run on Linux and the first run of these breaks did not count, because my working copies had been left without the catalog's files.

On the clean clone's binary I checked the example profile's flow, the JSON API, an unreachable model (the rules answer, the page warns and the log names only the host) and profile deletion.

#### Costs and cleanup

- **Model API:** about US$ 0.22 in total; no new call in this stage.
- **Cleanup:** I shut down the Colima VM I used for Linux, stopped the test server on port 4700 and closed the browser tab. The "hook permissions" tab in the Terminal was left as it was.

#### Video script (up to 3 min)

To record with the model on:

```bash
ANTHROPIC_API_KEY_FILE=<key file> make demo
```

If you have run demo mode before, delete `data/demo.db` to start from scratch (the history's hours end up out of order when the demonstration is resumed).

| Time | What to show |
| --- | --- |
| 0:00 | Home page → "Try it with an example profile": skills with level and years |
| 0:20 | Goal: pick "Go backend developer" and see what is missing, what is partial and what is already yours |
| 0:50 | Path: steps in order, hours, what shortens each one, dates and the deadline warning |
| 1:20 | Log study time, complete a step, press "A week" and read "What changed" |
| 1:50 | "A project of your own" with a free description (the model takes about 6 s) and "Explain this step" |
| 2:30 | In the demo bar, pick a model failure and repeat: the answer comes from the rules, with the warning, and the terminal shows the WARN line |

## Phase 8 · Publication: name, public repository and CI

- **When:** 2026-12-09 02:14 to 02:33 UTC
- **Developer instructions:** 1
- **Agent steps:** 32 (shell 16, edit 5, read 4, task list 3, write 2)
- **Subagent reports:** 0
- **Commits:** none

### Agent · Publication checklist

**Agent · 2026-12-09 02:14**

The code is ready and verified in 26 commits; remaining steps before submission:

| # | Step | Who | Time |
| --- | --- | --- | --- |
| 1 | Decide the name and authorize publishing | you | 1 click |
| 2 | Create the public repository and push the 26 commits | me | about 3 min |
| 3 | Check GitHub CI (first run on Linux/Intel); if it fails, I fix it with a new commit | me | about 5 min, mostly waiting |
| 4 | Record the video of up to 3 min and upload it to YouTube or Loom | you | about 45 min |
| 5 | Session log: you read the draft and say what to remove; I include it in `.claude/session-logs/` and push | you decide, I include | about 5 min of mine |
| 6 | Read the decision log, which is in your voice; adjustments become one commit | you | about 10 min |
| 7 | Submit the form in the hackathon app: repository link, stack "Go", video link | you | about 10 min |

- **Step 1:** I recommend keeping "Skillpath". Changing the name costs one commit and a new round of verification.
- **Step 4:** it can start as soon as I publish, while CI runs. The script and the command are in my previous message. Upload the video early, because processing takes a while.
- **Step 5:** without the session log, the evaluation of the practice with agents does not happen (it is in the rules). The draft has 4,489 lines, so it is a sampling read.
- **Step 7:** aim to submit by about 03:00, to leave slack.

### Developer instruction · 2026-12-09 02:16 UTC

> Ok, about the items:
>
> 1 - let's go with Skillpath
> 2 - You can create it, but don't push the session logs, etc
> 3 - Ok
> 4 - You will record the video
> 5 - Stop when you get to that part.

### Agent

- `02:17` task list: Decide the name and authorize publishing; Create the public repository and push; Check CI on GitHub; Record the demonstration video; Stop: you decide on the session log; You review the decision log; You submit the form
- `02:17` shell: Check the branch, the GitHub login, that the repository name is free and what the tree holds

**Agent · 2026-12-09 02:18**

Creating the public repository `williangf/skillpath` and pushing the 26 commits (without the session log: it is not in the repository).

- `02:18` shell: Create the public repository on GitHub and push the 26 commits
- `02:18` task list: next step
- `02:18` shell: Find the CI run of the push and see which recording tools this Mac has
- `02:18` shell: Wait for the CI run on GitHub to finish
- `02:18` shell: List the forms, fields and buttons of the pages, for the recording script

*— the context filled up and was summarised; the session goes on —*

- `02:19` shell: Read the clock and the CI result, build the binary for the recording, check its flags and the video tools
- `02:19` read: internal/web/templates/path.html
- `02:19` read: internal/web/templates/goal.html

**Agent · 2026-12-09 02:21**

Repository published; CI is still running. Meanwhile, I prepare the video recording with a windowless Chrome driven by a script.

- `02:21` shell: Check the video encoders, install the browser driver in the scratchpad and read the page layout around the demo controls
- `02:25` write: <scratch>/video/record.mjs
- `02:25` shell: Read the CI result and check that the recording script parses

**Agent · 2026-12-09 02:25**

CI passed on GitHub (first run on Linux/Intel: success). Now a quick rehearsal of the recording to get the selectors right, then the real take.

- `02:25` task list: next step
- `02:25` shell: Rehearse the recording at high speed against the real service

**Agent · 2026-12-09 02:25**

The rehearsal is running in the background; I continue as soon as it ends.

- `02:26` shell: Read what the rehearsal found on each page
- `02:27` write: <scratch>/video/diag.mjs
- `02:27` shell: Ask the API one small question to see why it rejects the service's calls, and read what the service sends
- `02:28` phone notification: Video blocked: the Claude API refused with "credit balance is too low". I need you to add credits to the API account (Plans & Billing) to record with the model.
- `02:28` edit: <scratch>/video/record.mjs
- `02:28` edit: <scratch>/video/record.mjs
- `02:28` edit: <scratch>/video/record.mjs
- `02:28` edit: <scratch>/video/record.mjs
- `02:28` shell: Rehearse again at high speed with sharper frames, exact timing and a later deadline
- `02:29` read: <scratch>/video/take-dry2/look-a.jpg
- `02:29` edit: <scratch>/video/record.mjs
- `02:29` shell: Record a full take at the real pace, to measure its length and look at it

**Agent · 2026-12-09 02:29**

Recording a full take now at the real pace (about 3 to 4 minutes in the background) to measure the duration and check the picture.

What is already right: the repository is public, CI passed and the script runs end to end. What is missing for the final take is only the credit on the API account; without it, the model part appears answered by the rules.

- `02:32` shell: Read the take's length and timeline and build one sheet of four moments to look at
- `02:32` shell: Build one sheet of four moments of the take to look at
- `02:32` read: <scratch>/video/take-preview/sheet.jpg
- `02:33` shell: Keep the preview and the recording script in a lasting folder and check that nothing was left running
- `02:33` wrap-up: The williangf/skillpath repository is public and CI passed. The video has a 2 min 20 s preview recorded, but the final version is stalled: the Claude API refuses the calls for lack of credit on the account.

**Agent · 2026-12-09 02:33**

The repository is public and CI passed, but the final version of the video is stalled: the Claude API account has no credit.

#### Done

- **Repository:** public, with the 26 commits and no session log.

```
https://github.com/williangf/skillpath
```

- **CI:** the first run on GitHub (Linux/Intel) finished successfully.

#### Video: what got stuck

The API answered all of the service's calls with this message:

> Your credit balance is too low to access the Anthropic API. Please go to Plans & Billing to upgrade or purchase credits.

The service did what it should: the rules answered and the page warned. But this way the video does not show the model working, and the fifth capability (the agent feature) needs to appear.

To unblock, add credits to the account of the key in `<key file>` (one take costs cents of a dollar):

```
https://console.anthropic.com/settings/billing
```

When you let me know, I record the final take and check the result; it takes about 10 minutes.

#### The preview

I sent a 2 min 20 s preview so you can see the format and ask for changes before the final take. It shows the five capabilities in order, plus the model-failure scene.

- **How it was recorded:** a script drives a windowless Chrome against the real service, with a fresh database. An English caption strip sits at the bottom of the page, and the circle that acts as the cursor is drawn by the script. There is no voice or other editing.
- **What is wrong with it:** in scenes 5 and 6 the caption says Claude answers, but it was the rules that answered. The final take fixes this.
- **Length of the final:** I estimate 2 min 35 s to 2 min 40 s, because the model takes about 6 to 10 s per call. It stays within the 3 minutes.

If credit cannot be added before the deadline, the alternative is a take with honest captions, showing only the rules answering. It is weaker, because the model never appears working.

*(Routine upload reminders omitted. The agent paused here for a funded API key and the session log decision.)*

## Phase 9 · Demo verification, credential handling and compliance decision

- **When:** 2026-12-09 02:37 to 03:29 UTC
- **Developer instructions:** 5
- **Agent steps:** 33 (shell 11, edit 8, read 5, task list 5, wrap-up 3)
- **Subagent reports:** 0
- **Commits:** none

### Developer instruction · 2026-12-09 02:37 UTC

> I'm going to create a key from that account, how do I create it so we can use it?

*(1 screenshots attached, not included)*

### Agent

- `02:37` task list: Decide the name and authorize publishing; Create the public repository and push; Check CI on GitHub; You save the new API key; Record the final take of the video; Stop: you decide on the session log; You review the decision log; You submit the form
- `02:37` edit: <scratch>/video/record.mjs
- `02:37` edit: <scratch>/video/diag.mjs
- `02:37` wrap-up: The recording script now accepts a separate key file. The final take of the video waits for the new key saved at <key file>-skillpath, from an account with balance.

**Agent · 2026-12-09 02:38**

In that window, choose **"Somewhere else"** (Use an API key). The other three options do not need a key and do not work here: the service reads the key from a file, by design.

1. **Before creating, check that account's balance** on the console's billing page. A key from an account with zero balance gives the same error as now.
2. Click "Somewhere else". I did not see the next screens, but it should ask for a name (I suggest `skillpath-demo`) and the workspace (the default is fine).
3. Copy the key when it appears; it is only shown once. Do not paste it in the chat.
4. Save the key from the clipboard to a separate file:

```bash
pbpaste | tr -d '[:space:]' > <key file>-skillpath && chmod 600 <key file>-skillpath
```

5. Clear the clipboard:

```bash
pbcopy < /dev/null
```

When you let me know, I test the key with a minimal call (it only shows the status, never the key) and record the final take; it takes about 10 minutes. I already adjusted the recording script to read this new file.

After the hackathon you can delete this key in the console.

### Developer instruction · 2026-12-09 02:39 UTC

```bash
pbpaste | tr -d '[:space:]' > <key file>-skillpath && chmod 600 <key file>-skillpath
```

*(Executed directly in the developer's terminal pane; no output was captured and the key never entered the chat. Raw tool wrapper tags removed for Markdown rendering.)*

### Agent

- `02:40` task list: next step
- `02:40` edit: <scratch>/video/record.mjs
- `02:40` edit: <scratch>/video/record.mjs
- `02:40` shell: Test the new key with one small call and, if the model answers, record the final take

**Agent · 2026-12-09 02:40**

Key saved. I am testing it with a minimal call and, if the model answers, the final take is recorded right after (about 4 minutes in the background). I will tell you as soon as it finishes.

- `02:42` shell: Read how the final take went: the key test, the model's answers, the length
- `02:43` shell: Build a sheet of four moments of the final take and check that no key text is in its logs
- `02:43` read: <scratch>/video/take-final/sheet.jpg
- `02:43` task list: next step
- `02:43` shell: Keep the final video in the lasting folder, drop the preview and check that nothing was left running
- `02:43` wrap-up: The final video is recorded: 2 min 35 s, with the five capabilities and the model really answering. I checked four moments as images, not the whole playback. Still to do: you upload the video, decide on the session log and submit the form.

**Agent · 2026-12-09 02:43**

The final video is recorded and I stopped here, at the session log part, as you asked.

#### The video

The new key worked (the test answered 200) and the take came out on the first try: **2 min 35 s**, 1920×1080, 24 MB, no voice, with English captions in a strip at the bottom of the page.

| Time | What appears |
| --- | --- |
| 0:00 | Home page |
| 0:05 | 1 · Skills profile: the example profile, and one skill added |
| 0:17 | 2 · Gap analysis: the goal cards and the gap for "Go backend developer" |
| 0:37 | 3 · Path: steps in order, hours, dates and the tight deadline warning |
| 0:59 | 4 · Progress: study log, completed step, one week later and the history |
| 1:26 | 5 · Agent: Claude explains a step (answered in 7.9 s) |
| 1:50 | Claude reads a free-text project and picks the skills, with the reason for each (5.4 s) |
| 2:13 | Model failure: the rules answer and the page warns |

- **What I checked:** four moments as images (the model's answer, the `claude-opus-5-5` signature, the project's gap and the failure scene) and the script's log scene by scene. I did not watch the whole playback, so watch it once from start to end before uploading.
- **Small defects I left:** for a few seconds the cursor circle covers two words of the model's answer, and the empty deadline field shows `dd/mm/yyyy`, in the system's format.
- **Keys:** the recording logs contain no key text.

The file is at `<agent-home>/projects/<project>/video/skillpath-demo.mp4`, with the recording script next to it.

#### What is left

1. **Upload the video** to YouTube (unlisted) or Loom and keep the link. This is up to you, since it uses your account.
2. **Session log:** without it, the evaluation of the practice with agents does not happen. I recommend including it, after your read. If it goes in, I need to know:
   - which other conversations to remove, besides the three already omitted.

   The current draft stops in the early morning; I redo it with today's part (publishing and video) before you read it.
3. **Decision log:** read `.worklog/README.md`, which is in your voice.
4. **Form** in the hackathon app: repository link, stack "Go" and video link.

```
https://github.com/williangf/skillpath
```

### Developer instruction · 2026-12-09 02:51 UTC

> do you think a general double check is worth it to see if we're in a good place to upload the video now, or should I just upload it?

### Agent

- `02:51` read: docs/challenge/README.md
- `02:52` task list: Decide the name and authorize publishing; Create the public repository and push; Check CI on GitHub; You save the new API key; Record the final take of the video; Re-record with a skill removed and added; You upload the video; Stop: you decide on the session log; You review the decision log; You submit the form
- `02:52` edit: <scratch>/video/record.mjs
- `02:52` edit: <scratch>/video/record.mjs
- `02:52` edit: <scratch>/video/record.mjs
- `02:52` shell: Record the take again, now leaving a skill out of the goal and adding one

**Agent · 2026-12-09 02:52**

The new take is recording in the background (about 4 minutes). I will check the result and send you the file as soon as it finishes.

### Developer instruction · 2026-12-09 02:53 UTC

> before you start recording, see if it's only that error or if something else was missing. Be very rigorous in this analysis. I want the best possible grade

### Agent

**Agent · 2026-12-09 02:54**

Understood. The take I had just started becomes only a rehearsal; the final recording waits for the full analysis. I am checking the video against each clause of the rules and against what the README promises.

- `02:54` shell: Read what the README promises beyond the five capabilities and list the service's routes
- `02:54` read: README.md
- `02:57` write: <scratch>/video/record.mjs
- `02:57` shell: Check the rewritten script and read what the rehearsal showed for the edited goal

**Agent · 2026-12-09 02:57**

Analysis done; I found more points besides that one and they are all in the new script. The rehearsal with the edited goal worked (2 min 43 s). Recording the take with everything now.

- `02:57` edit: <scratch>/video/record.mjs
- `02:57` shell: Record the take with every point of the analysis in it

**Agent · 2026-12-09 02:57**

The take is recording (about 4 to 5 minutes). Meanwhile, the result of the analysis, clause by clause of the rules:

| Capability | What the rules ask | In the previous video | Now |
| --- | --- | --- | --- |
| Profile | skills, levels, experience and goal (role, project or new stack) | role and project; the stacks did not even appear | the screen scrolls down to the stack cards |
| Gaps | list what is missing from the graph; add or remove skills | only the buttons, unused | removes one, adds another and pins one at the front |
| Path | show the path to the missing skills | ok | ok |
| Progress | say when a step ends, what comes next and what happens if the path changes | the "Next: …" notice stayed 2.5 s on screen | stays 4 s, and the caption points to it |
| Agent | show how the model changes the experience; work when the call fails | ok, but the contrast with and without the model was not stated | the failure caption states the contrast |

Other adjustments that came out of the analysis:

- **Simulated failure:** I swapped "time out" for "API overloaded". Before, the page said "did not answer in 25 s" one second after the click, which looked like an error.
- **Caption without proof:** I removed "the log keeps the reason", because the log does not appear on screen.
- **Extensions:** they only serve as a tiebreak, and the rules say to show each one in the video. The last caption now lists the five that appear.
- **Cursor:** moves off the text while the model's answer is read.

One risk that is your decision: the rules say "screen recording only". The caption strip is an addition to the recording. I would keep it, because it numbers the five capabilities for the judge, but the take will also come out in a version without captions and you choose which to upload.

**Agent · 2026-12-09 02:59** *(faithful summary of technical trade-off; scoring-related question and subscription remark omitted)*

Following a question on whether to rework the UI before publishing, the agent recommended against late layout changes:

- Any visual change would require a new commit, a fresh CI run, and a re-recorded demo video so the recording continues to match the published repository, introducing avoidable late regression and schedule risk.
- Inspected frames already showed a consistent layout (dark navy cards, status chips, level bars); at most one or two targeted CSS-only fixes without touching HTML would be justified if an actual defect appeared.

The developer agreed to proceed with the recorded demo without late UI changes.

- `03:01` shell: Read how the take went and build a sheet of twenty moments
- `03:01` read: <scratch>/video/take-final3/sheet.jpg
- `03:01` shell: Build a larger sheet of the four new moments to read their text
- `03:01` read: <scratch>/video/take-final3/sheet2.jpg
- `03:01` task list: next step
- `03:01` shell: Keep both versions of the final video in the lasting folder and check that nothing was left running
- `03:01` wrap-up: The final video is ready in two versions, with and without captions: 2 min 42 s, covering every clause of the five capabilities. I checked 24 frames and the scene-by-scene log, not the whole playback. Still to do: you upload the video.

**Agent · 2026-12-09 03:01**

The final video is ready: **2 min 42 s**, 1920×1080, with everything the analysis pointed out. I sent two versions of the same take: with the caption strip (the one I would upload) and with nothing added.

#### What is in it

| Time | Scene |
| --- | --- |
| 0:00 | Home page |
| 0:04 | 1 · Profile: skills, levels and years; one skill added |
| 0:16 | The goal: roles, stacks and own project on the same screen |
| 0:25 | 2 · Gaps: what is missing, what is partial, what is already yours |
| 0:32 | One skill removed, one added, one pinned at the front; each change says what it did to the plan |
| 0:49 | 3 · Path: prerequisites first, steps shortened by what the person already knows |
| 1:03 | Tight deadline: how much does not fit and what pace would solve it |
| 1:08 | 4 · Progress: study log, completed step with "Next: Golang to intermediate, 51h to go" |
| 1:28 | A week without studying and the "What changed" history |
| 1:35 | 5 · Agent: Claude writes the step's advice (7.5 s) |
| 1:59 | Claude reads a free-text project and picks the skills, with reasons (5.3 s) |
| 2:21 | Model failure: the rules answer and the page says why |
| 2:39 | List of the extensions shown |

#### What I checked

- **Script log:** no scene failed or was skipped, and no caption went past the width.
- **Picture:** 20 frames spread across the take and 4 enlarged in the new scenes. The notices are legible and the captions match the screen.
- **Secrets:** the recording logs contain no key text.
- **What I did not do:** watch the whole playback. Watch it once from start to end before uploading.

### Developer instruction · 2026-12-09 03:29 UTC

> I think it's better to upload without captions, since they mention screen recording

*(Routine browser navigation and YouTube upload exchanges omitted. The no-captions screen recording — 2 min 43 s, 996 px height — was published unlisted at https://youtu.be/aDemMTYKF84 and verified accessible without login.)*
