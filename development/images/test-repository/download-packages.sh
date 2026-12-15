#!/bin/bash
# Downloads the packages of the test-repository image into packages/, next to this script,
# and checks their SHA-256 checksums. packages/ is git-ignored: the packages are never added
# to the repository. Files already downloaded with the right checksum are not downloaded again.
# See README.md in this directory.
# Written by an AI agent (Claude).

set -euo pipefail

NFPM_RELEASES="https://github.com/goreleaser/nfpm/releases/download"
UBUNTU_POOL="http://archive.ubuntu.com/ubuntu/pool"

# One line per file: its SHA-256 checksum and its URL. The file name is the last part of the URL.
PACKAGES="
787af76e172dd5fc7cedf4d7c5a090a2f62be9001557a4db1103e270f90ddefd ${NFPM_RELEASES}/v2.48.0/nfpm_2.48.0_amd64.deb
8e9cd8b4ed372a5e8af555a997dfe5e111cb6c7d4d757fd0a0368a35ad84a9b0 ${NFPM_RELEASES}/v2.48.0/nfpm_2.48.0_arm64.deb
45650c5f6109685436fa6ba91958eb93e09a899bb0d65dd5b7c3c66020c056d2 ${NFPM_RELEASES}/v2.49.0/nfpm_2.49.0_amd64.deb
f6c77951e74a267fade0c6a14fa66eee35a750cd23da483e39d2e92a6b307527 ${NFPM_RELEASES}/v2.49.0/nfpm_2.49.0_arm64.deb
b6e9bef3c865aa17757cd9ffa820c05a37833f8a6b58287afc9f32dedb345965 ${UBUNTU_POOL}/main/h/hello/hello_2.10-5build1_amd64.deb
d74a52e24620ef56d995c6ee985076f8196a44d2b40ffa7e339113bddba0f65f ${UBUNTU_POOL}/main/h/hello/hello_2.10-5build1.dsc
31e066137a962676e89f69d1b65382de95a7ef7d914b8cb956f41ea72e0f516b ${UBUNTU_POOL}/main/h/hello/hello_2.10.orig.tar.gz
4ea69de913428a4034d30dcdcb34ab84f5c4a76acf9040f3091f0d3fac411b60 ${UBUNTU_POOL}/main/h/hello/hello_2.10.orig.tar.gz.asc
6d88d84b14fad047e693df6937efb714be562fe4c34acd5e622c710fdc221061 ${UBUNTU_POOL}/main/h/hello/hello_2.10-5build1.debian.tar.xz
8b20388677e978fe2c2f77d921919c3f93f0571e8baa07bf5e44563eb4ece974 ${UBUNTU_POOL}/universe/c/cowsay/cowsay_3.03+dfsg2-8build1_all.deb
ad4a355f6b64d8b978a2fd9b101ec7c69035e2a43d867647a00e58f504250bb4 ${UBUNTU_POOL}/universe/f/fortune-mod/fortunes-min_1.99.1-9.2_all.deb
"

dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/packages"
mkdir -p "${dir}"

while read -r sha256 url; do
    [ -n "${url}" ] || continue
    file="${dir}/${url##*/}"
    if [ -f "${file}" ] && echo "${sha256}  ${file}" | sha256sum --check --status; then
        continue
    fi
    echo "Downloading ${url}"
    curl -fsSL -o "${file}.part" "${url}"
    mv "${file}.part" "${file}"
    echo "${sha256}  ${file}" | sha256sum --check --quiet
done <<< "${PACKAGES}"

echo "Packages ready in ${dir}"
