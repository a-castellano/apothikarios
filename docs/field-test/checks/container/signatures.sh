# Check: signatures. Every signed publication is accepted with the key of the
# repository, refused without it, and the unsigned lab-nodejs is only accepted
# with trusted=yes. Over https://, the certificate of the repository is valid.
#
# Written by an AI agent (Claude).

. /checks/common.sh

case "${1:-}" in
with-key)
	install_key
	names=""
	while read -r name _; do
		[ "$name" = "lab-nodejs" ] && continue
		add_publication "$name"
		names="$names $name"
	done </input/publications
	if apt_update; then
		result PASS "apt-get update accepts every signed publication with the key:$names"
	else
		result FAIL "apt-get update with the key of the repository"
	fi
	;;
without-key)
	published any || { result SKIP "any is not published yet"; exit 0; }
	add_source repo-any "$(uri any)" any main
	if apt_update; then
		result FAIL "apt-get update accepts any without its key"
	elif grep -q NO_PUBKEY /tmp/update.log; then
		result PASS "without the key, APT refuses any with NO_PUBKEY"
	else
		result FAIL "without the key, APT refuses any, but not with NO_PUBKEY"
	fi
	;;
unsigned)
	published lab-nodejs || { result SKIP "lab-nodejs is not published yet"; exit 0; }
	add_source repo-lab-nodejs "$(uri lab-nodejs)" any main
	if apt_update; then
		result FAIL "apt-get update accepts the unsigned lab-nodejs without trusted=yes"
	else
		result PASS "without trusted=yes, APT refuses the unsigned lab-nodejs"
	fi
	add_source repo-lab-nodejs "$(uri lab-nodejs)" any main "Trusted: yes"
	if apt_update; then
		result PASS "with trusted=yes, APT accepts lab-nodejs"
	else
		result FAIL "with trusted=yes, APT still refuses lab-nodejs"
	fi
	;;
https)
	published any || { result SKIP "any is not published yet"; exit 0; }
	use_https
	install_key
	add_publication any
	if apt_update; then
		result PASS "over https://, with the certificate of $REPO checked, APT accepts any"
	else
		result FAIL "apt-get update over https://"
	fi
	;;
*)
	echo "usage: signatures.sh with-key|without-key|unsigned|https" >&2
	exit 2
	;;
esac
