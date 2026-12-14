package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/webhook"
)

// Messages of the failures of an execution.
const (
	// messageStepFailed is a change that failed.
	messageStepFailed = "step has failed"
	// messageDiffers is a resource that differs from the configuration,
	// which is a failed resource (settled by the developer for the use
	// cases milestone).
	messageDiffers = "resource differs from the configuration"
	// messageExecutionFailed is a failure that belongs to no change.
	messageExecutionFailed = "execution has failed"
)

// changeView is a change of an execution in the JSON document.
//
// This type was written by an AI agent (Claude).
type changeView struct {
	// Event is the kind of change, such as snapshot.created.
	Event string `json:"event"`
	// At is when it happened, in UTC and RFC 3339.
	At string `json:"at"`
	// Resource is the resource of the change, or null for
	// execution.aborted.
	Resource *resourceView `json:"resource"`
	// Snapshot is the snapshot created or removed, or the merge generated.
	Snapshot string `json:"snapshot,omitzero"`
	// Origin is why the snapshot was created.
	Origin string `json:"origin,omitzero"`
	// PackagesAdded are the keys of the packages added, when known.
	PackagesAdded []string `json:"packages_added,omitzero"`
	// PackagesRemoved are the keys of the packages removed, when known.
	PackagesRemoved []string `json:"packages_removed,omitzero"`
	// Components holds, for a publication, what each component publishes.
	Components map[string]string `json:"components,omitzero"`
	// KeyIDs are the key IDs of a verification key.
	KeyIDs []string `json:"key_ids,omitzero"`
	// Error is the error of a failed change.
	Error string `json:"error,omitzero"`
}

// viewChange returns the view of a change.
//
// This function was written by an AI agent (Claude).
func viewChange(change domain.Change) changeView {
	view := changeView{
		Event:      string(change.Event),
		At:         formatTime(change.At),
		Snapshot:   change.Snapshot,
		Origin:     string(change.Origin),
		Components: change.Components,
		KeyIDs:     change.KeyIDs,
	}
	if change.Resource != (domain.ResourceRef{}) {
		resource := viewResource(change.Resource)
		view.Resource = &resource
	}
	if change.Packages != nil {
		view.PackagesAdded = packageKeys(change.Packages.Added)
		view.PackagesRemoved = packageKeys(change.Packages.Removed)
	}
	if change.Err != nil {
		view.Error = change.Err.Error()
	}
	return view
}

// packageKeys returns the aptly keys of packages.
//
// This function was written by an AI agent (Claude).
func packageKeys(packages []domain.PackageRef) []string {
	keys := make([]string, 0, len(packages))
	for _, pkg := range packages {
		keys = append(keys, pkg.Key)
	}
	return keys
}

// describeChange writes a change as text.
//
// This function was written by an AI agent (Claude).
func describeChange(change domain.Change) string {
	parts := []string{string(change.Event)}
	if change.Resource != (domain.ResourceRef{}) {
		parts = append(parts, change.Resource.String())
	}
	if change.Snapshot != "" {
		parts = append(parts, "snapshot "+change.Snapshot)
	}
	if change.Packages != nil {
		parts = append(parts, fmt.Sprintf("packages +%d -%d", len(change.Packages.Added), len(change.Packages.Removed)))
	}
	if len(change.KeyIDs) > 0 {
		parts = append(parts, "keys "+strings.Join(change.KeyIDs, ", "))
	}
	return strings.Join(parts, "  ")
}

// waitingView is a resource that waits for snapshots, in the JSON
// document.
//
// This type was written by an AI agent (Claude).
type waitingView struct {
	// Resource is the resource that waits.
	Resource resourceView `json:"resource"`
	// For names what it waits for.
	For []string `json:"for"`
}

// blockedView is a resource not updated because one it depends on failed,
// in the JSON document (REQ-098).
//
// This type was written by an AI agent (Claude).
type blockedView struct {
	// Resource is the blocked resource.
	Resource resourceView `json:"resource"`
	// By are the failed resources it depends on.
	By []resourceView `json:"by"`
	// Components are, for a publication, its blocked components.
	Components []string `json:"components,omitzero"`
}

// executionView is the result of state maintain, mirror update,
// local-repo sync and snapshot create in the JSON document.
//
// This type was written by an AI agent (Claude).
type executionView struct {
	// DryRun says that nothing was changed (REQ-103).
	DryRun bool `json:"dry_run"`
	// ToCreate are the resources that aptly did not have when the execution
	// started (REQ-032).
	ToCreate []resourceView `json:"to_create"`
	// Changes are the changes made, failed or, in a dry run, that would be
	// made.
	Changes []changeView `json:"changes"`
	// Waiting are the merges and publications that wait for snapshots.
	Waiting []waitingView `json:"waiting"`
	// Blocked are the resources not updated because one they depend on
	// failed.
	Blocked []blockedView `json:"blocked"`
	// DatabaseCleaned says that the aptly database cleanup ran.
	DatabaseCleaned bool `json:"database_cleaned"`
	// Timer is what keeping the timer up to date did, when it ran.
	Timer string `json:"timer,omitzero"`
	// Aborted says that aptly was not available (REQ-099).
	Aborted bool `json:"aborted"`
	// Webhooks are the webhooks that a dry run would send (decision 0010).
	Webhooks []webhook.Webhook `json:"webhooks,omitzero"`
}

// executionReport is the report of an execution: its result, the warnings
// that the user has to see, and its failures (settled by the developer for
// the command line milestone). webhooks are those a dry run would send.
//
// This function was written by an AI agent (Claude).
func executionReport(result app.ExecutionResult, webhooks []webhook.Webhook) report {
	view := executionView{
		DryRun:          result.DryRun,
		ToCreate:        viewResources(result.ToCreate),
		Changes:         make([]changeView, 0, len(result.Changes)),
		Waiting:         make([]waitingView, 0, len(result.Waiting)),
		Blocked:         make([]blockedView, 0, len(result.Blocked)),
		DatabaseCleaned: result.DatabaseCleaned,
		Timer:           string(result.Timer),
		Aborted:         result.Aborted,
		Webhooks:        webhooks,
	}
	for _, change := range result.Changes {
		view.Changes = append(view.Changes, viewChange(change))
	}
	for _, waiting := range result.Waiting {
		view.Waiting = append(view.Waiting, waitingView{Resource: viewResource(waiting.Resource), For: nonNil(waiting.For)})
	}
	for _, blocked := range result.Blocked {
		view.Blocked = append(view.Blocked, blockedView{Resource: viewResource(blocked.Resource), By: viewResources(blocked.By), Components: blocked.Components})
	}
	r := report{result: view, text: func(w *textWriter) { writeExecution(w, result, webhooks) }}
	addExecutionWarnings(&r, result)
	addExecutionFailures(&r, result)
	return r
}

// addExecutionWarnings adds the warnings of an execution: the resources
// left in aptly although the configuration does not have them (REQ-034),
// the packages missing from the directory of a local repo (REQ-039), and
// the snapshots that aptly did not allow removing (REQ-073).
//
// This function was written by an AI agent (Claude).
func addExecutionWarnings(r *report, result app.ExecutionResult) {
	for _, resource := range result.Unmanaged {
		r.warn("%s %s is in aptly but not in the configuration%s", resource.Kind, resource.Name, app.WithSnapshots(len(resource.Snapshots)))
	}
	for _, missing := range result.MissingPackages {
		for _, pkg := range missing.Packages {
			r.warn("package %s of local repo %s is not in its directory", pkg.Key, missing.Repo)
		}
	}
	for _, kept := range result.Kept {
		r.warn("snapshot %s of %s is kept because aptly does not allow removing it: %v", kept.Snapshot, kept.Resource, kept.Reason)
	}
}

// addExecutionFailures adds the failures of an execution: its failed
// changes, its resources that differ from the configuration, and the
// failures that belong to no change.
//
// This function was written by an AI agent (Claude).
func addExecutionFailures(r *report, result app.ExecutionResult) {
	for _, change := range result.Changes {
		if change.Err != nil {
			r.fail(messageStepFailed, fmt.Errorf("%s: %w", describeChange(change), change.Err))
		}
	}
	for _, d := range result.Discrepancies {
		r.fail(messageDiffers, errors.New(describeDiscrepancy(d)))
	}
	for _, err := range result.Errors {
		r.fail(messageExecutionFailed, err)
	}
}

// writeExecution writes the result of an execution as text.
//
// This function was written by an AI agent (Claude).
func writeExecution(w *textWriter, result app.ExecutionResult, webhooks []webhook.Webhook) {
	if result.DryRun {
		w.line("dry run: nothing has been changed")
	}
	for _, ref := range result.ToCreate {
		w.line("to create: %s", ref)
	}
	for _, change := range result.Changes {
		switch {
		case change.Err != nil:
			w.line("failed: %s", describeChange(change))
		case result.DryRun:
			w.line("would do: %s", describeChange(change))
		default:
			w.line("done: %s", describeChange(change))
		}
	}
	for _, waiting := range result.Waiting {
		w.line("waiting: %s for %s", waiting.Resource, strings.Join(waiting.For, ", "))
	}
	for _, blocked := range result.Blocked {
		w.line("blocked: %s", describeBlocked(blocked))
	}
	if result.DatabaseCleaned {
		w.line("aptly database has been cleaned up")
	}
	if result.Timer != "" {
		w.line("timer: %s", strings.ReplaceAll(string(result.Timer), "_", " "))
	}
	for _, hook := range webhooks {
		w.line("webhook that would be sent: %s %s", hook.Event, hook.ID)
	}
	if len(result.Changes) == 0 && len(result.ToCreate) == 0 && !result.Failed() {
		w.line("nothing to do")
	}
}

// describeBlocked writes a blocked resource as text, with the failed
// resources it depends on.
//
// This function was written by an AI agent (Claude).
func describeBlocked(blocked domain.BlockedResource) string {
	by := make([]string, 0, len(blocked.By))
	for _, ref := range blocked.By {
		by = append(by, ref.String())
	}
	return blocked.Resource.String() + " by " + strings.Join(by, ", ")
}

// timerView is the result of timer show and timer install in the JSON
// document (REQ-090).
//
// This type was written by an AI agent (Claude).
type timerView struct {
	// DryRun says that timer install changed nothing.
	DryRun bool `json:"dry_run"`
	// Installed says that the units were installed.
	Installed bool `json:"installed"`
	// Units are the service and the timer, with their paths and contents.
	Units []unitView `json:"units"`
}

// unitView is a systemd unit in the JSON document.
//
// This type was written by an AI agent (Claude).
type unitView struct {
	// Path is where the unit is written.
	Path string `json:"path"`
	// Content is the text of the unit.
	Content string `json:"content"`
}

// timerReport is the report of timer show and timer install: the units,
// and a warning when the user timer does not run without a session.
//
// This function was written by an AI agent (Claude).
func timerReport(result app.TimerResult) report {
	units := []domain.TimerUnit{result.Units.Service, result.Units.Timer}
	view := timerView{DryRun: result.DryRun, Installed: result.Installed}
	for _, unit := range units {
		view.Units = append(view.Units, unitView(unit))
	}
	r := report{result: view, text: func(w *textWriter) {
		for _, unit := range units {
			w.line("# %s", unit.Path)
			w.text(unit.Content)
		}
		switch {
		case result.DryRun:
			w.line("dry run: the units have not been installed")
		case result.Installed:
			w.line("the units have been installed")
		}
	}}
	if result.LingeringError != nil {
		r.warn("lingering of the user cannot be checked: %v", result.LingeringError)
	} else if !result.Lingering {
		r.warn("the user timer does not run without a session unless lingering is enabled (loginctl enable-linger)")
	}
	return r
}
