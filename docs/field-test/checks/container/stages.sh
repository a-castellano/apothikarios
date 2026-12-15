# Check: publications with stages (lab, lab-security, lab-safepoint),
# lab-nodejs and lab-security-daily. It prints what each component offers now; run.sh keeps
# that output and compares it with the previous run, to check the promotions.
#
# For each component it prints one line:
#   STAGE <publication> <component> <sha256 of its Packages index> <packages>
# and for lab-security-daily also the Date of its Release file.
#
# Written by an AI agent (Claude).

. /checks/common.sh

install_key
for name in lab lab-security lab-security-daily lab-safepoint; do
	published "$name" && add_publication "$name"
done
if published lab-nodejs; then
	add_source repo-lab-nodejs "$(uri lab-nodejs)" any main "Trusted: yes"
fi
apt_update || { result FAIL "apt-get update"; exit 1; }

for name in lab lab-security lab-nodejs lab-security-daily lab-safepoint; do
	if ! published "$name"; then
		result SKIP "$name is not published yet"
		continue
	fi
	suite="$(publication_field "$name" 3)"
	site="$(uri "$name" | sed -E 's|^https?://||')"
	for component in $(publication_field "$name" 4 | tr ',' ' '); do
		file="$(index_file "$site" "$suite" "$component")"
		packages "$file" >"/tmp/$name.$component"
		echo "STAGE $name $component $(sha256sum <"/tmp/$name.$component" | cut -c1-16) $(wc -l <"/tmp/$name.$component")"
	done
done

# lab: latest, testing and stable offer golang-go in that order, newest first.
if published lab; then
	latest="$(highest /tmp/lab.latest golang-go)"
	testing="$(highest /tmp/lab.testing golang-go)"
	stable="$(highest /tmp/lab.stable golang-go)"
	result INFO "lab: golang-go $latest in latest, $testing in testing, $stable in stable"
	if dpkg --compare-versions "$latest" ge "$testing" && dpkg --compare-versions "$testing" ge "$stable"; then
		result PASS "lab: the versions of golang-go go from newest to oldest along latest, testing and stable"
	else
		result FAIL "lab: a later stage offers a newer golang-go than an earlier one"
	fi
fi

# lab-nodejs: every nodejs version of the last three snapshots of the mirror.
if published lab-nodejs; then
	versions="$(awk '$1 == "nodejs" { print $2 }' /tmp/lab-nodejs.main | paste -sd' ')"
	result INFO "lab-nodejs: nodejs versions offered: $versions"
	if [ -n "$versions" ]; then
		result PASS "lab-nodejs offers nodejs"
	else
		result FAIL "lab-nodejs does not offer nodejs"
	fi
fi

# lab-security-daily: the date of its Release file, which changes once a day.
if published lab-security-daily; then
	release="$(ls /var/lib/apt/lists/*lab-security-daily*InRelease)"
	echo "RELEASE lab-security-daily $(awk -F': ' '/^Date: /{ print $2; exit }' "$release")"
fi
