# Schema publication

- Order: 9
- Status: In progress

## Goal

Publish the schema of the configuration on a web server through a CI job, so that every version of it stays available at its own URL ([0004](../decisions/0004-configuration-validation-with-json-schema.md)).

## Scope

- Once the schema of the [configuration schema](configuration-schema.md) milestone exists, a CI job uploads it to a web server.
- The developer sets up the web server, which stores every version of the schema.
- The developer defines in the CI how the schema is uploaded, and then its URL. That URL is the one that the schema line of the [configuration infrastructure](configuration-infrastructure.md) milestone points to.
- The documentation of Apothikarios recommends having the line `# yaml-language-server: $schema=<URL>` at the start of the configuration file, pointing to the schema of the version in use, since Apothikarios only writes it when it creates the file ([0004](../decisions/0004-configuration-validation-with-json-schema.md)).

The developer settled how the schema is published:

- The web server is `https://apothikarios.windmaker.net`. The CI uploads the schema with rsync over SSH, with the connection settings and the SSH key encrypted in the repository with git-crypt ([`deploy/README.md`](../../deploy/README.md)).
- The schema of a version is published at `https://apothikarios.windmaker.net/<tag>.schema.json`, named after the Git tag of the version, such as `v1.2.0.schema.json`, and is never overwritten once uploaded. The schema of `develop` is published at `https://apothikarios.windmaker.net/dev.schema.json`.
- Only tags and `develop` publish the schema, after every test has passed; the branch of this milestone also publishes `dev.schema.json` until the milestone is done.
- Until the manual of the [documentation](documentation.md) milestone exists, the recommendation of the schema line and the URL of each version are given in a section of the `README.md`.

## Acceptance criteria

- [ ] A schema can be uploaded through the CI job, and a check confirms that it can be downloaded from its URL.
- [ ] The documentation recommends the schema line and gives the URL of the schema of each version.
