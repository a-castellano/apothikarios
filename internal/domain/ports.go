package domain

//go:generate go tool mockgen -source=ports.go -destination=mocks/ports.go -package=mocks

import "context"

// The ports of the domain: the interfaces that the use cases of internal/app
// depend on, and that the packages of internal/infra implement (decision
// 0013). The errors of the ports that talk to aptly wrap ErrAptlyRefused or
// ErrAptlyUnavailable (REQ-099), which the aptly client tells apart.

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

// ConfigurationCreator creates the configuration file, with the schema line
// and the example configuration commented out (config init, decision 0006).
// It is implemented by internal/infra/config.
//
// This interface was written by an AI agent (Claude).
type ConfigurationCreator interface {
	// CreateConfiguration creates the file. It never overwrites a file
	// that already exists.
	CreateConfiguration(ctx context.Context) error
}

// Terminal is where a command asks the user something, when it runs in a
// terminal (decision 0008). An execution without a terminal counts as
// scheduled, and one with a terminal as manual. It is implemented by
// internal/cli.
//
// This interface was written by an AI agent (Claude).
type Terminal interface {
	// Interactive reports whether there is a terminal to ask in.
	Interactive() bool
	// Confirm asks a yes or no question and returns the answer. It is only
	// called when Interactive is true.
	Confirm(ctx context.Context, question string) (bool, error)
}

// AptlyVersionChecker checks the version of aptly, which every command that
// talks to aptly does before anything else (REQ-003, decision 0012).
//
// This interface was written by an AI agent (Claude).
type AptlyVersionChecker interface {
	// CheckVersion fails with ErrUnsupportedAptlyVersion when aptly is
	// older than 1.6.3, and with ErrAptlyUnavailable when it does not
	// answer.
	CheckVersion(ctx context.Context) error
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
	// RemoveUploadDirectory removes from aptly the temporary directory where
	// AddPackageFiles uploads files, if anything is left in it. It is called
	// when the execution finishes, whether it succeeded or not (decision
	// 0012).
	RemoveUploadDirectory(ctx context.Context) error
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
	// ForceDeleteSnapshot removes a snapshot from aptly even when the
	// snapshots of a merge were made from it. Only the removal of a
	// resource missing from the configuration uses it (REQ-107); aptly still
	// refuses to remove a published snapshot.
	ForceDeleteSnapshot(ctx context.Context, name string) error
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
	// as packages are returned apart; err is only for the directory, or one
	// of its subdirectories, that cannot be read.
	ReadPackageFiles(ctx context.Context, directory string) (files []PackageFile, failed []PackageFileError, err error)
}

// ChangeNotifier receives every change that Apothikarios makes, so that it
// is sent as a webhook (REQ-080, decision 0010).
//
// This interface was written by an AI agent (Claude).
type ChangeNotifier interface {
	// Notify queues a change. Delivery never blocks the work on aptly.
	Notify(ctx context.Context, change Change)
	// Wait waits until every change queued has been delivered or has used
	// up its retries, before the execution ends, or until the context ends.
	// Changes notified after Wait are not delivered.
	Wait(ctx context.Context) error
}

// StateStore loads and saves the state file (decision 0007). It is
// implemented by internal/infra/state.
//
// This interface was written by an AI agent (Claude).
type StateStore interface {
	// LoadState returns the state of the file. A missing file is the empty
	// state; a file that cannot be read or is not valid is an error.
	LoadState(ctx context.Context) (State, error)
	// SaveState writes the state atomically: the file is never left half
	// written, and a reader always sees the previous state or the new one.
	SaveState(ctx context.Context, state State) error
}

// ExecutionLock is the lock that keeps two executions of Apothikarios from
// running at the same time (REQ-093 to REQ-096, decision 0007). It is
// implemented by internal/infra/state.
//
// This interface was written by an AI agent (Claude).
type ExecutionLock interface {
	// Acquire takes the lock without waiting. When another execution holds
	// it, it fails at once with a *LockHeldError.
	Acquire(ctx context.Context) error
	// Release releases the lock taken by Acquire. If the process ends
	// without calling it, the operating system releases the lock.
	Release(ctx context.Context) error
	// Holder reports which execution holds the lock, without taking it, or
	// nil when no execution holds it.
	Holder(ctx context.Context) (*LockHolder, error)
}

// TimerManager writes, installs and keeps up to date the systemd units of
// the timer (REQ-090, REQ-091, decision 0009). It is implemented by
// internal/infra/systemd.
//
// This interface was written by an AI agent (Claude).
type TimerManager interface {
	// Units returns both units as they would be written, and where, for
	// timer show. Without execution_schedule, it fails with
	// ErrNoExecutionSchedule.
	Units(settings TimerSettings) (TimerUnits, error)
	// Install writes both units, reloads systemd, and enables and starts
	// the timer. Without execution_schedule, it fails with
	// ErrNoExecutionSchedule.
	Install(ctx context.Context, settings TimerSettings) error
	// Update keeps the installed units up to date with the configuration:
	// it rewrites the timer when execution_schedule changed and removes
	// both units when it was removed. It leaves alone units installed for
	// another configuration file.
	Update(ctx context.Context, settings TimerSettings) (TimerUpdate, error)
	// LingeringEnabled says whether the user timer runs without a session
	// of the user. It is always true for root, whose timer is a system one.
	LingeringEnabled(ctx context.Context) (bool, error)
}
