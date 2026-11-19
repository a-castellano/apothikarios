# Design decisions

This directory records the design decisions of Apothikarios, one decision per file, following the Architecture Decision Record (ADR) format. Each decision answers how something will be built, starting from the [requirements](../requirements/), which say what Apothikarios must do.

## How decisions are written

- Each decision lives in its own file, named `NNNN-short-title.md`, where `NNNN` is the next free number. Numbers are never reused.
- Each file follows the same sections: status, context, decision, alternatives and consequences. [0001](0001-configuration-file-format.md) can be copied as a starting point.
- The context cites the requirements that motivate the decision by their identifier, such as `REQ-009`.
- A decision has one of these statuses:
  - Proposed: written, but not agreed yet. It can still change.
  - Accepted: agreed. From then on, it is not edited.
  - Superseded by `NNNN`: replaced by a later decision. It stays in the directory, so the history of why things changed is not lost.
- To change an accepted decision, a new decision is written that supersedes it, and the old one is marked as superseded.

## Index

| Number | Title | Status |
| --- | --- | --- |
| [0001](0001-configuration-file-format.md) | Configuration file format | Proposed |

---

_Decisions in this directory are written by the developer. This index, its instructions and the empty template in 0001 were written by an AI agent (Claude) at the developer's request._
