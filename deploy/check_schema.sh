#!/bin/bash
# Downloads the published schema of the configuration from its URL and checks
# that it is byte for byte the one in the repository: dev.schema.json from
# develop, <tag>.schema.json from a tag. SCHEMA_BASE_URL is the URL of the web
# server, without a trailing slash. Run from the root of the repository.
# Written by an AI agent (Claude).

set -euo pipefail

name="${CI_COMMIT_TAG:-dev}"
url="${SCHEMA_BASE_URL}/${name}.schema.json"

curl --fail --silent --show-error "${url}" | cmp - internal/infra/config/config.schema.json

echo "${url} serves internal/infra/config/config.schema.json"
