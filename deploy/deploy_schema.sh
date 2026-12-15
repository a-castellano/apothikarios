#!/bin/bash
# Uploads the schema of the configuration to the web server that publishes it:
# as dev.schema.json from develop and as <tag>.schema.json from a tag. A
# versioned schema is never overwritten once uploaded. The connection settings
# come from deploy/ci.env, decrypted with git-crypt (see deploy/README.md).
# Run from the root of the repository.
# Written by the developer; the versioned names, the host key check and the
# strict mode were added by an AI agent (Claude).

set -euo pipefail

source deploy/ci.env

name="${CI_COMMIT_TAG:-dev}"

options=(--archive --verbose)
if [[ -n "${CI_COMMIT_TAG:-}" ]]; then
    options+=(--ignore-existing)
fi

rsync "${options[@]}" \
    -e "ssh -p ${SSH_PORT} -o StrictHostKeyChecking=yes -o UserKnownHostsFile=deploy/known_hosts -i deploy/ssh_key" \
    internal/infra/config/config.schema.json \
    "${SSH_USER}@${SSH_HOST}:${REMOTE_PATH}/${name}.schema.json"
