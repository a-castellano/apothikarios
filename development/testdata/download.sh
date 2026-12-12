#!/bin/bash
# Downloads the test data of Apothikarios into development/.testdata/<set>/,
# which Git ignores, and checks every file against the SHA256SUMS stored next
# to this script. The directory is emptied first: the data is downloaded again
# every time (docs/milestones/README.md, rules for every milestone).
# It runs in harbor.windmaker.net/limani/base_curl, as the testdata service of
# development/docker-compose.yml and the testdata job of .gitlab-ci.yml.
# See README.md in this directory.
# Written by an AI agent (Claude).

set -euo pipefail

# The set of test data: a new set is published under a new name and an old
# one is never changed, so that older commits keep passing their tests.
TESTDATA_SET="v1"
TESTDATA_BASE_URL="${TESTDATA_BASE_URL:-https://apothikarios.windmaker.net/testdata}"

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
target="${here}/../.testdata/${TESTDATA_SET}"
rm -rf "${target}"
mkdir -p "${target}"

while read -r sha256 file; do
    [ -n "${file}" ] || continue
    mkdir -p "${target}/$(dirname "${file}")"
    curl -fsSL --retry 3 -o "${target}/${file}" "${TESTDATA_BASE_URL}/${TESTDATA_SET}/${file}"
done < "${here}/SHA256SUMS"

(cd "${target}" && sha256sum --check --quiet "${here}/SHA256SUMS")
echo "Test data ready in development/.testdata/${TESTDATA_SET}"
