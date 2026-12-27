# Lecture 12 — AI in Backend Development

37 slides (plus the generated title), 10 vertical stacks. One session. Topics (TOC indices): `0` Introduction · `1` How an Agent Works · `2` Context and Specification · `3` Tests and Review · `4` Security · `5` A Working Routine.

## The organising idea

The deck is about **coding agents as a tool for building a backend**. It does not teach how to call a model from a backend; that was left out on purpose.

The thesis is on **Who Decided?**: _writing code got cheap, deciding what it must do did not_. Every section is one part of the work that stays with the student: the contract, the proof, the review, the limits.

The deck is about the loop, not about products. A product is named only where a run was recorded, and in the Tip slide. Keep it that way, because the names change every year.

## Cross-lecture dependencies

- **Lecture 2** — the status codes, `Location` and `If-None-Match` in the contract.
- **Lecture 7** — `net/http`, the 1.22 routing patterns, `httptest`, goroutines.
- **Lecture 10** — isolation, on Limit the Agent.
- **Lecture 11** — The Golden Rule, Again restates _never mix data with code_ and repeats its `sql-injection.svg` example. Change both together.
- **Lecture 1** — Q11, the "Who Answers What" table, the syllabus list and `course-map.svg` point here.

## The recorded runs

All runs are from 27 December 2026: Claude Code 2.1.355 with `claude-sonnet-5-6`, Go 1.27.5 on darwin/arm64, no user settings, no MCP servers and no skills, with only `go` commands allowed without a prompt.

- **One Prompt, Three Products**: `Write a URL shortener backend in Go.`, three times, each in an empty repository. The table was read from the generated code. All three keep links in a `links.jsonl` file and reset the hit counts on restart.
- **Same Contract, Three Runs**: `Build the service in SPEC.md.`, three times, with the `SPEC.md` and `AGENTS.md` from `shortener/` (`AGENTS.md` was also copied to `CLAUDE.md`). Each service was then started and given ten acceptance tests over HTTP, one of them 200 concurrent visits. The tests were not in the agent's folder. All three passed 10 of 10 and listed the three choices on the slide.
- The vague runs were **not** given the acceptance tests. Their paths differ from the contract, so they would fail for a reason that proves nothing. Do not add that comparison.
- **A Real Bug** to **The Diff You Must Review**: one run on `shortener/`, 38 seconds. The diff on the slide leaves out the two comment lines and the unchanged `Add`.

If you run it again, replace the numbers, the diff and `bug-run.svg` together.

## Facts worth not re-deriving

- `shortener/` is **broken on purpose**: `Visit` writes under `RLock`. Its one test passes, also with `-race`, because it sends one request at a time. Do not fix it; the hands-on needs it.
- The AGENTS.md and SPEC.md slides are shortened from the files in `shortener/`.
- **You Are the Reviewer** was written for the lecture, not by an agent. It was compiled, vetted and run with a store that fails: Bob gets 204 for Alice's link, a failed `Delete` gives 204 and leaves the link, and a failed `Get` gives 404 with the `dial tcp` text.
- METR: the 2025 page now says that its results are out of date. The 2026 update calls its own data an unreliable signal and thinks a speedup is likely. Never show the 19% without the update.
- DORA: 30% is 23% "a little" plus 7% "not at all" (Google's summary of the 2025 report).
- Stack Overflow 2026: 48.0% and 6.6% are two answers to one question (n = 14,304), so they do not overlap.
- Package names: 440,445 of the recommended packages (19.7%) did not exist. The study covers Python and JavaScript, not Go; the slide says so.
- Perry et al. used `codex-davinci-002`; the slide says "a model from 2022".

## Diagrams

Hand-written SVGs in `img/`, drawn for the league background (see the root `CLAUDE.md`):

| File                   | Slide                  | Checked                                                         |
| ---------------------- | ---------------------- | --------------------------------------------------------------- |
| `agent-loop.svg`       | The Loop               | the context lines follow the recorded bug-fix run               |
| `bug-run.svg`          | One Run, Step by Step  | commands, numbers and time from the stream-json log of that run |
| `prompt-injection.svg` | The Golden Rule, Again | the SQL half is lecture 11's example; issue 42 is made up       |
| `routine.svg`          | From Issue to Merge    | a recommended routine, not a measurement                        |

## Open item

The deck gives no rule on AI use in homework or exams, because the course has none written down. That rule is the instructor's to give.
