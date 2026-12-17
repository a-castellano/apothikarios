# 0013. Code structure and tests

- Status: Accepted
- Date: 2026-11-29

## Context

The previous decisions define what Apothikarios reads, writes and talks to: a YAML configuration validated with a JSON Schema ([0001](0001-configuration-file-format.md), [0004](0004-configuration-validation-with-json-schema.md)), a state file and a lock ([0007](0007-state-file-and-lock.md)), a command line interface ([0008](0008-command-line-interface.md)), systemd units ([0009](0009-systemd-integration.md)), webhooks ([0010](0010-webhooks.md)), `.deb` files ([0011](0011-change-detection.md)) and the aptly API ([0012](0012-aptly-api-client.md)). This decision fixes how the code is organized around them, which libraries it uses, and how it is tested.

Apothikarios is written in Go, on top of the developer's [`go-types`](https://git.windmaker.net/a-castellano/go-types) and [`go-services`](https://git.windmaker.net/a-castellano/go-services) libraries. Its code follows domain-driven design, and its tests and tooling follow the other Go projects of the developer, so that they all work the same way. Every Go task runs inside the development container, built from `harbor.windmaker.net/limani/base_golang_1_27`, the same image used in CI and production.

## Decision

### Packages

The code follows domain-driven design. The domain model, in `internal/domain`, is written with the words of the requirements: resource, mirror, local repo, merge, publication, component, snapshot, promotion, retention. It holds the rules of the domain, such as which snapshots a retention keeps, which snapshots a component uses or what a publication should publish, and it depends on no other package of Apothikarios and on no external system. The use cases, in `internal/app`, carry out each command by working with the domain through its ports. The packages of `internal/infra` implement those ports for each external system. Dependencies always point towards the domain.

The module is `github.com/a-castellano/apothikarios`, with these packages:

| Package | Holds |
| ------- | ----- |
| `cmd/apothikarios` | The `main` function: builds the logger and the telemetry, and runs the command line. |
| `internal/cli` | The commands of [0008](0008-command-line-interface.md), their options and their output. |
| `internal/app` | One use case per command, such as maintaining the state or checking the configuration. |
| `internal/domain` | Resources, snapshots and their rules, and the ports (interfaces) that the use cases depend on. |
| `internal/infra/config` | Reading the configuration, validating it with the embedded schema, and creating it with the schema line ([0004](0004-configuration-validation-with-json-schema.md)). |
| `internal/infra/state` | The state file and the lock ([0007](0007-state-file-and-lock.md)). |
| `internal/infra/aptly` | The aptly API client ([0012](0012-aptly-api-client.md)). |
| `internal/infra/debfile` | Reading the name, version and architecture of a `.deb` file and computing its SHA256 ([0011](0011-change-detection.md)). |
| `internal/infra/webhook` | The webhook queue and its delivery ([0010](0010-webhooks.md)). |
| `internal/infra/systemd` | The systemd units ([0009](0009-systemd-integration.md)). |

The use cases only see the ports of `internal/domain`; each package of `internal/infra` implements some of them.

### Libraries

- From [`go-services`](https://git.windmaker.net/a-castellano/go-services): `infra/logger` and `infra/opentelemetry`, for logs, traces and metrics. From [`go-types`](https://git.windmaker.net/a-castellano/go-types): the configuration types of logs and telemetry (`types/slog`, `types/opentelemetry`), read from environment variables. Nothing else from those libraries is used for now.
- `github.com/spf13/cobra`, for the commands and their options.
- `go.yaml.in/yaml/v3`, the maintained continuation of `gopkg.in/yaml.v3`, for the configuration.
- `github.com/santhosh-tekuri/jsonschema/v6`, for validating the configuration against the JSON Schema 2020-12 of [0004](0004-configuration-validation-with-json-schema.md).
- `encoding/json/v2`, from the standard library of Go 1.27, wherever the code of Apothikarios reads or writes JSON, such as the state file and the lock ([0007](0007-state-file-and-lock.md)), the JSON output ([0008](0008-command-line-interface.md)), the webhooks ([0010](0010-webhooks.md)) and the aptly API ([0012](0012-aptly-api-client.md)). The code does not use `encoding/json`.
- No library for `.deb` files: Apothikarios reads the `ar` archive and the `control` file of each package by itself.

The `control` file is inside a compressed archive (`control.tar.gz`, `control.tar.xz` or `control.tar.zst`). The Go standard library only reads gzip, and Debian and Ubuntu packages usually use xz or zstd, so reading them needs `github.com/ulikunitz/xz` and `github.com/klauspost/compress/zstd`. The `ar` archive, the `tar` archive and the `control` file are still read by Apothikarios itself.

Logs, traces and metrics follow the conventions of the project: the tracer and the meter of each package are named after its import path, and every span name matches the `operation` attribute of its log records.

### Unit tests

Unit tests follow the scheme of the developer's other projects:

- Unit tests are in `*_test.go` files, and the tests that need external services are in `*_integration_test.go` files.
- Build tags select what runs: `unit_tests` runs only unit tests, `integration_tests` runs every test, and `<package>_tests` and `<package>_unit_tests` run those of one package. The `Makefile` has a target for each.
- The ports of `internal/domain` are mocked with mocks generated by `go tool mockgen`, so that the use cases are tested without aptly, the file system or the network.

### Integration tests

Integration tests run against real services, started by `development/docker-compose.yml` next to the Go container:

- aptly 1.6.3, serving its API, from an image that the developer builds for it.
- A test APT repository, from an image that the developer builds for it, which the integration tests use as the original repository of their mirrors, so that they never depend on the internet.
- A proxy in front of the aptly API that asks for basic authentication, from an image that the developer builds for it.

The systemd units are not installed in tests: their content is checked as text, since systemd cannot be run reliably inside a container.

### Continuous integration

The pipeline runs on GitLab CI, and the quality of the code is analysed with SonarQube, as in the developer's other projects. The pipeline lints the code, runs the tests, reports their coverage to SonarQube and builds the package. On a tag `v<version>`, once everything else has passed, it also creates the GitLab release of that version, with the packages of every architecture and the notes of the changelog.

### Packaging

Apothikarios is packaged as a `.deb` with nfpm, as the developer's other projects are. The package installs the executable at `/usr/bin/apothikarios`, the schema at `/usr/share/apothikarios/config.schema.json` and the shell completion scripts ([0014](0014-shell-completion.md)), and creates no configuration ([0006](0006-locations.md)).

## Alternatives considered

- A layout by technical concern, such as one package for aptly, one for the configuration and one for the commands, without a domain model of its own. Discarded because the rules of Apothikarios, such as retention, promotion and the choice of snapshots, would be spread over the code that talks to aptly or reads the configuration, and could not be tested on their own.
- The standard `flag` package instead of cobra, dispatching the subcommands by hand. Discarded: cobra is the usual library for commands written as a noun and a verb, and saves code that does not need to be written by hand.
- A library for reading `.deb` files. Discarded: Apothikarios only needs three fields of the `control` file, and reading the `ar` archive and the `control` file is little code.
- Testing against a mocked aptly only. Discarded: the behaviour of aptly, such as its tasks, its errors and its locks, is what Apothikarios depends on most, and only a real aptly shows it.
- Mirroring a public repository in the integration tests. Discarded because the tests would depend on the internet and on a repository that changes.

## Consequences

- Positive: the rules of the domain are written once, in `internal/domain`, with the words of the requirements, and can be tested without aptly or any other external service.
- Positive: the tests and the tooling work as in the developer's other projects: the same test tags, the same `Makefile` targets and the same development container.
- Positive: the use cases can be tested without any external service, through the mocks of the ports.
- Negative: three images have to be built and kept for the integration tests: aptly, the test repository and the basic authentication proxy.
- Negative: the systemd units are only checked as text; whether systemd accepts them is only seen on a real machine.
- Conditions: the files of the images for the integration tests are stored in this repository, in `development/images/`, and the developer builds and publishes the images.

## Considerations

- `home-ip-monitor` installs its executable at `/usr/local/bin`; Apothikarios uses `/usr/bin`, as [0006](0006-locations.md) decided, since it is installed by a package.
