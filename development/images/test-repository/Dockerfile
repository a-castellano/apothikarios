# test-repository, the test repository image for the Apothikarios integration tests: the base
# aptly image with a signed APT repository already published, which the tests mirror.
# Run download-packages.sh before building. See README.md in this directory.
# Written by an AI agent (Claude).
FROM harbor.windmaker.net/services/aptly:1.6.3

# The build context is mounted only while the repository is created, so that the packages
# and the private key are not left in a layer of their own.
# The base image already runs as aptly-api, whose home is /var/lib/aptly-api.
RUN --mount=type=bind,source=.,target=/tmp/test-repository \
    bash /tmp/test-repository/create-repository.sh
