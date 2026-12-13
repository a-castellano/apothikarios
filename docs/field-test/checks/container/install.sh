# Check: packages install from the publications and run. Each argument is
# "<publication>:<package>:<command that prints its version>".
#
# Written by an AI agent (Claude).

. /checks/common.sh

install_key
for item in "$@"; do
	name="${item%%:*}"
	published "$name" && add_publication "$name"
done
apt_update || { result FAIL "apt-get update"; exit 1; }

for item in "$@"; do
	IFS=: read -r name package command <<<"$item"
	if ! published "$name"; then
		result SKIP "$name is not published yet"
		continue
	fi
	candidate="$(apt-cache madison "$package" | awk -F' *[|] *' -v s="$(uri "$name")" 'index($3, s " ") == 1 { print $2; exit }')"
	if [ -z "$candidate" ]; then
		result FAIL "$name does not offer $package"
		continue
	fi
	if ! apt-get install -y -qq "$package=$candidate" >/tmp/install.log 2>&1; then
		result FAIL "$package $candidate from $name does not install"
		tail -5 /tmp/install.log | sed 's/^/     /'
		continue
	fi
	result PASS "$package $candidate from $name installs; $command: $($command 2>&1 | head -1)"
done
