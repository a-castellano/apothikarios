#!/bin/bash
# Prints the version of Apothikarios for the Git working tree given as the
# first argument, the current directory by default. It is the version of the
# package and the one that --version prints (packaging milestone), and it is
# always a valid Debian version:
#
#   on a tag v<version>             <version>                    0.1.0
#   on a commit after that tag      <version>+git<commits>.<hash> 0.1.0+git3.abc1234
#   in a repository without tags    0.0.0~git<date>.<hash>        0.0.0~git20261213120000.abc1234
#
# Only tags that start with v and a digit count. The date is the date of the
# commit, in UTC, so building the same commit twice gives the same version.
# A working tree with changes to tracked files adds .dirty, and its version
# names the commit even on a tag (<version>+git0.<hash>.dirty), so that it is
# never taken for the release. "~" sorts a development build before any
# release, and "+" sorts a build after a tag after that tag.
#
# Written by an AI agent (Claude).

set -euo pipefail

tree="${1:-.}"

hash=$(git -C "${tree}" rev-parse --short HEAD)

dirty=false
if [[ $(git -C "${tree}" describe --always --dirty) == *-dirty ]]; then
  dirty=true
fi

if tag=$(git -C "${tree}" describe --tags --abbrev=0 --match 'v[0-9]*' 2>/dev/null); then
  commits=$(git -C "${tree}" rev-list --count "${tag}..HEAD")
  if [[ "${commits}" == 0 && "${dirty}" == false ]]; then
    version="${tag#v}"
  else
    version="${tag#v}+git${commits}.${hash}"
  fi
else
  date=$(TZ=UTC git -C "${tree}" log -1 --format=%cd --date=format-local:%Y%m%d%H%M%S)
  version="0.0.0~git${date}.${hash}"
fi

if [[ "${dirty}" == true ]]; then
  version="${version}.dirty"
fi

# A Debian upstream version starts with a digit and holds only alphanumerics
# and . + ~ - (the tag could carry anything after v and its first digit).
if ! [[ "${version}" =~ ^[0-9][A-Za-z0-9.+~-]*$ ]]; then
  echo "the tag ${tag} does not give a valid Debian version: ${version}" >&2
  exit 1
fi

echo "${version}"
