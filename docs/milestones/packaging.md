# Packaging

- Order: 18
- Status: Not started

> PENDING: written by an AI agent (Claude) at the developer's request, to be reviewed by the developer.

## Goal

Build the `.deb` package of Apothikarios with nfpm, as [0013](../decisions/0013-code-structure-and-tests.md) says, and add it to the CI pipeline.

## Scope

- The package installs the executable at `/usr/bin/apothikarios` and the schema at `/usr/share/apothikarios/config.schema.json`, and creates no configuration file or directory ([0006](../decisions/0006-locations.md), `REQ-104`).
- The executable is built from `cmd/apothikarios`, with the version injected at build time from the Git tag ([command line](command-line.md)), which is also the version of the package.
- A `Makefile` target builds the executable and the package.
- The CI pipeline builds the package, as [0013](../decisions/0013-code-structure-and-tests.md) says, on every branch, like every other job for now ([index](README.md#rules-for-every-milestone)).
- For now the package is only built: it is not uploaded anywhere.
- Publishing the schema at its versioned URL ([0004](../decisions/0004-configuration-validation-with-json-schema.md)) belongs to the [schema publication](schema-publication.md) milestone. The rest of the release pipeline will be defined once there is a first working version.

## Acceptance criteria

- [ ] The nfpm configuration builds a `.deb` package whose contents are exactly `/usr/bin/apothikarios` and `/usr/share/apothikarios/config.schema.json`.
- [ ] The packaged schema is the same file as the one embedded in the executable.
- [ ] The package installs in a Debian container, and `apothikarios --version` prints the version of the package.
- [ ] The `Makefile` target builds the package inside the development container.
- [ ] The CI pipeline builds the package and passes.
