#!/bin/bash
# Prints what a review of the field test looks at on repo.windmaker.net since a
# given time: the executions of the timer, what aptly holds, the webhooks
# received and the disk used. It changes nothing.
#
# Runs on the server, as ventus, which can use sudo. From another machine:
#   ssh ventus@repo.windmaker.net bash -s 2026-12-13 13:00 < docs/field-test/checks/review-server.sh
#
# The time is local time, in any format that date -d accepts. ssh joins the
# arguments with spaces, so every argument is taken as part of the time.
#
# Written by an AI agent (Claude).

set -uo pipefail

since="$*"
[ -n "$since" ] || { echo "usage: review-server.sh <since>" >&2; exit 2; }
# date -u would also read the time as UTC: read it in local time first.
since_utc="$(date -u -d "@$(date -d "$since" +%s)" +%Y-%m-%dT%H:%M:%SZ)"
section() { printf '\n==== %s\n' "$1"; }

section "machine"
date
uptime
apothikarios --version
aptly version
systemctl is-active aptly-api caddy | paste -sd' '
systemctl --user list-timers apothikarios.timer --no-pager | head -2

section "executions of the timer since $since"
journal="$(journalctl --user -u apothikarios.service --since "$since" -o cat --no-pager)"
echo "started:  $(grep -c '^Starting apothikarios.service' <<<"$journal")"
echo "finished: $(grep -c '^Finished apothikarios.service' <<<"$journal")"
echo "failed:   $(grep -c 'Failed with result' <<<"$journal")"
grep -E 'Main process exited|Failed with result' <<<"$journal" | sort | uniq -c
echo "-- report lines, by kind"
grep -oE '^(to create|done|failed|blocked|waiting|warning|would do): [a-z_.]+|^nothing to do|^aptly database has been cleaned up|^timer: .*' <<<"$journal" | sort | uniq -c
echo "-- failed, blocked and warning lines"
grep -E '^(failed|blocked|warning):' <<<"$journal" | sort | uniq -c
echo "-- error records"
grep '"level":"ERROR"' <<<"$journal" | jq -r '[.time, .msg, .error // ""] | @tsv' 2>/dev/null | cut -c1-300
echo "-- changes made"
journalctl --user -u apothikarios.service --since "$since" -o short-iso --no-pager | grep -E ' (done|failed): ' | cut -c1-250

section "longest executions since $since, with the time they ended"
# systemd writes the wall clock time as "12.780s", "1min 2.345s" or
# "1h 2min 3.456s": it is turned into seconds to sort it.
journalctl --user -u apothikarios.service --since "$since" -o short-iso --no-pager |
	sed -nE 's/^([^ ]+) .* over (.*) wall clock time.*/\1\t\2/p' |
	awk -F'\t' '{
		seconds = 0
		n = split($2, part, " ")
		for (i = 1; i <= n; i++) {
			value = part[i] + 0
			if (part[i] ~ /ms$/) seconds += value / 1000
			else if (part[i] ~ /us$/) seconds += value / 1000000
			else if (part[i] ~ /min$/) seconds += value * 60
			else if (part[i] ~ /h$/) seconds += value * 3600
			else seconds += value
		}
		printf "%10.3fs  %s\n", seconds, $1
	}' | sort -n | tail -3

section "state check"
apothikarios state check
echo "exit code: $?"

section "mirrors"
for name in $(apothikarios mirror list --output json | jq -r '.result[].name'); do
	apothikarios mirror inspect "$name" | grep -vE '^(archive URL|distribution|components|architectures|download sources):'
	echo
done

section "local repos"
for name in $(apothikarios local-repo list --output json | jq -r '.result[].name'); do
	apothikarios local-repo inspect "$name"
	echo
done

section "merges"
for name in $(apothikarios merge list --output json | jq -r '.result[].name'); do
	apothikarios merge inspect "$name"
	echo
done

section "publications"
for name in $(apothikarios publication list --output json | jq -r '.result[].name'); do
	apothikarios publication inspect "$name" | sed '/^as configuration:/,$d'
	echo
done

section "webhooks since $since"
webhooks="$(sudo cat /var/log/caddy/webhooks.log | jq -c --arg since "$since_utc" '
	select(.request.uri == "/apothikarios") | .request_body | fromjson
	| select(.timestamp >= $since)')"
echo "received: $(grep -c . <<<"$webhooks")"
jq -r '.event' <<<"$webhooks" | sort | uniq -c
echo "-- failures"
jq -r 'select(.event | test("_failed$|^execution.aborted$")) | [.timestamp, .event, (.resource.name // "-"), .details.error] | @tsv' <<<"$webhooks"
echo "-- snapshots, merges and publications"
jq -r 'select(.event | test("^(snapshot|merge|publication)\\.")) |
	[.timestamp, .event, .resource.type + " " + .resource.name,
	 (.details.snapshot // ""),
	 (if .details.packages then "+\(.details.packages.added | length) -\(.details.packages.removed | length)" else "" end),
	 (if .details.components then (.details.components | to_entries | map("\(.key)=\(.value)") | join(" ")) else "" end)] | @tsv' <<<"$webhooks"
echo "-- mirror updates"
jq -r 'select(.event == "mirror.updated") | [.timestamp, .resource.name] | @tsv' <<<"$webhooks"

section "disk"
for dir in /var/lib/aptly /var/lib/aptly/db /var/lib/aptly/pool /var/lib/aptly/public; do
	sudo du -sh "$dir" 2>/dev/null
done
df -h / | tail -1
