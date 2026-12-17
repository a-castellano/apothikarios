# Design decisions

This directory records the design decisions of Apothikarios, one decision per file, following the Architecture Decision Record (ADR) format. Each decision answers how something will be built, starting from the [requirements](../requirements/), which say what Apothikarios must do.

## Index

| Number                                    | Title                     | Status   |
| ----------------------------------------- | ------------------------- | -------- |
| [0001](0001-configuration-file-format.md) | Configuration file format | Accepted |
| [0002](0002-configuration-schema.md) | Configuration schema | Accepted |
| [0003](0003-schedule-syntax.md) | Schedule syntax | Accepted |
| [0004](0004-configuration-validation-with-json-schema.md) | Configuration validation with JSON Schema | Accepted |
| [0005](0005-snapshot-naming.md) | Snapshot naming | Accepted |
| [0006](0006-locations.md) | Locations | Accepted |
| [0007](0007-state-file-and-lock.md) | State file and lock | Accepted |
| [0008](0008-command-line-interface.md) | Command line interface | Accepted |
| [0009](0009-systemd-integration.md) | systemd integration | Accepted |
| [0010](0010-webhooks.md) | Webhooks | Accepted |
| [0011](0011-change-detection.md) | Change detection | Accepted |
| [0012](0012-aptly-api-client.md) | aptly API client | Accepted |
| [0013](0013-code-structure-and-tests.md) | Code structure and tests | Accepted |
| [0014](0014-shell-completion.md) | Shell completion | Accepted |

---

_Decisions in this directory are written by the developer. This index was written by an AI agent (Claude) at the developer's request, and 0001 started from an example written by an AI agent (Claude) that the developer then reworked and adopted. In 0002, the section skeleton, the general rules, the GPG keys section and the description of the local repo and mirror fields, the description and example of the merge fields, the proposals for publications, webhooks, the API, the state file and the execution schedule, the context, the alternatives considered and the consequences, were written by an AI agent (Claude) from the developer's choices and the discussions with the developer. 0003 to 0014 were written by an AI agent (Claude) from the developer's answers, and the snapshot names in the examples of 0002 were updated by an AI agent (Claude) to follow 0005. The command names, the requirement identifiers and the passages about Apothikarios writing to the configuration file in 0001 to 0007 were updated by an AI agent (Claude) at the developer's request, and so were the links to `go-types` and `go-services` in 0013 and the key IDs of armored verification keys in 0002, the handling of a `.deb` file with an error in 0011, aligned with `REQ-098`, the question to remove resources missing from the configuration in 0008, the events of removed resources in 0010, the schema line, which Apothikarios writes only when it creates the configuration file, in 0001, 0004, 0008 and 0013, the use of `encoding/json/v2` in 0013, the images for the integration tests in 0013 (three, with their files stored in `development/images/`), the `resource` of the events of verification keys in 0010, and the developer's answers on the domain in 0002 (the start of a promoted component, the discrepancy of a publication's components and the retention with snapshots that cannot be removed) and in 0011 (two conflicting files of a local repo directory). The answers of a database held by another process in 0012 were updated by an AI agent (Claude) at the developer's request, from the behaviour of aptly 1.6.3 and the developer's answer in the aptly API client milestone. The `mirror update` command in 0008, and how its updates are recorded in the state file in 0007, were added by an AI agent (Claude) from the developer's answers (`REQ-105`, `REQ-106`), and so were the snapshots of a resource missing from the configuration in 0005, 0008 and 0010 (`REQ-107`). The level of the records of a snapshot name that is taken in 0005, `debug` as decision 0008 says, was corrected by an AI agent (Claude) at the developer's request. The GitLab release of each tag, in 0013, was written down by an AI agent (Claude) from the developer's answer._
