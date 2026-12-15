# Check: the publications copied from packages.windmaker.net. Each one has the
# same packages as its upstream repository, and the same highest version of its
# main packages. Upstream repositories are added with "Trusted: yes", since
# only their package lists are compared here.
#
# Usage: mirrors.sh [<publication>...]; without arguments, every one.
#
# Written by an AI agent (Claude).

. /checks/common.sh

# publication, its component, the upstream URI, suite and component, and the
# main packages whose versions are printed.
TABLE='
any            main          http://packages.windmaker.net                               any         main   apothikarios,caddy,nfpm
golang         golang        http://ppa.launchpad.net/longsleep/golang-backports/ubuntu  resolute    main   golang-go
percona-valkey main          http://repo.percona.com/valkey-91/apt                       resolute    main   -
docker         main          http://download.docker.com/linux/ubuntu                     resolute    stable docker-ce,containerd.io
caddy          main          https://dl.cloudsmith.io/public/caddy/stable/deb/debian     any-version main   caddy
nodejs         main          https://deb.nodesource.com/node_26.x                        nodistro    main   nodejs
percona-mysql  -             http://repo.percona.com/ps-84-lts/apt                       resolute    main   -
percona-telemetry -          http://repo.percona.com/telemetry/apt                       resolute    main   -
'

wanted=("$@")
selected() {
	[ ${#wanted[@]} -eq 0 ] && return 0
	local w
	for w in "${wanted[@]}"; do [ "$w" = "$1" ] && return 0; done
	return 1
}

site() { echo "$1" | sed -E 's|^https?://||; s|/$||'; }

# Some upstream repositories are only served over https://.
install_ca_certificates
install_key
while read -r name _ up_uri up_suite up_component _; do
	[ -z "$name" ] && continue
	add_source "upstream-$name" "$up_uri" "$up_suite" "$up_component" "Trusted: yes"
	if published "$name"; then
		add_publication "$name"
	fi
done <<<"$TABLE"
published percona && add_publication percona
apt_update_upstream || { result FAIL "apt-get update"; exit 1; }

compare_mirror() {
	local name="$1" component="$2" up_uri="$3" up_suite="$4" up_component="$5" main="$6"
	local suite ours theirs
	if ! published "$name"; then
		result SKIP "$name is not published yet"
		return
	fi
	suite="$(publication_field "$name" 3)"
	ours="$(index_file "$(site "$(uri "$name")")" "$suite" "$component")"
	theirs="$(index_file "$(site "$up_uri")" "$up_suite" "$up_component")"
	packages "$ours" >"/tmp/$name.ours"
	packages "$theirs" >"/tmp/$name.theirs"
	compare_sets "$name" "/tmp/$name.ours" "/tmp/$name.theirs"
	[ "$main" = "-" ] && main="$(awk '{print $1}' "/tmp/$name.ours" | sort -u | head -3 | paste -sd,)"
	local package
	for package in ${main//,/ }; do
		result INFO "$name: $package $(highest "/tmp/$name.ours" "$package") here, $(highest "/tmp/$name.theirs" "$package") upstream"
	done
}

while read -r name component up_uri up_suite up_component main; do
	[ -z "$name" ] || [ "$component" = "-" ] && continue
	selected "$name" || continue
	compare_mirror "$name" "$component" "$up_uri" "$up_suite" "$up_component" "$main"
done <<<"$TABLE"

# percona publishes a merge of two mirrors with the newest version winning:
# for each package of either upstream repository, only its highest version.
if selected percona; then
	if ! published percona; then
		result SKIP "percona is not published yet"
	else
		packages "$(index_file "$REPO/percona" resolute percona-mysql)" >/tmp/percona.ours
		{
			packages "$(index_file repo.percona.com/ps-84-lts/apt resolute main)"
			packages "$(index_file repo.percona.com/telemetry/apt resolute main)"
		} | sort -u >/tmp/percona.union
		for package in $(awk '{print $1}' /tmp/percona.union | sort -u); do
			version="$(highest /tmp/percona.union "$package")"
			awk -v n="$package" -v v="$version" '$1 == n && $2 == v' /tmp/percona.union
		done | sort -u >/tmp/percona.theirs
		compare_sets "percona (newest of each package of both upstream repositories)" /tmp/percona.ours /tmp/percona.theirs
		for package in percona-server-server percona-telemetry-agent; do
			result INFO "percona: $package $(highest /tmp/percona.ours "$package") here, $(highest /tmp/percona.theirs "$package") upstream"
		done
	fi
fi
