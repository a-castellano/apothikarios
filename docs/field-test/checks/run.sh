#!/bin/bash
# Runs the checks of the Apothikarios field test against repo.windmaker.net,
# each in a clean Ubuntu 26.04 container started with podman.
#
# Usage: run.sh [<check>...]
#   checks: signatures, mirrors, security, history, install, stages; without
#   arguments, every one.
#
# Environment:
#   REPO         the repository, repo.windmaker.net by default
#   IMAGE        the image, docker.io/library/ubuntu:resolute by default
#   STATE_DIR    where the output of each run is kept, to compare the stages
#                with the previous run; ~/.local/state/apothikarios-field-test
#                by default
#
# Written by an AI agent (Claude).

set -euo pipefail

REPO="${REPO:-repo.windmaker.net}"
IMAGE="${IMAGE:-docker.io/library/ubuntu:resolute}"
STATE_DIR="${STATE_DIR:-$HOME/.local/state/apothikarios-field-test}"
HERE="$(cd "$(dirname "$0")" && pwd)"

# name prefix distribution components, as in the configuration of the test.
# Components * are read from the Release file of the publication, for a
# publication whose components change during a scenario.
PUBLICATIONS='
any                .                  any               main
golang             golang             resolute          golang
percona            percona            resolute          percona-mysql
percona-valkey     percona-valkey     resolute          main
docker             docker             resolute          main
caddy              caddy              any               main
nodejs             nodejs             any               main
ubuntu-security    ubuntu             resolute-security main
lab                lab                resolute          latest,testing,stable
lab-security       lab-security       resolute-security pre,pro
lab-nodejs         lab-nodejs         any               main
lab-security-daily lab-security-daily resolute-security main
lab-safepoint      lab-safepoint      resolute          *
security-history   security-history   resolute-security main
php                php                resolute          main
'

input="$(mktemp -d)"
trap 'rm -rf "$input"' EXIT
mkdir -p "$STATE_DIR"
run_id="$(date -u +%Y%m%dT%H%M%SZ)"

# The key of the repository, and the publications that it serves now.
curl -fsS -o "$input/repo.gpg" "https://$REPO/WINDMAKER-GPG-KEY.pub"
while read -r name prefix suite components; do
	[ -z "$name" ] && continue
	base="https://$REPO"
	[ "$prefix" != "." ] && base="$base/$prefix"
	if curl -fsS -o "$input/release" "$base/dists/$suite/InRelease" 2>/dev/null ||
		curl -fsS -o "$input/release" "$base/dists/$suite/Release" 2>/dev/null; then
		if [ "$components" = "*" ]; then
			components="$(awk '/^Components: /{ $1 = ""; sub(/^ /, ""); gsub(/ /, ","); print; exit }' "$input/release")"
		fi
		echo "$name $prefix $suite $components" >>"$input/publications"
	else
		echo "SKIP $name is not published yet"
	fi
done <<<"$PUBLICATIONS"
touch "$input/publications"

# container runs a script of container/ in a new container.
container() {
	podman run --rm -e REPO="$REPO" \
		-v "$HERE/container:/checks:ro" -v "$input:/input:ro" \
		"$IMAGE" bash "/checks/$1" "${@:2}"
}

check_signatures() {
	container signatures.sh with-key
	container signatures.sh without-key
	container signatures.sh unsigned
	container signatures.sh https
}

check_mirrors() {
	container mirrors.sh
}

check_security() {
	container security.sh index
	local original repo
	original="$(container security.sh upgradable original)"
	repo="$(container security.sh upgradable repo)"
	if grep -qE '^(FAIL|SKIP)' <<<"$repo"; then
		echo "$repo"
		return
	fi
	if [ "$original" = "$repo" ]; then
		echo "PASS ubuntu-security: the same $(echo "$original" | grep -c .) upgrades as with security.ubuntu.com"
	else
		echo "DIFF ubuntu-security: the upgrades differ from those with security.ubuntu.com"
		# diff exits with 1 when the lists differ, which pipefail and errexit would
		# turn into the end of the run, without the checks that follow.
		{ diff <(echo "$original") <(echo "$repo") || true; } | sed 's/^/     /' | head -40
	fi
}

check_history() {
	container history.sh
}

check_install() {
	container install.sh \
		"any:apothikarios:apothikarios --version" \
		"caddy:caddy:caddy version" \
		"nodejs:nodejs:node --version" \
		"golang:golang-go:go version"
}

# check_stages compares what each stage offers with the previous run: when a
# component changes, the component promoted from it must offer what that
# component offered before.
check_stages() {
	local output previous="$STATE_DIR/stages.last"
	output="$(container stages.sh)"
	echo "$output" | grep -v '^STAGE '
	echo "$output" | grep '^STAGE ' | sed 's/^STAGE /INFO stage /'
	echo "$output" | grep '^STAGE ' >"$STATE_DIR/stages.$run_id"
	if [ -f "$previous" ]; then
		promotion lab latest testing "$previous" "$STATE_DIR/stages.$run_id"
		promotion lab testing stable "$previous" "$STATE_DIR/stages.$run_id"
		promotion lab-security pre pro "$previous" "$STATE_DIR/stages.$run_id"
		promotion lab-safepoint latest stable "$previous" "$STATE_DIR/stages.$run_id"
		pinned lab-safepoint safepoint "$previous" "$STATE_DIR/stages.$run_id"
	else
		echo "INFO stages: no previous run to compare the promotions with"
	fi
	cp "$STATE_DIR/stages.$run_id" "$previous"
}

# promotion <publication> <from> <to> <previous> <current>
promotion() {
	local name="$1" from="$2" to="$3" before="$4" now="$5"
	digest() { awk -v n="$name" -v c="$2" '$2 == n && $3 == c { print $4 }' "$1"; }
	local from_before from_now to_before to_now
	from_before="$(digest "$before" "$from")"
	from_now="$(digest "$now" "$from")"
	to_before="$(digest "$before" "$to")"
	to_now="$(digest "$now" "$to")"
	if [ -z "$from_before" ] || [ -z "$from_now" ]; then
		echo "SKIP $name: $from is not in both runs"
	elif [ "$from_before" = "$from_now" ]; then
		if [ "$to_before" = "$to_now" ]; then
			echo "PASS $name: $from did not change, and neither did $to"
		else
			echo "FAIL $name: $to changed while $from did not"
		fi
	elif [ "$to_now" = "$from_before" ]; then
		echo "PASS $name: $from changed, and $to now offers what $from offered before"
	else
		echo "DIFF $name: $from changed, but $to does not offer what $from offered in the previous run; $from may have changed more than once since then: check the publication.updated webhooks"
	fi
}

# pinned <publication> <component> <previous> <current>: a pinned component
# offers the same packages in both runs.
pinned() {
	local name="$1" component="$2" before now
	before="$(awk -v n="$name" -v c="$component" '$2 == n && $3 == c { print $4 }' "$3")"
	now="$(awk -v n="$name" -v c="$component" '$2 == n && $3 == c { print $4 }' "$4")"
	if [ -z "$before" ] || [ -z "$now" ]; then
		echo "SKIP $name: $component is not in both runs"
	elif [ "$before" = "$now" ]; then
		echo "PASS $name: $component, which is pinned, did not change"
	else
		echo "FAIL $name: $component changed, although it is pinned"
	fi
}

checks=("$@")
[ ${#checks[@]} -eq 0 ] && checks=(signatures mirrors security history install stages)
echo "INFO run $run_id against $REPO with $IMAGE"
for check in "${checks[@]}"; do
	echo "== $check"
	"check_$check"
done 2>&1 | tee "$STATE_DIR/run.$run_id.log"
