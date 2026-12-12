# Reading .deb files

- Order: 12
- Status: Not started

## Goal

Read the packages of the directory of a local repo: the name, the version and the architecture of each `.deb` file, and its SHA256 (`internal/infra/debfile`, [0011](../decisions/0011-change-detection.md), [0013](../decisions/0013-code-structure-and-tests.md)).

## Scope

- The directory is read recursively, at any depth (`REQ-038`). Only `.deb` files are handled; any other file is ignored without a warning ([0011](../decisions/0011-change-detection.md)).
- The `ar` archive, the `tar` archive and the `control` file are read by Apothikarios itself. The `control` archive can be `control.tar.gz`, `control.tar.xz` or `control.tar.zst`, read with the standard library, `github.com/ulikunitz/xz` and `github.com/klauspost/compress/zstd` ([0013](../decisions/0013-code-structure-and-tests.md)).
- The SHA256 of every file is computed on every execution.
- The developer settled three cases that the decisions leave open. Only names that end in `.deb`, in lowercase, are packages, as in aptly and dpkg: `package.DEB` is ignored like any other file. A symbolic link to a file is read as the file, and a symbolic link to a directory is not followed, which also avoids loops. A subdirectory that cannot be read is an error of the whole directory, as the directory itself would be, so that the local repo is not updated (`REQ-098`): without its files, a one-to-one synchronization would remove their packages from aptly.
- The name of the file is never used to identify a package.
- A `.deb` file that cannot be read as a package is an error for that file. What that error does to the local repo belongs to the [failures and dependencies](failures-and-dependencies.md) milestone.
- Comparing the files with the packages of the repo is domain work ([domain](domain.md)).
- The test `.deb` files, including duplicated, corrupt and broken ones, are provided by the developer from a web resource ([rules for every milestone](README.md#rules-for-every-milestone)).

## Acceptance criteria

- [ ] Tests read the name, the version and the architecture of `.deb` files whose `control` archive is compressed with gzip, xz and zstd.
- [ ] A test checks that two files with the same package and different content have different SHA256.
- [ ] A test checks that files in nested subdirectories are found, and that files that are not `.deb` files are ignored.
- [ ] A test checks that a file named `.deb` that is not a package, or whose `control` file is missing, is reported as an error for that file, and that the other files are still read.
- [ ] A test checks that a package is identified by its contents, whatever the name of its file.
- [ ] A test checks that a name ending in `.DEB` is ignored, that a symbolic link to a `.deb` file is read and a symbolic link to a directory is not followed, and that a subdirectory that cannot be read is an error of the whole directory.
- [ ] All code has explicit comments: what each function does, the definition of each type, struct and interface and of each of their fields, and detailed explanations of the complex parts of functions.
- [ ] All tests pass.
- [ ] Coverage is very high. It does not need to reach 100% when that would require checking impossible cases, or cases that are very complex to validate.
