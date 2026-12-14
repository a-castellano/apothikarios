package cli

import (
	"maps"
	"slices"
	"strings"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/config"
)

// publicationView is a publication in the JSON document (REQ-101,
// REQ-102).
//
// This type was written by an AI agent (Claude).
type publicationView struct {
	// Name is its name in the configuration, or empty when the
	// configuration does not define it.
	Name string `json:"name"`
	// Managed says whether the configuration defines it.
	Managed bool `json:"managed"`
	// Prefix is the publication prefix; the root is ".".
	Prefix string `json:"prefix"`
	// Distribution is the publication distribution.
	Distribution string `json:"distribution"`
	// SourceKind is what it publishes: snapshot or local.
	SourceKind string `json:"source_kind"`
	// Sources holds, for each component, what it publishes now.
	Sources map[string]string `json:"sources"`
	// Fragment is its current state as a fragment of the configuration, in
	// YAML; only inspect has it, and only for a managed publication.
	Fragment string `json:"fragment,omitzero"`
}

// viewPublication returns the view of a publication.
//
// This function was written by an AI agent (Claude).
func viewPublication(info app.PublicationInfo, fragment string) publicationView {
	sources := info.Publication.Sources
	if sources == nil {
		sources = map[string]string{}
	}
	return publicationView{
		Name:         info.Name,
		Managed:      info.Name != "",
		Prefix:       info.Publication.Prefix,
		Distribution: info.Publication.Distribution,
		SourceKind:   info.Publication.SourceKind,
		Sources:      sources,
		Fragment:     fragment,
	}
}

// publicationLabel is how the text output names a publication: its name in
// the configuration, or its prefix and distribution, which is how aptly
// knows it.
//
// This function was written by an AI agent (Claude).
func publicationLabel(info app.PublicationInfo) string {
	where := info.Publication.Prefix + " " + info.Publication.Distribution
	if info.Name == "" {
		return where + " (not in the configuration)"
	}
	return info.Name + "  " + where
}

// publicationsReport is the report of publication list.
//
// This function was written by an AI agent (Claude).
func publicationsReport(publications []app.PublicationInfo) report {
	views := make([]publicationView, 0, len(publications))
	for _, publication := range publications {
		views = append(views, viewPublication(publication, ""))
	}
	return report{result: views, text: func(w *textWriter) {
		for _, publication := range publications {
			w.line("%s", publicationLabel(publication))
		}
	}}
}

// publicationReport is the report of publication inspect, with the
// fragment of the configuration when the configuration defines the
// publication (REQ-102).
//
// This function was written by an AI agent (Claude).
func publicationReport(publication app.PublicationInfo) (report, error) {
	var fragment string
	if publication.Fragment != nil {
		text, err := config.PublicationFragment(*publication.Fragment)
		if err != nil {
			return report{}, err
		}
		fragment = text
	}
	return report{result: viewPublication(publication, fragment), text: func(w *textWriter) {
		w.line("publication: %s", publicationLabel(publication))
		w.line("publishes: %s", publication.Publication.SourceKind)
		for _, component := range slices.Sorted(maps.Keys(publication.Publication.Sources)) {
			w.line("  %s: %s", component, publication.Publication.Sources[component])
		}
		if fragment != "" {
			w.line("as configuration:")
			w.text(fragment)
		}
	}}, nil
}

// configCheckView is the result of config check in the JSON document. Its
// problems are the errors of the document.
//
// This type was written by an AI agent (Claude).
type configCheckView struct {
	// Path is the path of the configuration file.
	Path string `json:"path"`
	// Valid says whether it passed every check.
	Valid bool `json:"valid"`
}

// configCheckReport is the report of config check (REQ-029): whether the
// configuration is valid, and each problem as an error.
//
// This function was written by an AI agent (Claude).
func configCheckReport(path string, result app.ConfigCheckResult) report {
	r := report{result: configCheckView{Path: path, Valid: result.Valid()}, text: func(w *textWriter) {
		if result.Valid() {
			w.line("configuration %s is valid", path)
		} else {
			w.line("configuration %s is not valid", path)
		}
	}}
	for _, problem := range result.Problems {
		r.failures = append(r.failures, failure{message: messageInvalidConfiguration, err: problem})
	}
	return r
}

// discrepancyView is a setting that differs between the configuration and
// aptly, in the JSON document (REQ-033).
//
// This type was written by an AI agent (Claude).
type discrepancyView struct {
	// Resource is the resource of the configuration.
	Resource resourceView `json:"resource"`
	// Field is the setting, with the name of the configuration.
	Field string `json:"field"`
	// Configured is its value in the configuration.
	Configured string `json:"configured"`
	// Actual is its value in aptly.
	Actual string `json:"actual"`
}

// viewDiscrepancies returns the views of discrepancies.
//
// This function was written by an AI agent (Claude).
func viewDiscrepancies(discrepancies []domain.Discrepancy) []discrepancyView {
	views := make([]discrepancyView, 0, len(discrepancies))
	for _, d := range discrepancies {
		views = append(views, discrepancyView{Resource: viewResource(d.Resource), Field: d.Field, Configured: d.Configured, Actual: d.Actual})
	}
	return views
}

// describeDiscrepancy writes a discrepancy as text.
//
// This function was written by an AI agent (Claude).
func describeDiscrepancy(d domain.Discrepancy) string {
	return d.Resource.String() + ": " + d.Field + " is " + quoteValue(d.Configured) + " in the configuration and " + quoteValue(d.Actual) + " in aptly"
}

// quoteValue writes a value of a discrepancy between quotes, so that an
// empty one shows.
//
// This function was written by an AI agent (Claude).
func quoteValue(value string) string {
	return "\"" + value + "\""
}

// unmanagedResourceView is a resource of aptly missing from the
// configuration, with the snapshots that Apothikarios made for it, which
// are removed with it (REQ-034, REQ-107).
//
// This type was written by an AI agent (Claude).
type unmanagedResourceView struct {
	// Kind is mirror, local_repo, merge or publication.
	Kind string `json:"kind"`
	// Name is the name of the resource in aptly or, when aptly only has
	// its snapshots, the name in their names.
	Name string `json:"name"`
	// Snapshots are the names of its snapshots, oldest first.
	Snapshots []string `json:"snapshots"`
}

// unmanagedView returns the views of resources missing from the
// configuration (REQ-034, REQ-107).
//
// This function was written by an AI agent (Claude).
func unmanagedView(resources []domain.UnmanagedResource) []unmanagedResourceView {
	views := make([]unmanagedResourceView, 0, len(resources))
	for _, resource := range resources {
		views = append(views, unmanagedResourceView{Kind: string(resource.Kind), Name: resource.Name, Snapshots: nonNil(resource.Snapshots)})
	}
	return views
}

// lockHolderView is the execution that holds the lock, in the JSON document
// (REQ-096).
//
// This type was written by an AI agent (Claude).
type lockHolderView struct {
	// PID is the process ID of the execution.
	PID int `json:"pid"`
	// Machine is the machine where it runs.
	Machine string `json:"machine"`
	// StartedAt is when it took the lock, in UTC and RFC 3339.
	StartedAt string `json:"started_at"`
}

// verificationKeyView is a verification key of aptly missing from the
// configuration, in the JSON document (REQ-024).
//
// This type was written by an AI agent (Claude).
type verificationKeyView struct {
	// KeyID is the long ID of the key.
	KeyID string `json:"key_id"`
	// UserIDs are the user IDs of the key.
	UserIDs []string `json:"user_ids"`
}

// missingSnapshotsView are the snapshots that a configuration lists but
// that do not exist, in the JSON document (REQ-051).
//
// This type was written by an AI agent (Claude).
type missingSnapshotsView struct {
	// Resource is the resource whose snapshots were listed.
	Resource resourceView `json:"resource"`
	// Snapshots are the names that do not exist.
	Snapshots []string `json:"snapshots"`
}

// stateCheckView is the result of state check in the JSON document
// (REQ-030).
//
// This type was written by an AI agent (Claude).
type stateCheckView struct {
	// LockHolder is the execution that holds the lock, or null.
	LockHolder *lockHolderView `json:"lock_holder"`
	// ToCreate are the resources that the next state maintain creates.
	ToCreate []resourceView `json:"to_create"`
	// Discrepancies are the settings that differ from aptly.
	Discrepancies []discrepancyView `json:"discrepancies"`
	// Unmanaged are the resources of aptly missing from the configuration.
	Unmanaged []unmanagedResourceView `json:"unmanaged"`
	// VerificationKeysToAdd are the verification keys that aptly does not
	// have yet.
	VerificationKeysToAdd []string `json:"verification_keys_to_add"`
	// UnmanagedVerificationKeys are the verification keys of aptly missing
	// from the configuration.
	UnmanagedVerificationKeys []verificationKeyView `json:"unmanaged_verification_keys"`
	// MissingSnapshots are the listed or pinned snapshots that do not exist.
	MissingSnapshots []missingSnapshotsView `json:"missing_snapshots"`
}

// stateCheckReport is the report of state check. What it finds is its
// result: state check exists to report it, and exits with 2 when something
// needs attention (decision 0008).
//
// This function was written by an AI agent (Claude).
func stateCheckReport(result app.StateCheckResult) report {
	view := stateCheckView{
		ToCreate:                  viewResources(result.ToCreate),
		Discrepancies:             viewDiscrepancies(result.Discrepancies),
		Unmanaged:                 unmanagedView(result.Unmanaged),
		VerificationKeysToAdd:     nonNil(result.VerificationKeysToAdd),
		UnmanagedVerificationKeys: make([]verificationKeyView, 0, len(result.UnmanagedVerificationKeys)),
		MissingSnapshots:          make([]missingSnapshotsView, 0, len(result.MissingSnapshots)),
	}
	if holder := result.LockHolder; holder != nil {
		view.LockHolder = &lockHolderView{PID: holder.PID, Machine: holder.Machine, StartedAt: formatTime(holder.StartedAt)}
	}
	for _, key := range result.UnmanagedVerificationKeys {
		view.UnmanagedVerificationKeys = append(view.UnmanagedVerificationKeys, verificationKeyView{KeyID: key.KeyID, UserIDs: nonNil(key.UserIDs)})
	}
	for _, missing := range result.MissingSnapshots {
		owner := domain.ResourceRef{Kind: missing.Owner.Kind, Name: missing.Owner.Name}
		view.MissingSnapshots = append(view.MissingSnapshots, missingSnapshotsView{Resource: viewResource(owner), Snapshots: nonNil(missing.Names)})
	}
	return report{result: view, text: func(w *textWriter) { writeStateCheck(w, result) }}
}

// writeStateCheck writes the result of state check as text.
//
// This function was written by an AI agent (Claude).
func writeStateCheck(w *textWriter, result app.StateCheckResult) {
	if holder := result.LockHolder; holder != nil {
		w.line("lock is held by process %d on %s since %s", holder.PID, holder.Machine, formatTime(holder.StartedAt))
	}
	for _, ref := range result.ToCreate {
		w.line("to create: %s", ref)
	}
	for _, name := range result.VerificationKeysToAdd {
		w.line("verification key to add: %s", name)
	}
	for _, d := range result.Discrepancies {
		w.line("differs: %s", describeDiscrepancy(d))
	}
	for _, resource := range result.Unmanaged {
		w.line("not in the configuration: %s %s%s", resource.Kind, resource.Name, app.WithSnapshots(len(resource.Snapshots)))
	}
	for _, key := range result.UnmanagedVerificationKeys {
		w.line("verification key not in the configuration: %s %s", key.KeyID, strings.Join(key.UserIDs, ", "))
	}
	for _, missing := range result.MissingSnapshots {
		w.line("snapshots that do not exist: %s", missing.Error())
	}
	if !result.NeedsAttention() {
		w.line("aptly follows the configuration")
	}
}
