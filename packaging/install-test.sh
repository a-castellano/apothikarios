#!/bin/bash
# Installs the apothikarios package given as the first argument and checks
# that it installs the executable and the schema, creates no configuration,
# and that apothikarios --version prints the version of the package
# (packaging milestone). It runs as root in a container of
# harbor.windmaker.net/limani/base: the CI job install_package runs it, and
# locally, from the root of the repository, once make package has built the
# packages:
#
#   podman run --rm -v "$PWD:/src:ro" -w /src harbor.windmaker.net/limani/base \
#     packaging/install-test.sh build/package/apothikarios_<version>_amd64.deb
#
# Written by an AI agent (Claude).

set -euo pipefail

package="$1"

dpkg --install "${package}"

version=$(dpkg-query --show --showformat='${Version}' apothikarios)
if [[ "${version}" != "$(dpkg-deb --field "${package}" Version)" ]]; then
  echo "the installed version ${version} is not the version of ${package}" >&2
  exit 1
fi

for file in /usr/bin/apothikarios /usr/share/apothikarios/config.schema.json; do
  if [[ ! -f "${file}" ]]; then
    echo "the package did not install ${file}" >&2
    exit 1
  fi
done

if [[ -e /etc/apothikarios ]]; then
  echo "the package created /etc/apothikarios" >&2
  exit 1
fi

output=$(apothikarios --version)
if [[ "${output}" != "apothikarios ${version}" ]]; then
  echo "apothikarios --version printed \"${output}\", not the version of the package, ${version}" >&2
  exit 1
fi

echo "apothikarios ${version} installed, and apothikarios --version prints its version"
