# Αποθηκάριος

The development of this project (pipelines, issues, etc.) should be followed directly on the [actual repo site](https://git.windmaker.net/a-castellano/apothikarios) rather than on GitHub, which only hosts a mirror.

![The Go gopher in a lab coat stacking building blocks inside a vast warehouse of glass jars, each holding blocks under a clock and a date label, connected by brass pipes](docs/media/apothikarios.jpg)

Αποθηκάριος (apothikarios, Greek for "storekeeper") aims to be a utility for managing [aptly](https://www.aptly.info/) mirrors, local repos, snapshots and publications, with declarative config, update schedules, automatic publications and improved management of aptly resources.

## Project definition

The project is in its definition phase. Requirements and design decisions are written down before any implementation starts:

- [Requirements](docs/requirements/)
- [Design decisions](docs/decisions/)
- [Milestones](docs/milestones/)

## Configuration schema

The configuration file is checked against a [JSON Schema](https://json-schema.org/), which is published for each version of Apothikarios at:

```text
https://apothikarios.windmaker.net/<version>.schema.json
```

where `<version>` is the Git tag of the version, such as `v1.2.0`. The schema of the `develop` branch, which changes with it, is published at `https://apothikarios.windmaker.net/dev.schema.json`.

Keep this line at the start of the configuration file, pointing to the schema of the version in use, so that editors that use `yaml-language-server` check the file while you write it:

```yaml
# yaml-language-server: $schema=https://apothikarios.windmaker.net/<version>.schema.json
```

Apothikarios writes this line only when it creates the configuration file. After an upgrade, change the version in the line yourself.

## Credits

The header image was generated with AI (ChatGPT). It features an adaptation of the Go gopher. The original Go gopher was designed by [Renée French](https://reneefrench.blogspot.com/) and is licensed under the [Creative Commons Attribution 4.0 International License](https://creativecommons.org/licenses/by/4.0/) (see [The Go Gopher](https://go.dev/blog/gopher)). The gopher in the header image has been modified from the original design.

---

_The structure, the Configuration schema section and the Credits section of this README were written by an AI agent (Claude), the Configuration schema section from the developer's answers; the description and the mirror notice were dictated by the developer and proofread by an AI agent (Claude)._
