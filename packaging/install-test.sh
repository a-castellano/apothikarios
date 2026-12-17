#!/bin/bash
# Installs the apothikarios package given as the first argument and checks
# that it installs the executable, the schema and the completion scripts,
# creates no configuration, that apothikarios --version prints the version of
# the package (packaging milestone), that the completion works in bash, zsh
# and fish, and that removing the package removes the scripts (shell
# completion milestone). It runs as root in a container of
# harbor.windmaker.net/limani/base: the CI job install_package runs it, and
# locally, from the root of the repository, once make package has built the
# packages:
#
#   podman run --rm -v "$PWD:/src:ro" -w /src harbor.windmaker.net/limani/base \
#     packaging/install-test.sh build/package/apothikarios_<version>_amd64.deb
#
# Written by an AI agent (Claude).

set -euo pipefail

package=$(realpath "$1")

# The scripts that the package installs (decision 0014).
completion_scripts=(
  /usr/share/bash-completion/completions/apothikarios
  /usr/share/zsh/vendor-completions/_apothikarios
  /usr/share/fish/vendor_completions.d/apothikarios.fish
)

# apt-get installs bash-completion, which the package depends on, and dpkg
# would not. zsh and fish are only installed to test their completion.
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -qq -y -o Dpkg::Use-Pty=0 --no-install-recommends "${package}"
if [[ $(dpkg-query --show --showformat='${db:Status-Status}' bash-completion) != installed ]]; then
  echo "the package did not bring bash-completion" >&2
  exit 1
fi
apt-get install -qq -y -o Dpkg::Use-Pty=0 --no-install-recommends zsh fish

version=$(dpkg-query --show --showformat='${Version}' apothikarios)
if [[ "${version}" != "$(dpkg-deb --field "${package}" Version)" ]]; then
  echo "the installed version ${version} is not the version of ${package}" >&2
  exit 1
fi

for file in /usr/bin/apothikarios /usr/share/apothikarios/config.schema.json "${completion_scripts[@]}"; do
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

"$(dirname "$0")/completion-test.zsh" bash zsh fish

apt-get remove -qq -y apothikarios
for file in "${completion_scripts[@]}"; do
  if [[ -e "${file}" ]]; then
    echo "removing the package left ${file}" >&2
    exit 1
  fi
done

echo "the completion works in bash, zsh and fish, and is removed with the package"
