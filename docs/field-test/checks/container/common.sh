# Functions shared by the checks of the field test. They run inside a clean
# Ubuntu 26.04 container, as root, and are sourced by each check.
#
# The container gets, mounted read-only on /input:
#   repo.gpg          the public key of the repository
#   publications      the publications that the repository serves now, one per
#                     line: name prefix distribution components
#
# Written by an AI agent (Claude).

set -euo pipefail

REPO="${REPO:-repo.windmaker.net}"
# APT clients usually use http://. The image has no ca-certificates, so https://
# needs use_https first.
SCHEME="${SCHEME:-http}"
export DEBIAN_FRONTEND=noninteractive

# result prints one line of the result of a check: PASS, FAIL, DIFF, SKIP or
# INFO, followed by a description.
result() {
	printf '%-4s %s\n' "$1" "$2"
}

# published returns success when the publication is served now.
published() {
	awk -v n="$1" '$1 == n { found = 1 } END { exit !found }' /input/publications
}

# publication_field prints a field of a publication: 2 prefix, 3
# distribution, 4 components (comma separated).
publication_field() {
	awk -v n="$1" -v f="$2" '$1 == n { print $f }' /input/publications
}

# uri prints the URI of a publication of the repository.
uri() {
	local prefix
	prefix="$(publication_field "$1" 2)"
	if [ "$prefix" = "." ]; then
		echo "$SCHEME://$REPO"
	else
		echo "$SCHEME://$REPO/$prefix"
	fi
}

# use_https installs ca-certificates from the Ubuntu archive, so that APT can
# check the certificate of the repository, and switches to https://.
use_https() {
	install_ca_certificates
	SCHEME=https
}

# install_ca_certificates installs ca-certificates from the Ubuntu archive, for
# the sources served over https://.
install_ca_certificates() {
	apt-get update -qq >/dev/null 2>&1
	apt-get install -y -qq ca-certificates >/dev/null 2>&1
}

# install_key puts the public key of the repository where APT sources point to.
install_key() {
	install -d -m 0755 /etc/apt/keyrings
	install -m 0644 /input/repo.gpg /etc/apt/keyrings/repo-windmaker.gpg
}

# add_source writes a deb822 source.
# add_source <file name> <URI> <suite> <components> [<extra line>...]
add_source() {
	local file="$1" uri="$2" suite="$3" components="$4"
	shift 4
	{
		echo "Types: deb"
		echo "URIs: $uri"
		echo "Suites: $suite"
		echo "Components: $components"
		echo "Architectures: amd64"
		for line in "$@"; do
			echo "$line"
		done
	} >"/etc/apt/sources.list.d/$file.sources"
}

# add_publication adds a publication of the repository as a source, signed
# with the key of the repository.
add_publication() {
	local name="$1"
	add_source "repo-$name" "$(uri "$name")" "$(publication_field "$name" 3)" \
		"$(publication_field "$name" 4 | tr ',' ' ')" \
		"Signed-By: /etc/apt/keyrings/repo-windmaker.gpg"
}

# apt_update runs apt-get update, prints its errors and warnings, and fails
# when there is any.
apt_update() {
	if ! apt-get update >/tmp/update.log 2>&1; then
		grep -E '^(E|W):' /tmp/update.log || tail -5 /tmp/update.log
		return 1
	fi
	if grep -qE '^(E|W):' /tmp/update.log; then
		grep -E '^(E|W):' /tmp/update.log
		return 1
	fi
}

# apt_update_upstream runs apt-get update with upstream sources added with
# "Trusted: yes", whose missing keys only give warnings: it fails on errors
# only, and on warnings about the repository itself.
apt_update_upstream() {
	apt-get update >/tmp/update.log 2>&1 || true
	if grep -E '^E:' /tmp/update.log || grep -E "^W:.*$REPO" /tmp/update.log; then
		return 1
	fi
}

# index_file prints the path of the Packages index that APT downloaded for a
# site (URI without scheme nor final slash), a suite and a component.
index_file() {
	local site="$1" suite="$2" component="$3"
	apt-get indextargets --format '$(FILENAME) $(SITE) $(RELEASE) $(COMPONENT)' \
		'Created-By: Packages' 'Architecture: amd64' |
		awk -v s="$site" -v r="$suite" -v c="$component" \
			'{ sub(/^[a-z]+:\/\//, "", $2); sub(/\/$/, "", $2) }
			 $2 == s && $3 == r && $4 == c { print $1; exit }'
}

# packages prints "name version architecture" for each package of a Packages
# index, sorted.
packages() {
	local file="$1"
	/usr/lib/apt/apt-helper cat-file "$file" |
		awk '/^Package: /{p=$2} /^Version: /{v=$2} /^Architecture: /{a=$2}
		     /^$/{if (p != "") print p, v, a; p=""} END{if (p != "") print p, v, a}' |
		sort -u
}

# compare_sets compares two package lists and prints the differences.
# compare_sets <label> <ours> <theirs>
compare_sets() {
	local label="$1" ours="$2" theirs="$3"
	local only_ours only_theirs
	only_ours="$(comm -23 "$ours" "$theirs")"
	only_theirs="$(comm -13 "$ours" "$theirs")"
	if [ -z "$only_ours" ] && [ -z "$only_theirs" ]; then
		result PASS "$label: the same $(wc -l <"$ours") packages"
		return
	fi
	result DIFF "$label: $(wc -l <"$ours") packages here, $(wc -l <"$theirs") upstream"
	if [ -n "$only_theirs" ]; then
		echo "     only upstream ($(echo "$only_theirs" | wc -l)):"
		echo "$only_theirs" | head -20 | sed 's/^/       /'
	fi
	if [ -n "$only_ours" ]; then
		echo "     only here ($(echo "$only_ours" | wc -l)):"
		echo "$only_ours" | head -20 | sed 's/^/       /'
	fi
}

# highest prints the highest version of a package in a package list.
highest() {
	local list="$1" name="$2" best="" version
	for version in $(awk -v n="$name" '$1 == n { print $2 }' "$list"); do
		if [ -z "$best" ] || dpkg --compare-versions "$version" gt "$best"; then
			best="$version"
		fi
	done
	echo "$best"
}
