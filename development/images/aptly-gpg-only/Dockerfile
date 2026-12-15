# aptly-gpg-only, the aptly test image for the Apothikarios integration tests: the base aptly
# image plus two fixed GPG signing keys. See README.md in this directory.
# Written by an AI agent (Claude).
FROM harbor.windmaker.net/services/aptly:1.6.3

COPY --chown=aptly-api:aptly-api keys/ /tmp/keys/
COPY --chown=aptly-api:aptly-api gpg-agent.conf /tmp/gpg-agent.conf

# The base image already runs as aptly-api, whose home is /var/lib/aptly-api.
RUN set -eu; \
    install -d -m 700 /var/lib/aptly-api/.gnupg /var/lib/aptly-api/keyrings; \
    install -m 600 /tmp/gpg-agent.conf /var/lib/aptly-api/.gnupg/gpg-agent.conf; \
    gpg --batch --import /tmp/keys/signing-nopass.private.asc /tmp/keys/signing-pass.private.asc; \
    gpg --batch --no-default-keyring --keyring /var/lib/aptly-api/keyrings/signing-pass.gpg \
        --import /tmp/keys/signing-pass.public.asc; \
    install -m 600 /tmp/keys/signing-pass.passphrase /var/lib/aptly-api/signing-pass.passphrase; \
    gpgconf --kill gpg-agent; \
    rm -f /var/lib/aptly-api/.gnupg/S.* /var/lib/aptly-api/.gnupg/*~ /var/lib/aptly-api/keyrings/*~; \
    rm -rf /tmp/keys /tmp/gpg-agent.conf
