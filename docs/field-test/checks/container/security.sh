# Check: the ubuntu-security publication.
#
#   security.sh index        compares its main and restricted components with
#                            those of security.ubuntu.com
#   security.sh upgradable original|repo
#                            prints the upgrades of the container, with the
#                            security source of the image (original) or with
#                            ubuntu-security in its place (repo); run.sh
#                            compares both lists
#
# Written by an AI agent (Claude).

. /checks/common.sh

published ubuntu-security || { result SKIP "ubuntu-security is not published yet"; exit 0; }
install_key

case "${1:-}" in
index)
	add_publication ubuntu-security
	apt_update || { result FAIL "apt-get update"; exit 1; }
	for component in main restricted; do
		packages "$(index_file "$REPO/ubuntu" resolute-security "$component")" >"/tmp/$component.ours"
		packages "$(index_file security.ubuntu.com/ubuntu resolute-security "$component")" >"/tmp/$component.theirs"
		compare_sets "ubuntu-security $component" "/tmp/$component.ours" "/tmp/$component.theirs"
	done
	;;
upgradable)
	if [ "${2:-}" = "repo" ]; then
		# The image declares the security pocket in a deb822 stanza of its own:
		# point it to the publication, which only has main and restricted.
		sed -i -E "/^URIs: http:\/\/security.ubuntu.com\/ubuntu\/?$/,/^Signed-By:/ {
			s|^URIs: .*|URIs: $(uri ubuntu-security)|
			s|^Components: .*|Components: main restricted|
			s|^Signed-By: .*|Signed-By: /etc/apt/keyrings/repo-windmaker.gpg|
		}" /etc/apt/sources.list.d/ubuntu.sources
		grep -q "$REPO/ubuntu" /etc/apt/sources.list.d/ubuntu.sources ||
			{ result FAIL "the security source of the image was not replaced"; exit 1; }
	fi
	apt_update || { result FAIL "apt-get update"; exit 1; }
	apt list --upgradable 2>/dev/null | tail -n +2 | awk '{ split($1, p, "/"); print p[1], $2 }' | sort
	;;
*)
	echo "usage: security.sh index | upgradable original|repo" >&2
	exit 2
	;;
esac
