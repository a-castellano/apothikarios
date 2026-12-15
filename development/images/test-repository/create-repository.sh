#!/bin/bash
# Runs once, while the test-repository image is built, as the aptly-api user: imports the
# signing key, creates a local repo and a snapshot for each component and state, publishes
# the "before" state of stable and the only state of testing, and puts the public key where
# aptly serve serves it. See README.md in this directory.
# Written by an AI agent (Claude).

set -euo pipefail

SOURCE_DIR=/tmp/test-repository
PACKAGES="${SOURCE_DIR}/packages"
PUBLIC_DIR=/var/lib/aptly/public
# Primary key ID; gpg signs with its signing subkey.
KEY_ID=3F4AEF2547056F49

# create_snapshot creates the local repo <name>, adds the given files to it and takes the
# snapshot <name> of it.
create_snapshot() {
    local name="$1"
    shift
    aptly repo create "${name}"
    aptly repo add "${name}" "$@"
    aptly snapshot create "${name}" from repo "${name}"
}

# publish publishes the snapshots of main and extra, signed, as the distribution given.
publish() {
    aptly publish snapshot -batch -gpg-key="${KEY_ID}" \
        -architectures=amd64,arm64,source -component=main,extra \
        -distribution="$1" "$2" "$3"
}

gpg --batch --import "${SOURCE_DIR}/keys/test-repository.private.asc"

create_snapshot stable-main-before \
    "${PACKAGES}/nfpm_2.48.0_amd64.deb" "${PACKAGES}/nfpm_2.48.0_arm64.deb" \
    "${PACKAGES}/hello_2.10-5build1_amd64.deb" "${PACKAGES}/hello_2.10-5build1.dsc"
create_snapshot stable-main-after \
    "${PACKAGES}/nfpm_2.49.0_amd64.deb" "${PACKAGES}/nfpm_2.49.0_arm64.deb" \
    "${PACKAGES}/hello_2.10-5build1_amd64.deb" "${PACKAGES}/hello_2.10-5build1.dsc"
create_snapshot stable-extra-before "${PACKAGES}/cowsay_3.03+dfsg2-8build1_all.deb"
create_snapshot stable-extra-after "${PACKAGES}/fortunes-min_1.99.1-9.2_all.deb"
create_snapshot testing-main \
    "${PACKAGES}/hello_2.10-5build1_amd64.deb" "${PACKAGES}/hello_2.10-5build1.dsc"
create_snapshot testing-extra "${PACKAGES}/cowsay_3.03+dfsg2-8build1_all.deb"

publish stable stable-main-before stable-extra-before
publish testing testing-main testing-extra

# The public key, armored, and the same key as the answer of a fake keyserver: gpg --recv-keys
# asks a hkp:// keyserver for /pks/lookup?op=get&..., and aptly serve ignores the query string.
install -m 644 "${SOURCE_DIR}/keys/test-repository.public.asc" "${PUBLIC_DIR}/key.asc"
install -d -m 755 "${PUBLIC_DIR}/pks"
install -m 644 "${SOURCE_DIR}/keys/test-repository.public.asc" "${PUBLIC_DIR}/pks/lookup"

gpgconf --kill gpg-agent
rm -f "${HOME}"/.gnupg/S.* "${HOME}"/.gnupg/*~
