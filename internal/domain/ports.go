package domain

//go:generate go tool mockgen -source=ports.go -destination=mocks/ports.go -package=mocks

import "context"

// The ports of the domain: the interfaces that the use cases of internal/app
// depend on, and that the packages of internal/infra implement (decision
// 0013). Errors that come from aptly are returned as they are; telling a
// refused operation from an unavailable aptly (REQ-099) belongs to the aptly
// client. The ports of the state file, the lock and the systemd timer are
// added by the milestones that define their types.

// ConfigurationReader reads the configuration file and turns it into the
// Configuration of the domain (decision 0004). It reports a file that is not
// valid YAML and every error of the schema; the semantic checks are not its
// work, but CheckConfiguration's. It is implemented by internal/infra/config.
//
// This interface was written by an AI agent (Claude).
type ConfigurationReader interface {
	// ReadConfiguration returns the configuration of the file, or the
	// errors of its YAML or of its schema.
	ReadConfiguration(ctx context.Context) (Configuration, error)
}

// MirrorRepository manages the mirrors of aptly.
//
// This interface was written by an AI agent (Claude).
type MirrorRepository interface {
	// ListMirrors returns every mirror of aptly.
	ListMirrors(ctx context.Context) ([]AptlyMirror, error)
	// CreateMirror creates a mirror of the configuration in aptly, without
	// downloading anything.
	CreateMirror(ctx context.Context, mirror Mirror) error
	// UpdateMirror downloads the packages of a mirror from its original
	// repository, verifying signatures as the mirror says (REQ-047).
	UpdateMirror(ctx context.Context, mirror Mirror) error
	// DeleteMirror removes a mirror from aptly.
	DeleteMirror(ctx context.Context, name string) error
	// MirrorPackageKeys returns the keys of the packages of a mirror.
	MirrorPackageKeys(ctx context.Context, name string) ([]string, error)
}

// LocalRepoRepository manages the local repos of aptly and their packages.
//
// This interface was written by an AI agent (Claude).
type LocalRepoRepository interface {
	// ListLocalRepos returns every local repo of aptly.
	ListLocalRepos(ctx context.Context) ([]AptlyLocalRepo, error)
	// CreateLocalRepo creates a local repo of the configuration in aptly.
	CreateLocalRepo(ctx context.Context, repo LocalRepo) error
	// DeleteLocalRepo removes a local repo from aptly.
	DeleteLocalRepo(ctx context.Context, name string) error
	// LocalRepoPackages returns the packages of a local repo, with their
	// fields.
	LocalRepoPackages(ctx context.Context, name string) ([]Package, error)
	// AddPackageFiles uploads files of the directory of a local repo and
	// adds their packages to it.
	AddPackageFiles(ctx context.Context, repo string, files []PackageFile) error
	// RemovePackages removes packages from a local repo, by key.
	RemovePackages(ctx context.Context, repo string, keys []string) error
}

// SnapshotRepository manages the snapshots of aptly, merges included.
//
// This interface was written by an AI agent (Claude).
type SnapshotRepository interface {
	// ListSnapshots returns every snapshot of aptly, with its creation
	// date.
	ListSnapshots(ctx context.Context) ([]Snapshot, error)
	// CreateSnapshot creates a snapshot of a mirror or a local repo.
	CreateSnapshot(ctx context.Context, source ResourceRef, name string) error
	// MergeSnapshots creates a snapshot that merges the given snapshots, in
	// order, with the given rule.
	MergeSnapshots(ctx context.Context, name string, sources []string, rule MergeRule) error
	// SnapshotPackageKeys returns the keys of the packages of a snapshot.
	SnapshotPackageKeys(ctx context.Context, name string) ([]string, error)
	// DiffSnapshots returns aptly's diff between an older and a newer
	// snapshot.
	DiffSnapshots(ctx context.Context, older, newer string) ([]PackageKeyPair, error)
	// DeleteSnapshot removes a snapshot from aptly, never forcing it
	// (REQ-073).
	DeleteSnapshot(ctx context.Context, name string) error
}

// PublicationRepository manages the publications of aptly.
//
// This interface was written by an AI agent (Claude).
type PublicationRepository interface {
	// ListPublications returns every publication of aptly, with the
	// snapshot each component publishes.
	ListPublications(ctx context.Context) ([]AptlyPublication, error)
	// CreatePublication publishes a publication of the configuration, with
	// the snapshot of each component, signed with the given signing key, or
	// not signed when it is nil (REQ-063).
	CreatePublication(ctx context.Context, publication Publication, signing *SigningKey, snapshots map[string]string) error
	// SwitchPublication switches the components of a publication to the
	// given snapshots, all in a single operation (REQ-067), signed as
	// CreatePublication says.
	SwitchPublication(ctx context.Context, publication Publication, signing *SigningKey, snapshots map[string]string) error
	// DeletePublication removes a publication from aptly.
	DeletePublication(ctx context.Context, key PublicationKey) error
}

// VerificationKeyRepository manages the GPG keys that aptly verifies mirrors
// with (REQ-021 to REQ-024). It never removes a key: aptly cannot tell which
// mirrors still need it (REQ-024).
//
// This interface was written by an AI agent (Claude).
type VerificationKeyRepository interface {
	// ListVerificationKeys returns the keys of the keyring that aptly
	// verifies mirrors with.
	ListVerificationKeys(ctx context.Context) ([]AptlyVerificationKey, error)
	// AddVerificationKey adds a verification key of the configuration to
	// that keyring, from its keyserver or from its armored key (REQ-023).
	AddVerificationKey(ctx context.Context, key VerificationKey) error
}

// DatabaseCleaner runs the database cleanup of aptly (REQ-078).
//
// This interface was written by an AI agent (Claude).
type DatabaseCleaner interface {
	// CleanupDatabase removes the packages that nothing references.
	CleanupDatabase(ctx context.Context) error
}

// PackageFileError is a .deb file of the directory of a local repo that
// cannot be read as a package (decision 0011).
//
// This type was written by an AI agent (Claude).
type PackageFileError struct {
	// Path is the path of the file.
	Path string
	// Err is why it cannot be read.
	Err error
}

// PackageFileReader reads the .deb files of the directory of a local repo.
//
// This interface was written by an AI agent (Claude).
type PackageFileReader interface {
	// ReadPackageFiles reads every .deb file of the directory and its
	// subdirectories, ignoring any other file. Files that cannot be read
	// as packages are returned apart; err is only for the directory itself.
	ReadPackageFiles(ctx context.Context, directory string) (files []PackageFile, failed []PackageFileError, err error)
}

// ChangeNotifier receives every change that Apothikarios makes, so that it
// is sent as a webhook (REQ-080, decision 0010).
//
// This interface was written by an AI agent (Claude).
type ChangeNotifier interface {
	// Notify queues a change. Delivery never blocks the work on aptly.
	Notify(ctx context.Context, change Change)
}
