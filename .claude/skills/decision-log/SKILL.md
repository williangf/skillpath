---
name: decision-log
description: Log an engineering decision in .worklog/README.md and link it to its commits. Use it when a change picks between real alternatives (a library, a data model, an algorithm, where the LLM is used, a shortcut taken because of the deadline), before committing the first code that carries the decision out.
---

# Logging a decision

The work log is judged together with the code, and its rules come from the
hackathon. `scripts/check-repo` and the commit-msg hook enforce the shape;
this skill is about the content.

## Is it a decision?

Log it when there were at least two options someone would seriously defend,
and a reviewer reading the code would ask "why this way?". Do not log
defaults, renames or bug fixes. The file must stay under 200 lines, which is
room for about ten entries: fold small related choices into one entry and
leave the rest to commit messages.

## Steps

1. Take the next ID. The session start context gives it; so does
   `grep -c '^### D' .worklog/README.md` plus one. IDs are never reused or
   reordered.
2. Add the entry at the end of `## Decisions`, with all nine fields:

   ```
   ### Dn. A short title that states the choice

   - **When:** day N
   - **Area:** one or two words
   - **Context:** what forced a choice. Two or three sentences.
   - **Options considered:** at least two, separated by semicolons.
   - **Choice:** what was picked, concretely.
   - **Why:** the reason, and the trade-off that was accepted.
   - **Agent's role:** what the human asked or decided and what the agent did.
   - **Commits:** short hashes already known; later commits add theirs
   - **Looking back:** written before I submit
   ```

3. Stage the log with the code that carries the decision out. The commit
   message ends with the trailer as its last paragraph, one line per
   decision and nothing after it:

   ```
   feat(planner): order steps by prerequisites

   Decision: D4
   ```

4. Every later commit that carries the same decision out gets the same
   trailer. When one of them touches the log anyway, add the hashes that are
   still missing from **Commits**.
5. Check the links:

   ```
   scripts/check-repo
   git log --grep="Decision: D4" --oneline
   ```

## Writing it

- The log speaks in the developer's first person. **Agent's role** has to be
  true: say what the human actually asked for and decided, and what the agent
  proposed, wrote or verified. Do not credit the human with work the agent
  did, or the other way round.
- No names, e-mail addresses, client names or other personal details.
- Say why the losing options lost. "Simpler" is not a reason; say what would
  have had to be built, learned or risked.
- **Looking back** stays as the placeholder until the end of the hackathon,
  unless something has already gone wrong with the decision. Then say so at
  once.
