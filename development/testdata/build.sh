#!/bin/bash
# Builds the test data of Apothikarios (.deb files for milestones 12, 13 and 16)
# into /out/v1, inside harbor.windmaker.net/limani/base_deb_builder:
#   podman run --rm -v "$PWD/development/testdata:/scripts:ro" -v "<output>:/out" \
#     harbor.windmaker.net/limani/base_deb_builder /scripts/build.sh
# The result is published by the developer; download.sh downloads it. Every
# file is the same on every build except real-ubuntu-hello.deb, which comes
# from the Ubuntu archive. See README.md in this directory.
# Written by an AI agent (Claude).
set -euo pipefail

# Fixed timestamps, so that rebuilding gives the same bytes.
export SOURCE_DATE_EPOCH=1767225600 # 2026-01-01T00:00:00Z

OUT=/out/v1
DEB="$OUT/deb"
rm -rf "$OUT"
mkdir -p "$DEB"
WORK=$(mktemp -d)

# build <file> <package> <version> <architecture> <compression> <readme text>
build() {
	local file=$1 name=$2 version=$3 arch=$4 comp=$5 text=$6
	local root="$WORK/$file"
	mkdir -p "$root/DEBIAN" "$root/usr/share/doc/$name"
	cat >"$root/DEBIAN/control" <<-EOF
		Package: $name
		Version: $version
		Architecture: $arch
		Maintainer: Apothikarios tests <tests@apothikarios.invalid>
		Section: misc
		Priority: optional
		Description: test package for Apothikarios
		 Built only for the tests of Apothikarios. It installs a README and nothing else.
	EOF
	printf '%s\n' "$text" >"$root/usr/share/doc/$name/README"
	find "$root" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
	dpkg-deb --root-owner-group -Z"$comp" --build "$root" "$DEB/$file" >/dev/null
}

# Valid packages, one per compression of control.tar, with three architectures.
build valid-gzip.deb apothikarios-test-gzip 1.0.0 amd64 gzip "control.tar.gz"
build valid-xz.deb apothikarios-test-xz 1.0.0 arm64 xz "control.tar.xz"
build valid-zstd.deb apothikarios-test-zstd 1.0.0 all zstd "control.tar.zst"

# Same name, version and architecture, different content (REQ-041).
build conflict-a.deb apothikarios-test-conflict 1.0.0 amd64 xz "first build"
build conflict-b.deb apothikarios-test-conflict 1.0.0 amd64 xz "second build, different content"

# Two versions of the same package, for new packages and snapshot diffs.
build hello-1.0.0.deb apothikarios-test-hello 1.0.0 all xz "version 1.0.0"
build hello-1.1.0.deb apothikarios-test-hello 1.1.0 all xz "version 1.1.0"

# A file named .deb that is not a package.
printf 'This is not a Debian package.\n' >"$DEB/not-a-package.deb"

# A .deb whose control.tar.gz has no control file (only md5sums).
nc="$WORK/no-control"
mkdir -p "$nc/control" "$nc/data/usr/share/doc/apothikarios-test-no-control"
printf '2.0\n' >"$nc/debian-binary"
printf 'no control file\n' >"$nc/data/usr/share/doc/apothikarios-test-no-control/README"
(cd "$nc/data" && md5sum usr/share/doc/apothikarios-test-no-control/README) >"$nc/control/md5sums"
find "$nc" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
tar --sort=name --owner=0 --group=0 --numeric-owner --mtime="@$SOURCE_DATE_EPOCH" -C "$nc/control" -cf - ./md5sums | gzip -n >"$nc/control.tar.gz"
tar --sort=name --owner=0 --group=0 --numeric-owner --mtime="@$SOURCE_DATE_EPOCH" -C "$nc/data" -cf - . | gzip -n >"$nc/data.tar.gz"
(cd "$nc" && ar rcD "$DEB/no-control.deb" debian-binary control.tar.gz data.tar.gz)

# A valid package cut inside control.tar.gz: the ar header of debian-binary
# and its content take bytes 8 to 71, the header of control.tar.gz bytes 72
# to 131, so 160 bytes leave control.tar.gz incomplete.
head -c 160 "$DEB/valid-gzip.deb" >"$DEB/truncated.deb"

# A real package of the Ubuntu archive, as Ubuntu builds it.
apt-get update -qq >/dev/null
(cd "$WORK" && apt-get download -qq hello >/dev/null)
cp "$WORK"/hello_*.deb "$DEB/real-ubuntu-hello.deb"

# Index: sha256sum format, paths relative to $OUT.
(cd "$OUT" && sha256sum deb/* >SHA256SUMS)
