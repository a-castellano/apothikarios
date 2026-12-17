#!/bin/bash
# Creates the GitLab release of a tag with the .deb packages that the
# pipeline of the tag has built. The CI job release runs it, from the root of
# the repository, in every tag v<version>:
#
#   1. It uploads each package to the generic package registry of the
#      project, where it is kept: the artifacts of the jobs expire.
#   2. It creates the release, with the notes of the version in
#      packaging/nfpm/changelog.yaml as its description and a link to each
#      package.
#
# The release is created last, so when an upload fails there is no release
# and the job can be run again. It never changes a release that already
# exists: the job fails then.
#
# The variables CI_* are the ones that GitLab gives to every job.
#
# Written by an AI agent (Claude).

set -euo pipefail

version="${CI_COMMIT_TAG#v}"
project="${CI_API_V4_URL}/projects/${CI_PROJECT_ID}"
changelog="packaging/nfpm/changelog.yaml"

# The notes of the version in the changelog, as a Markdown list: a line that
# follows "- note:" belongs to the note until the key "author".
notes=$(awk -v version="${version}" '
  /^- semver:/ { current = ($3 == version); next }
  !current { next }
  /^ *- note:/ { in_note = 1; bullet = "- "; next }
  /^ *author:/ { in_note = 0; next }
  in_note { sub(/^ +/, ""); print bullet $0; bullet = "  " }
' "${changelog}")
if [[ -z "${notes}" ]]; then
  echo "${changelog} has no notes for the version ${version}" >&2
  exit 1
fi

# json_string prints a text as a JSON string. The notes only need these
# escapes: they have no control characters but the line breaks.
json_string() {
  local text="$1"
  text="${text//\\/\\\\}"
  text="${text//\"/\\\"}"
  text="${text//$'\n'/\\n}"
  printf '"%s"' "${text}"
}

# gitlab sends a request to the API of GitLab with the token of the job, and
# shows the answer of the server when it is an error.
gitlab() {
  curl --silent --show-error --fail-with-body --header "JOB-TOKEN: ${CI_JOB_TOKEN}" "$@"
  echo
}

# Both packages have to exist before anything is uploaded.
packages=()
for architecture in amd64 arm64; do
  package="build/package/apothikarios_${version}_${architecture}.deb"
  if [[ ! -f "${package}" ]]; then
    echo "${package} does not exist" >&2
    exit 1
  fi
  packages+=("${package}")
done

links=""
for package in "${packages[@]}"; do
  name=$(basename "${package}")
  url="${project}/packages/generic/apothikarios/${version}/${name}"
  gitlab --upload-file "${package}" "${url}"
  links+="${links:+,}{\"name\":\"${name}\",\"url\":\"${url}\",\"direct_asset_path\":\"/${name}\",\"link_type\":\"package\"}"
done

gitlab --header "Content-Type: application/json" \
  --data "{\"tag_name\":\"${CI_COMMIT_TAG}\",\"name\":\"${CI_COMMIT_TAG}\",\"description\":$(json_string "${notes}"),\"assets\":{\"links\":[${links}]}}" \
  "${project}/releases"

echo "the release ${CI_COMMIT_TAG} has been created with ${#packages[@]} packages"
