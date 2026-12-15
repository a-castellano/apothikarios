# Check: the publications that merge several snapshots of a mirror with
# no_remove, so that they keep the versions that their upstream repository
# replaces: security-history and php. Each one must offer every package that
# its upstream repository lists, and it may offer more: the versions that the
# upstream repository listed in the earlier snapshots of the mirror. Upstream
# repositories are added with "Trusted: yes", since only their package lists
# are compared here.
#
# Written by an AI agent (Claude).

. /checks/common.sh

# publication, its component, the upstream URI, suite and component, and a
# package whose versions are printed.
TABLE='
security-history main http://security.ubuntu.com/ubuntu resolute-security main -
php              main https://packages.sury.org/php     resolute          main php8.5-cli
'

site() { echo "$1" | sed -E 's|^https?://||; s|/$||'; }

# Some upstream repositories are only served over https://.
install_ca_certificates
install_key
while read -r name _ up_uri up_suite up_component _; do
	[ -z "$name" ] && continue
	# The image already has the Ubuntu security pocket among its sources.
	[ "$up_uri" = "http://security.ubuntu.com/ubuntu" ] ||
		add_source "upstream-$name" "$up_uri" "$up_suite" "$up_component" "Trusted: yes"
	published "$name" && add_publication "$name"
done <<<"$TABLE"
apt_update_upstream || { result FAIL "apt-get update"; exit 1; }

# several prints how many package names have more than one version in a list.
several() {
	awk '{ n[$1]++ } END { for (p in n) if (n[p] > 1) c++; print c + 0 }' "$1"
}

compare_history() {
	local name="$1" component="$2" up_uri="$3" up_suite="$4" up_component="$5" main="$6"
	local suite ours theirs missing extra
	if ! published "$name"; then
		result SKIP "$name is not published yet"
		return
	fi
	suite="$(publication_field "$name" 3)"
	ours="/tmp/$name.ours"
	theirs="/tmp/$name.theirs"
	packages "$(index_file "$(site "$(uri "$name")")" "$suite" "$component")" >"$ours"
	packages "$(index_file "$(site "$up_uri")" "$up_suite" "$up_component")" >"$theirs"
	missing="$(comm -13 "$ours" "$theirs")"
	extra="$(comm -23 "$ours" "$theirs")"
	result INFO "$name: $(wc -l <"$ours") packages here, $(several "$ours") names with more than one version; $(wc -l <"$theirs") upstream, $(several "$theirs") names with more than one version"
	if [ -z "$missing" ]; then
		result PASS "$name: every package upstream, and $(echo -n "$extra" | grep -c .) versions that upstream no longer lists"
	else
		# An upstream release after the latest snapshot of the mirror.
		result DIFF "$name: $(echo "$missing" | wc -l) packages upstream that it does not offer"
		echo "$missing" | head -20 | sed 's/^/       /'
	fi
	if [ -n "$extra" ]; then
		echo "     only here, first 10:"
		echo "$extra" | head -10 | sed 's/^/       /'
	fi
	if [ "$main" != "-" ]; then
		result INFO "$name: $main $(awk -v n="$main" '$1 == n { print $2 }' "$ours" | sort -V | paste -sd' ') here, $(awk -v n="$main" '$1 == n { print $2 }' "$theirs" | sort -V | paste -sd' ') upstream"
	fi
}

while read -r name component up_uri up_suite up_component main; do
	[ -z "$name" ] && continue
	compare_history "$name" "$component" "$up_uri" "$up_suite" "$up_component" "$main"
done <<<"$TABLE"
