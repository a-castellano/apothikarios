# Schema publication

- Order: 9
- Status: Not started

## Goal

Publish the schema of the configuration on a web server through a CI job, so that every version of it stays available at its own URL ([0004](../decisions/0004-configuration-validation-with-json-schema.md)).

## Scope

- Once the schema of the [configuration schema](configuration-schema.md) milestone exists, a CI job uploads it to a web server.
- The developer sets up the web server, which stores every version of the schema.
- The developer defines in the CI how the schema is uploaded, and then its URL. That URL is the one that the schema line of the [configuration infrastructure](configuration-infrastructure.md) milestone points to.
- The documentation of Apothikarios recommends having the line `# yaml-language-server: $schema=<URL>` at the start of the configuration file, pointing to the schema of the version in use, since Apothikarios only writes it when it creates the file ([0004](../decisions/0004-configuration-validation-with-json-schema.md)).

## Acceptance criteria

- [ ] A schema can be uploaded through the CI job, and a check confirms that it can be downloaded from its URL.
- [ ] The documentation recommends the schema line and gives the URL of the schema of each version.
