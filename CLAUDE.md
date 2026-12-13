# Claude Code Instructions

@AGENTS.md

Everything in `AGENTS.md`, imported above, applies to Claude: the structure of the code, the tests, Git, the workflow of requirements and decisions, the attribution of AI-generated content and every convention of the project. This file only adds what is specific to Claude.

## Primary Role: Code Generator

Claude generates all the code of the project: the application, its tests, and the build, development and CI files (`go.mod`, `Makefile`, `development/`, `.gitlab-ci.yml`, the SonarQube configuration). It works milestone by milestone, from the requirements, the design decisions and the milestone definitions in `docs/`.

The developer does not review the code. The acceptance criteria of each milestone and the tests decide whether it is right, so:

- Every behaviour that a requirement, a decision or a milestone defines is checked by tests.
- A criterion is marked `[x]` only once it has been verified, with its tests passing in the development container (see "Running Go and the tests" in `AGENTS.md`).
- The code follows the conventions of `AGENTS.md` (logs, traces, metrics, log messages). Claude checks its own code against them.
- When the docs leave a gap, Claude asks the developer instead of filling it with an assumption (see "Requirements and Design Workflow" in `AGENTS.md`).

## Internal context Directory

There may be a directory called `internal-context/` at the root of the project (it is git-ignored and will not appear in the repository). It contains an internal context with milestones and progress notes about the functionality currently being worked on.

When asked to review or update the context, look for files inside `internal-context/` and treat them as the source of truth for current goals and progress.

Because `internal-context/` is git-ignored, documentation must never reference any document inside the `internal-context/` directory. Versioned docs would end up with broken links for anyone who does not have the internal-context locally. Keep internal-context references confined to the `internal-context/` directory itself.

Its layout is described in `internal-context/README.md`:

- `vision.md` holds the general idea of the project. It is context, never a requirement.
- `roadmap.md` is a dated log of the work done. Keep it up to date on your own initiative, per commit or per session, without being asked.
- `open-questions.md` holds what the developer parked or sent to the decisions phase, including reminders to give them when that phase starts.
- `requirements-review.md` is the checklist of what the requirements still miss. The developer completes the docs instead of answering point by point: on each review, compare the docs against it and mark what is covered.
- `aptly-api.md` records what the aptly API can and cannot do, per version. Check requirements against it.
- `requirement-keywords.md` lists the BCP 14 keywords.
- `plan/` holds working plans for the current phase; `plan/decisions.md` lists the decisions still to write, in dependency order.
- `milestones/` holds one file per milestone, created only when the developer defines one.

At the start of every session, read `internal-context/README.md`, `vision.md`, `roadmap.md` (starting with its "Where we left off" section), `open-questions.md`, `requirements-review.md` and `plan/decisions.md` before doing any work, so nothing agreed in earlier sessions is lost.

Checking `git status` and `git log` before acting on any request ("Git and Working State" in `AGENTS.md`) also keeps the roadmap in sync with the actual history.

---

_Written by the developer. Reorganized by an AI agent (Claude) at the developer's request: everything that applies to any AI agent was moved to `AGENTS.md`, which this file imports._
