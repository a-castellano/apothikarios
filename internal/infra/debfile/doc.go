// Package debfile reads the .deb files of the directory of a local repo
// (decision 0011): for each package, the name, the version and the
// architecture from its control file, and the SHA256 of the file. It reads
// the ar archive, the control archive (plain, gzip, xz or zstd) and the
// control file by itself (decision 0013). It implements
// domain.PackageFileReader.
//
// The directory is read recursively. Only names that end in ".deb", in
// lowercase, are packages; a symbolic link to a file is read as the file,
// and a symbolic link to a directory is not followed. A file that cannot be
// read as a package is an error of that file, and the others are still read;
// a directory or subdirectory that cannot be read is an error of the whole
// directory (decided by the developer for the .deb files milestone).
//
// This package was written by an AI agent (Claude).
package debfile
