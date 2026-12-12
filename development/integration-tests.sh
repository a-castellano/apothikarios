#!/bin/bash
# Runs the integration tests locally, on the host, against a clean aptly
# (docs/milestones/README.md). It removes every container of the development
# environment and creates them again: the test services keep no data in
# volumes, so aptly starts with nothing created, and podman-compose cannot
# recreate them without recreating the golang container that depends on
# them. It waits for the test data to be downloaded again, and runs a make
# target in the golang container, test_integration by default.
#
#   development/integration-tests.sh            # every test
#   development/integration-tests.sh test_aptly # the tests of one package
#
# A shell open in the golang container is closed when it is recreated.
#
# Written by an AI agent (Claude).

set -euo pipefail

compose=(podman compose -f "$(dirname "$0")/docker-compose.yml")
target="${1:-test_integration}"

"${compose[@]}" down
"${compose[@]}" up -d

# The testdata service deletes development/.testdata/ and downloads it
# again: the tests must not start before it ends.
testdata=$(podman ps -a -q --filter label=com.docker.compose.project=apothikarios --filter label=com.docker.compose.service=testdata)
if [ "$(podman wait "${testdata}")" != "0" ]; then
  echo "the test data could not be downloaded:" >&2
  podman logs "${testdata}" >&2
  exit 1
fi

"${compose[@]}" exec golang make "${target}"
