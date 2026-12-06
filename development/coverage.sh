#!/bin/bash
# Builds the global coverage report of Apothikarios in cover/coverage.report,
# which SonarQube reads, running every test (integration_tests tag) package by
# package. Generated mocks are left out.
# Written by an AI agent (Claude).

set -euo pipefail

rm -rf cover
mkdir -p cover
echo 'mode: count' >cover/coverage.report

PKG_LIST=$(go list ./... 2>/dev/null | grep -vE "/mocks$" | grep 'a-castellano' || true)

if [ -z "${PKG_LIST}" ]; then
  echo "no Go packages yet: empty coverage report"
  exit 0
fi

for package in ${PKG_LIST}; do
  # The file name keeps the whole package path, so that two packages with the
  # same last element, such as infra/config and a future config, never clash.
  go test --tags=integration_tests -covermode=count -coverprofile "cover/$(echo "${package}" | tr '/' '_').cov" "${package}"
done

for profile in cover/*.cov; do
  tail -q -n +2 "${profile}" >>cover/coverage.report
done

go tool cover -func=cover/coverage.report
go tool cover -html=cover/coverage.report -o coverage.html
