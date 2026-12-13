# Packaging

- Order: 18
- Status: In progress

## Goal

Build the `.deb` package of Apothikarios with nfpm, as [0013](../decisions/0013-code-structure-and-tests.md) says, and add it to the CI pipeline.

## Scope

- The package installs the executable at `/usr/bin/apothikarios` and the schema at `/usr/share/apothikarios/config.schema.json`, and creates no configuration file or directory ([0006](../decisions/0006-locations.md), `REQ-104`).
- The executable is built from `cmd/apothikarios`, with the version injected at build time from the Git tag ([command line](command-line.md)), which is also the version of the package.
- A `Makefile` target builds the executable and the package.
- The CI pipeline builds the package, as [0013](../decisions/0013-code-structure-and-tests.md) says, on every branch, like every other job for now ([index](README.md#rules-for-every-milestone)).
- For now the package is only built: it is not uploaded anywhere.
- Publishing the schema at its versioned URL ([0004](../decisions/0004-configuration-validation-with-json-schema.md)) belongs to the [schema publication](schema-publication.md) milestone. The rest of the release pipeline will be defined once there is a first working version.

The developer settled these points, which the decisions leave open:

- The package is named `apothikarios`, like the executable and its directories.
- The version comes from Git tags written with a `v` prefix, such as `v0.1.0`, which the version of the package drops: `0.1.0`. A commit after a tag carries `<tag>+git<commits>.<hash>`, such as `0.1.0+git3.abc1234`, and a build from a repository without tags carries `0.0.0~git<date>.<hash>`, such as `0.0.0~git20261213120000.abc1234`, so that a development build sorts after its tag and before any later version. `--version` prints the version of the package.
- The schema line that `config init` writes ([0004](../decisions/0004-configuration-validation-with-json-schema.md)) still points to the schema published under the name of the tag ([schema publication](schema-publication.md)): the URL adds the `v` back to the version of a tagged build, such as `v0.1.0.schema.json`, and every development build points to `dev.schema.json`.
- The package is built for `amd64` and `arm64`.
- The installation test runs in a container of the developer's base image, `harbor.windmaker.net/limani/base`, which is based on Ubuntu, instead of a Debian one.
- The package ships a changelog, kept by hand in the repository, whose first entry is `0.1.0`, "First release". nfpm installs it at `/usr/share/doc/apothikarios/changelog.Debian.gz`.

## Acceptance criteria

- [ ] The nfpm configuration builds a `.deb` package whose contents are exactly `/usr/bin/apothikarios`, `/usr/share/apothikarios/config.schema.json` and `/usr/share/doc/apothikarios/changelog.Debian.gz`.
- [ ] The packaged schema is the same file as the one embedded in the executable.
- [ ] Packages are built for `amd64` and `arm64`, each with an executable for its architecture.
- [ ] Tests check the version of a tagged build, of a build after a tag, and of a build without tags, and that it is a valid Debian version.
- [ ] Tests check that the schema line of a tagged build points to `v<version>.schema.json`, and that of every development build to `dev.schema.json`.
- [ ] The package installs in a container of `harbor.windmaker.net/limani/base`, and `apothikarios --version` prints the version of the package.
- [ ] The `Makefile` target builds the package inside the development container.
- [ ] The CI pipeline builds the package and passes.
