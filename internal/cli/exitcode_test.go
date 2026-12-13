//go:build integration_tests || unit_tests || cli_tests || cli_unit_tests

package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/config"
)

// TestExitCode checks the exit code of each kind of error (decision 0008,
// and the codes the developer settled for the other errors).
//
// This test was written by an AI agent (Claude).
func TestExitCode(t *testing.T) {
	held := &domain.LockHeldError{Holder: domain.LockHolder{PID: 7}}
	tests := []struct {
		name      string
		err       error
		scheduled bool
		want      int
	}{
		{"no error", nil, false, ExitOK},
		{"scheduled execution rejected by the lock", fmt.Errorf("wrapped: %w", held), true, ExitOK},
		{"manual execution rejected by the lock", held, false, ExitLockHeld},
		{"aptly unavailable", fmt.Errorf("%w: timeout", domain.ErrAptlyUnavailable), false, ExitAptlyUnavailable},
		{"aptly too old", domain.ErrUnsupportedAptlyVersion, true, ExitAptlyUnavailable},
		{"invalid configuration", &app.InvalidConfigurationError{Err: errors.New("bad")}, false, ExitNotStarted},
		{"configuration file already there", fmt.Errorf("%w: /etc/x", config.ErrExists), false, ExitNotStarted},
		{"configuration file not created", errNotCreated, false, ExitNotStarted},
		{"resource not found", app.ErrResourceNotFound, false, ExitFailed},
		{"any other error", errors.New("state file cannot be read"), false, ExitFailed},
	}
	for _, tc := range tests {
		if got := exitCode(tc.err, tc.scheduled); got != tc.want {
			t.Errorf("%s: exit code %d, want %d", tc.name, got, tc.want)
		}
	}
}

// TestExitCodesOfCommands checks each exit code through the command line:
// 1 for an invalid configuration, with each problem as an error; 2 for
// failed resources, for a state that needs attention and for a resource
// that does not exist; 3 for an execution aborted because aptly is not
// available, whose error is reported once; and 0 and 4 for a scheduled and
// a manual execution rejected by the lock, the scheduled one with a
// warning instead of an error. The cases of mirror update, 2, 3 and 4, were
// added for the manual mirror update milestone.
//
// This test was written by an AI agent (Claude).
func TestExitCodesOfCommands(t *testing.T) {
	anything := gomock.Any()
	held := &domain.LockHeldError{Holder: domain.LockHolder{PID: 7, Machine: "repo", StartedAt: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)}}
	unavailable := fmt.Errorf("%w: connection refused", domain.ErrAptlyUnavailable)
	tests := []struct {
		name     string
		terminal domain.Terminal
		args     []string
		expect   func(h *harness)
		code     int
		errors   []string
		warnings []string
	}{
		{
			name: "invalid configuration", args: []string{"state", "maintain"}, code: ExitNotStarted,
			expect: func(h *harness) {
				problems := []error{errors.New("mirror nodejs: url is missing"), errors.New("merge ubuntu: unknown source")}
				h.useCases.EXPECT().MaintainState(anything, false).Return(app.ExecutionResult{}, &app.InvalidConfigurationError{Problems: problems, Err: errors.Join(problems...)})
			},
			errors: []string{"configuration is not valid: mirror nodejs: url is missing", "configuration is not valid: merge ubuntu: unknown source"},
		},
		{
			name: "failed resource", args: []string{"state", "maintain"}, code: ExitFailed,
			expect: func(h *harness) {
				failed := domain.Change{Event: domain.EventMirrorUpdated, Resource: domain.ResourceRef{Kind: domain.KindMirror, Name: "nodejs"}, Err: errors.New("download failed")}
				h.useCases.EXPECT().MaintainState(anything, false).Return(app.ExecutionResult{Changes: []domain.Change{failed}}, nil)
			},
			errors: []string{"step has failed: mirror.updated  mirror nodejs: download failed"},
		},
		{
			name: "state that needs attention", args: []string{"state", "check"}, code: ExitFailed,
			expect: func(h *harness) {
				h.useCases.EXPECT().CheckState(anything).Return(app.StateCheckResult{Unmanaged: []domain.UnmanagedResource{{Kind: domain.KindMirror, Name: "old"}}}, nil)
			},
		},
		{
			name: "resource not found", args: []string{"mirror", "inspect", "nope"}, code: ExitFailed,
			expect: func(h *harness) {
				h.useCases.EXPECT().InspectMirror(anything, "nope").Return(app.MirrorInfo{}, fmt.Errorf("%w: aptly has no mirror nope", app.ErrResourceNotFound))
			},
			errors: []string{"mirror cannot be inspected: resource not found: aptly has no mirror nope"},
		},
		{
			name: "aptly not available", args: []string{"state", "maintain"}, code: ExitAptlyUnavailable,
			expect: func(h *harness) {
				aborted := domain.Change{Event: domain.EventExecutionAborted, Err: unavailable}
				h.useCases.EXPECT().MaintainState(anything, false).Return(app.ExecutionResult{Aborted: true, Changes: []domain.Change{aborted}}, unavailable)
			},
			errors: []string{"step has failed: execution.aborted: aptly is not available: connection refused"},
		},
		{
			name: "aptly too old", args: []string{"mirror", "list"}, code: ExitAptlyUnavailable,
			expect: func(h *harness) {
				h.useCases.EXPECT().ListMirrors(anything).Return(nil, domain.ErrUnsupportedAptlyVersion)
			},
			errors: []string{"mirrors cannot be listed: the version of aptly is not supported"},
		},
		{
			name: "scheduled execution rejected by the lock", args: []string{"state", "maintain"}, code: ExitOK,
			terminal: &fakeTerminal{interactive: false},
			expect: func(h *harness) {
				h.useCases.EXPECT().MaintainState(anything, false).Return(app.ExecutionResult{}, held)
			},
			warnings: []string{"scheduled execution is rejected because another execution is running: another execution holds the lock: process 7 on repo, since 2026-12-12T10:00:00Z"},
		},
		{
			name: "manual execution rejected by the lock", args: []string{"local-repo", "sync", "tools"}, code: ExitLockHeld,
			terminal: &fakeTerminal{interactive: true},
			expect: func(h *harness) {
				h.useCases.EXPECT().SyncLocalRepo(anything, "tools", false).Return(app.ExecutionResult{}, held)
			},
			errors: []string{"local repo cannot be synchronized: another execution holds the lock: process 7 on repo, since 2026-12-12T10:00:00Z"},
		},
		{
			name: "mirror update with a failed resource", args: []string{"mirror", "update", "nodejs"}, code: ExitFailed,
			expect: func(h *harness) {
				failed := domain.Change{Event: domain.EventMirrorUpdated, Resource: domain.ResourceRef{Kind: domain.KindMirror, Name: "nodejs"}, Err: errors.New("download failed")}
				h.useCases.EXPECT().UpdateMirror(anything, "nodejs", false).Return(app.ExecutionResult{Changes: []domain.Change{failed}}, nil)
			},
			errors: []string{"step has failed: mirror.updated  mirror nodejs: download failed"},
		},
		{
			name: "mirror update with aptly not available", args: []string{"mirror", "update", "nodejs"}, code: ExitAptlyUnavailable,
			expect: func(h *harness) {
				aborted := domain.Change{Event: domain.EventExecutionAborted, Err: unavailable}
				h.useCases.EXPECT().UpdateMirror(anything, "nodejs", false).Return(app.ExecutionResult{Aborted: true, Changes: []domain.Change{aborted}}, unavailable)
			},
			errors: []string{"step has failed: execution.aborted: aptly is not available: connection refused"},
		},
		{
			name: "mirror update rejected by the lock", args: []string{"mirror", "update", "nodejs"}, code: ExitLockHeld,
			terminal: &fakeTerminal{interactive: true},
			expect: func(h *harness) {
				h.useCases.EXPECT().UpdateMirror(anything, "nodejs", false).Return(app.ExecutionResult{}, held)
			},
			errors: []string{"mirror cannot be updated: another execution holds the lock: process 7 on repo, since 2026-12-12T10:00:00Z"},
		},
		{
			name: "config init over an existing file", args: []string{"config", "init"}, code: ExitNotStarted,
			expect: func(h *harness) {
				h.useCases.EXPECT().InitConfiguration(anything).Return(fmt.Errorf("%w: /etc/apothikarios/config.yaml", config.ErrExists))
			},
			errors: []string{"configuration file cannot be created: the configuration file already exists: /etc/apothikarios/config.yaml"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			h.terminal = tc.terminal
			tc.expect(h)
			if code := h.run(t, tc.args...); code != tc.code {
				t.Fatalf("exit code %d, want %d; output %s", code, tc.code, h.stdout.String())
			}
			records, lines := h.logRecords(t)
			var errorMessages []string
			for _, record := range records {
				errorMessages = append(errorMessages, record["msg"].(string)+": "+record["error"].(string))
			}
			if !slices.Equal(errorMessages, tc.errors) {
				t.Fatalf("errors %q, want %q", errorMessages, tc.errors)
			}
			var warnings []string
			for _, line := range lines {
				if warning, found := strings.CutPrefix(line, "warning: "); found {
					warnings = append(warnings, warning)
				}
			}
			if !slices.Equal(warnings, tc.warnings) {
				t.Fatalf("warnings %q, want %q", warnings, tc.warnings)
			}
		})
	}
}

// TestUseCaseErrors checks that a use case that fails while it runs ends
// the command with 2 and reports the error with what the command was
// trying to do. The case of mirror update, with a mirror that is not in the
// configuration, was added for the manual mirror update milestone.
//
// This test was written by an AI agent (Claude).
func TestUseCaseErrors(t *testing.T) {
	anything := gomock.Any()
	failure := errors.New("state file cannot be read")
	tests := []struct {
		args    []string
		message string
		expect  func(h *harness)
	}{
		{[]string{"local-repo", "list"}, "local repos cannot be listed", func(h *harness) { h.useCases.EXPECT().ListLocalRepos(anything).Return(nil, failure) }},
		{[]string{"local-repo", "inspect", "tools"}, "local repo cannot be inspected", func(h *harness) {
			h.useCases.EXPECT().InspectLocalRepo(anything, "tools").Return(app.LocalRepoInfo{}, failure)
		}},
		{[]string{"local-repo", "packages", "tools"}, "packages of the local repo cannot be listed", func(h *harness) {
			h.useCases.EXPECT().ListLocalRepoPackages(anything, "tools").Return(nil, failure)
		}},
		{[]string{"merge", "list"}, "merges cannot be listed", func(h *harness) { h.useCases.EXPECT().ListMerges(anything).Return(nil, failure) }},
		{[]string{"merge", "inspect", "web"}, "merge cannot be inspected", func(h *harness) {
			h.useCases.EXPECT().InspectMerge(anything, "web").Return(app.MergeInfo{}, failure)
		}},
		{[]string{"publication", "list"}, "publications cannot be listed", func(h *harness) { h.useCases.EXPECT().ListPublications(anything).Return(nil, failure) }},
		{[]string{"publication", "inspect", "ubuntu"}, "publication cannot be inspected", func(h *harness) {
			h.useCases.EXPECT().InspectPublication(anything, "ubuntu").Return(app.PublicationInfo{}, failure)
		}},
		{[]string{"state", "check"}, "state cannot be checked", func(h *harness) { h.useCases.EXPECT().CheckState(anything).Return(app.StateCheckResult{}, failure) }},
		{[]string{"mirror", "update", "nodejs"}, "mirror cannot be updated", func(h *harness) {
			h.useCases.EXPECT().UpdateMirror(anything, "nodejs", false).Return(app.ExecutionResult{}, fmt.Errorf("%w: mirror nodejs is not in the configuration", app.ErrResourceNotFound))
		}},
		{[]string{"snapshot", "create", "mirror", "nodejs"}, "snapshot cannot be created", func(h *harness) {
			h.useCases.EXPECT().CreateSnapshot(anything, domain.KindMirror, "nodejs", false).Return(app.ExecutionResult{}, failure)
		}},
		{[]string{"timer", "show"}, "timer cannot be shown", func(h *harness) {
			h.useCases.EXPECT().ShowTimer(anything).Return(app.TimerResult{}, domain.ErrNoExecutionSchedule)
		}},
		{[]string{"timer", "install"}, "timer cannot be installed", func(h *harness) {
			h.useCases.EXPECT().InstallTimer(anything, false).Return(app.TimerResult{}, failure)
		}},
	}
	for _, tc := range tests {
		h := newHarness(t)
		tc.expect(h)
		if code := h.run(t, tc.args...); code != ExitFailed {
			t.Fatalf("%v: exit code %d", tc.args, code)
		}
		records, lines := h.logRecords(t)
		if len(lines) != 0 || len(records) != 1 || records[0]["msg"] != tc.message {
			t.Fatalf("%v: lines %q, records %v", tc.args, lines, records)
		}
	}
}
