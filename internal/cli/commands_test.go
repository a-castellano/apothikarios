//go:build integration_tests || unit_tests || cli_tests || cli_unit_tests

package cli

import (
	"slices"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
)

// commandCase is a command of decision 0008, with the options it accepts
// and the use case it runs.
//
// This type was written by an AI agent (Claude).
type commandCase struct {
	// args are the command and its arguments.
	args []string
	// dryRun says that it accepts --dry-run.
	dryRun bool
	// output says that it accepts --output.
	output bool
	// expect sets the call to the use case, with the dry run expected.
	expect func(h *harness, dryRun bool)
}

// commandCases are every command of decision 0008. The case of mirror
// update was added for the manual mirror update milestone.
//
// This function was written by an AI agent (Claude).
func commandCases() []commandCase {
	anything := gomock.Any()
	return []commandCase{
		{args: []string{"config", "init"}, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().InitConfiguration(anything).Return(nil)
		}},
		{args: []string{"config", "check"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().CheckConfiguration(anything).Return(app.ConfigCheckResult{}, nil)
		}},
		{args: []string{"state", "check"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().CheckState(anything).Return(app.StateCheckResult{}, nil)
		}},
		{args: []string{"state", "maintain"}, dryRun: true, expect: func(h *harness, dryRun bool) {
			h.useCases.EXPECT().MaintainState(anything, dryRun).Return(app.ExecutionResult{DryRun: dryRun}, nil)
		}},
		{args: []string{"mirror", "list"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().ListMirrors(anything).Return(nil, nil)
		}},
		{args: []string{"mirror", "inspect", "nodejs"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().InspectMirror(anything, "nodejs").Return(app.MirrorInfo{}, nil)
		}},
		{args: []string{"mirror", "update", "nodejs"}, dryRun: true, expect: func(h *harness, dryRun bool) {
			h.useCases.EXPECT().UpdateMirror(anything, "nodejs", dryRun).Return(app.ExecutionResult{DryRun: dryRun}, nil)
		}},
		{args: []string{"local-repo", "list"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().ListLocalRepos(anything).Return(nil, nil)
		}},
		{args: []string{"local-repo", "inspect", "tools"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().InspectLocalRepo(anything, "tools").Return(app.LocalRepoInfo{}, nil)
		}},
		{args: []string{"local-repo", "packages", "tools"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().ListLocalRepoPackages(anything, "tools").Return(nil, nil)
		}},
		{args: []string{"local-repo", "sync", "tools"}, dryRun: true, expect: func(h *harness, dryRun bool) {
			h.useCases.EXPECT().SyncLocalRepo(anything, "tools", dryRun).Return(app.ExecutionResult{DryRun: dryRun}, nil)
		}},
		{args: []string{"merge", "list"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().ListMerges(anything).Return(nil, nil)
		}},
		{args: []string{"merge", "inspect", "ubuntu"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().InspectMerge(anything, "ubuntu").Return(app.MergeInfo{}, nil)
		}},
		{args: []string{"publication", "list"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().ListPublications(anything).Return(nil, nil)
		}},
		{args: []string{"publication", "inspect", "ubuntu"}, output: true, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().InspectPublication(anything, "ubuntu").Return(app.PublicationInfo{}, nil)
		}},
		{args: []string{"snapshot", "create", "mirror", "nodejs"}, dryRun: true, expect: func(h *harness, dryRun bool) {
			h.useCases.EXPECT().CreateSnapshot(anything, domain.KindMirror, "nodejs", dryRun).Return(app.ExecutionResult{DryRun: dryRun}, nil)
		}},
		{args: []string{"snapshot", "create", "local-repo", "tools"}, dryRun: true, expect: func(h *harness, dryRun bool) {
			h.useCases.EXPECT().CreateSnapshot(anything, domain.KindLocalRepo, "tools", dryRun).Return(app.ExecutionResult{DryRun: dryRun}, nil)
		}},
		{args: []string{"timer", "show"}, expect: func(h *harness, _ bool) {
			h.useCases.EXPECT().ShowTimer(anything).Return(app.TimerResult{Lingering: true}, nil)
		}},
		{args: []string{"timer", "install"}, dryRun: true, expect: func(h *harness, dryRun bool) {
			h.useCases.EXPECT().InstallTimer(anything, dryRun).Return(app.TimerResult{Lingering: true, DryRun: dryRun, Installed: !dryRun}, nil)
		}},
	}
}

// with returns the arguments of a case followed by more.
//
// This function was written by an AI agent (Claude).
func with(args []string, more ...string) []string {
	return append(slices.Clone(args), more...)
}

// TestCommands checks that every command of decision 0008 exists with its
// arguments and runs its use case, that --dry-run reaches the use case of
// the commands that can change something and is a usage error on the
// others, that --output json gives a JSON document on the commands that
// report information and is a usage error on the others, and that a missing
// or an extra argument is a usage error that runs nothing.
//
// This test was written by an AI agent (Claude).
func TestCommands(t *testing.T) {
	for _, tc := range commandCases() {
		name := strings.Join(tc.args, " ")
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			tc.expect(h, false)
			if code := h.run(t, tc.args...); code != ExitOK {
				t.Fatalf("exit code %d, output %s", code, h.stdout.String())
			}
		})
		t.Run(name+" --dry-run", func(t *testing.T) {
			h := newHarness(t)
			if !tc.dryRun {
				expectUsageError(t, h, with(tc.args, "--dry-run"), "unknown flag: --dry-run")
				return
			}
			tc.expect(h, true)
			h.dryRun.EXPECT().Webhooks(gomock.Any(), gomock.Any()).Return(nil).MaxTimes(1)
			if code := h.run(t, with(tc.args, "--dry-run")...); code != ExitOK {
				t.Fatalf("exit code %d, output %s", code, h.stdout.String())
			}
		})
		t.Run(name+" --output json", func(t *testing.T) {
			h := newHarness(t)
			if !tc.output {
				expectUsageError(t, h, with(tc.args, "--output", "json"), "unknown flag: --output")
				return
			}
			tc.expect(h, false)
			if code := h.run(t, with(tc.args, "--output", "json")...); code != ExitOK {
				t.Fatalf("exit code %d, output %s", code, h.stdout.String())
			}
			if _, found := h.document(t)["result"]; !found {
				t.Fatalf("no result in %s", h.stdout.String())
			}
		})
		t.Run(name+" with an extra argument", func(t *testing.T) {
			expectUsageError(t, newHarness(t), with(tc.args, "extra"), "")
		})
		if len(tc.args) > 2 {
			t.Run(name+" without its last argument", func(t *testing.T) {
				expectUsageError(t, newHarness(t), tc.args[:len(tc.args)-1], "")
			})
		}
	}
}

// expectUsageError runs a command line that is not valid and checks that it
// exits with 1, logs the error and runs no use case: the mocks fail the
// test on any call.
//
// This function was written by an AI agent (Claude).
func expectUsageError(t *testing.T, h *harness, args []string, message string) {
	t.Helper()
	if code := h.run(t, args...); code != ExitNotStarted {
		t.Fatalf("%v: exit code %d, want %d", args, code, ExitNotStarted)
	}
	records, _ := h.logRecords(t)
	if len(records) != 1 || records[0]["level"] != "ERROR" || records[0]["msg"] != "command line is not valid" ||
		!strings.Contains(records[0]["error"].(string), message) {
		t.Fatalf("%v: records %v", args, records)
	}
	if !strings.Contains(h.stderr.String(), "apothikarios --help") {
		t.Fatalf("%v: no hint in %q", args, h.stderr.String())
	}
}

// TestUsageErrors checks the other command lines that are not valid: an
// unknown command or noun, an unknown kind for snapshot create, and an
// --output that is neither text nor json.
//
// This test was written by an AI agent (Claude).
func TestUsageErrors(t *testing.T) {
	tests := map[string][]string{
		"unknown command":       {"repo", "list"},
		"unknown verb":          {"mirror", "delete", "nodejs"},
		"kind of snapshot":      {"snapshot", "create", "merge", "ubuntu"},
		"output format":         {"mirror", "list", "--output", "yaml"},
		"unknown global option": {"--verbose", "mirror", "list"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			expectUsageError(t, newHarness(t), args, "")
		})
	}
}

// TestHelpAndVersion checks that every command accepts --help, that a noun
// alone prints its help, and that --version prints the version of the
// executable, or dev when it was built without one.
//
// This test was written by an AI agent (Claude).
func TestHelpAndVersion(t *testing.T) {
	for _, tc := range commandCases() {
		h := newHarness(t)
		if code := h.run(t, with(tc.args, "--help")...); code != ExitOK || !strings.Contains(h.stdout.String(), "Usage:") {
			t.Fatalf("%v --help: exit code %d, output %s", tc.args, code, h.stdout.String())
		}
	}
	h := newHarness(t)
	if code := h.run(t, "mirror"); code != ExitOK || !strings.Contains(h.stdout.String(), "inspect") {
		t.Fatalf("noun alone: exit code %d, output %s", code, h.stdout.String())
	}
	h = newHarness(t)
	if code := h.run(t, "--version"); code != ExitOK || h.stdout.String() != "apothikarios 1.2.3\n" {
		t.Fatalf("--version: exit code %d, output %q", code, h.stdout.String())
	}
	var stdout strings.Builder
	code := Run(t.Context(), Environment{Stdout: &stdout, Stderr: &stdout}, []string{"--version"})
	if code != ExitOK || stdout.String() != "apothikarios dev\n" {
		t.Fatalf("--version without a version: exit code %d, output %q", code, stdout.String())
	}
}

// TestConfigFlag checks that --config reaches the factory, before or after
// the command, and that the terminal does too.
//
// This test was written by an AI agent (Claude).
func TestConfigFlag(t *testing.T) {
	h := newHarness(t)
	h.terminal = &fakeTerminal{}
	h.useCases.EXPECT().ListMirrors(gomock.Any()).Return(nil, nil).Times(2)
	h.run(t, "--config", "/etc/one.yaml", "mirror", "list")
	h.run(t, "mirror", "list", "--config", "/etc/two.yaml")
	if len(h.settings) != 2 || h.settings[0].ConfigFlag != "/etc/one.yaml" || h.settings[1].ConfigFlag != "/etc/two.yaml" || h.settings[0].Terminal != h.terminal {
		t.Fatalf("settings %+v", h.settings)
	}
}
