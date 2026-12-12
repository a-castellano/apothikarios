//go:build integration_tests || unit_tests || state_tests || state_unit_tests

package state

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// statePath returns the path of a state file in a new temporary directory.
//
// This function was written by an AI agent (Claude).
func statePath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), FileName)
}

// writeState writes a state file with the given text and returns its path.
//
// This function was written by an AI agent (Claude).
func writeState(t *testing.T, text string) string {
	t.Helper()
	path := statePath(t)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// actionKey returns the key of an action.
//
// This function was written by an AI agent (Claude).
func actionKey(kind domain.ResourceKind, name, field string) domain.ActionKey {
	return domain.ActionKey{Resource: domain.ResourceRef{Kind: kind, Name: name}, Field: field}
}

// sampleState returns a state with a last execution and two actions, one
// of them not yet successful. Its dates are not in UTC, to check that the
// file stores them in UTC.
//
// This function was written by an AI agent (Claude).
func sampleState() domain.State {
	madrid := time.FixedZone("CET", 3600)
	return domain.State{
		LastExecution: &domain.ExecutionRecord{
			StartedAt:  time.Date(2026, 12, 12, 4, 0, 0, 0, madrid),
			FinishedAt: time.Date(2026, 12, 12, 4, 5, 30, 0, madrid),
			Result:     domain.ExecutionSuccess,
		},
		Actions: map[domain.ActionKey]domain.ActionRecord{
			actionKey(domain.KindMirror, "nodejs", "update_schedule"): {
				FirstSeen:   time.Date(2026, 11, 20, 11, 15, 0, 0, madrid),
				LastSuccess: time.Date(2026, 12, 12, 4, 2, 0, 0, madrid),
			},
			actionKey(domain.KindMirror, "nodejs", "snapshot_clean_schedule"): {
				FirstSeen: time.Date(2026, 11, 20, 11, 15, 0, 0, madrid),
			},
		},
	}
}

// sampleText is the state file of sampleState.
const sampleText = `{
  "version": 1,
  "last_execution": {
    "started_at": "2026-12-12T03:00:00Z",
    "finished_at": "2026-12-12T03:05:30Z",
    "result": "success"
  },
  "resources": {
    "mirror": {
      "nodejs": {
        "snapshot_clean_schedule": {
          "first_seen": "2026-11-20T10:15:00Z"
        },
        "update_schedule": {
          "first_seen": "2026-11-20T10:15:00Z",
          "last_success": "2026-12-12T03:02:00Z"
        }
      }
    }
  }
}
`

// TestLoadMissingState checks that a missing state file is the empty state
// of a first execution, and that loading it does not create it.
//
// This test was written by an AI agent (Claude).
func TestLoadMissingState(t *testing.T) {
	path := statePath(t)
	state, err := NewStore(path).LoadState(context.Background())
	if err != nil || state.LastExecution != nil || len(state.Actions) != 0 {
		t.Fatalf("got %+v, %v", state, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the state file was created: %v", err)
	}
}

// TestSaveAndLoadState checks the JSON format of decision 0007, with dates
// in UTC and RFC 3339, and that loading it gives the state that was saved.
//
// This test was written by an AI agent (Claude).
func TestSaveAndLoadState(t *testing.T) {
	path := statePath(t)
	store := NewStore(path)
	if err := store.SaveState(context.Background(), sampleState()); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(text) != sampleText {
		t.Fatalf("got\n%s\nwant\n%s", text, sampleText)
	}

	loaded, err := store.LoadState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := sampleState()
	if !loaded.LastExecution.StartedAt.Equal(want.LastExecution.StartedAt) ||
		!loaded.LastExecution.FinishedAt.Equal(want.LastExecution.FinishedAt) ||
		loaded.LastExecution.Result != want.LastExecution.Result ||
		loaded.LastExecution.StartedAt.Location() != time.UTC {
		t.Fatalf("last execution: got %+v", loaded.LastExecution)
	}
	if len(loaded.Actions) != len(want.Actions) {
		t.Fatalf("actions: got %v", loaded.Actions)
	}
	for key, record := range want.Actions {
		got := loaded.Actions[key]
		if !got.FirstSeen.Equal(record.FirstSeen) || !got.LastSuccess.Equal(record.LastSuccess) {
			t.Fatalf("%s: got %+v, want %+v", key, got, record)
		}
	}
}

// TestSaveEmptyState checks the state file of the empty state.
//
// This test was written by an AI agent (Claude).
func TestSaveEmptyState(t *testing.T) {
	path := statePath(t)
	store := NewStore(path)
	if err := store.SaveState(context.Background(), domain.State{}); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\n  \"version\": 1,\n  \"resources\": {}\n}\n"; string(text) != want {
		t.Fatalf("got %q, want %q", text, want)
	}
	state, err := store.LoadState(context.Background())
	if err != nil || !reflect.DeepEqual(state, domain.State{Actions: map[domain.ActionKey]domain.ActionRecord{}}) {
		t.Fatalf("got %+v, %v", state, err)
	}
}

// TestLoadInvalidState checks that a state file that is not valid JSON, or
// that does not follow the format, is an *InvalidStateError that names the
// file and says what is wrong.
//
// This test was written by an AI agent (Claude).
func TestLoadInvalidState(t *testing.T) {
	execution := func(started, finished, result string) string {
		return `{"version": 1, "last_execution": {"started_at": "` + started + `", "finished_at": "` + finished + `", "result": "` + result + `"}, "resources": {}}`
	}
	action := func(fields string) string {
		return `{"version": 1, "resources": {"mirror": {"nodejs": {"update_schedule": {` + fields + `}}}}}`
	}
	const day = "2026-12-12T03:00:00Z"
	cases := map[string]struct{ text, problem string }{
		"not JSON":                    {"version = 1", "invalid character"},
		"truncated":                   {`{"version": 1, "resources": {`, "unexpected EOF"},
		"unknown key":                 {`{"version": 1, "resources": {}, "updated": true}`, "updated"},
		"another version":             {`{"version": 2, "resources": {}}`, "version 2 is not supported"},
		"unknown kind":                {`{"version": 1, "resources": {"package": {}}}`, `"package" is not a kind of resource`},
		"unknown result":              {execution(day, day, "partial"), `last_execution: result "partial"`},
		"started_at not a date":       {execution("yesterday", day, "success"), `last_execution: started_at: "yesterday"`},
		"finished_at not a date":      {execution(day, "2026-12-12 03:00", "failure"), `last_execution: finished_at: "2026-12-12 03:00"`},
		"first_seen missing":          {action(""), `mirror nodejs update_schedule: first_seen: ""`},
		"last_success not a date":     {action(`"first_seen": "` + day + `", "last_success": "today"`), `last_success: "today"`},
		"unknown key of an action":    {action(`"first_seen": "` + day + `", "runs": 3`), "runs"},
		"date not a string":           {action(`"first_seen": 20261212`), "first_seen"},
		"version not a number":        {`{"version": "1", "resources": {}}`, "version"},
		"resources not an object":     {`{"version": 1, "resources": []}`, "resources"},
		"last_execution not an object": {`{"version": 1, "last_execution": "today", "resources": {}}`, "last_execution"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			path := writeState(t, c.text)
			_, err := NewStore(path).LoadState(context.Background())
			var invalid *InvalidStateError
			if !errors.As(err, &invalid) || invalid.Path != path {
				t.Fatalf("got %v, want an *InvalidStateError", err)
			}
			if !strings.Contains(err.Error(), "the state file "+path+" is not valid: ") || !strings.Contains(err.Error(), c.problem) {
				t.Fatalf("got %q, want it to say %q", err, c.problem)
			}
			if invalid.Unwrap() == nil {
				t.Fatal("no cause")
			}
		})
	}
}

// TestLoadUnreadableState checks that a state file that cannot be read is
// an error, but not an *InvalidStateError. A directory in place of the file
// cannot be read even by root, who runs the tests in the development
// container.
//
// This test was written by an AI agent (Claude).
func TestLoadUnreadableState(t *testing.T) {
	path := statePath(t)
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := NewStore(path).LoadState(context.Background())
	var invalid *InvalidStateError
	if err == nil || errors.As(err, &invalid) || !errors.Is(err, syscall.EISDIR) {
		t.Fatalf("got %v", err)
	}
}

// entries returns the names of the files in a directory.
//
// This function was written by an AI agent (Claude).
func entries(t *testing.T, directory string) []string {
	t.Helper()
	list, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(list))
	for _, entry := range list {
		names = append(names, entry.Name())
	}
	return names
}

// TestSaveFailureKeepsPreviousFile checks that a write that fails before the
// new content is complete on the disk leaves the previous state file as it
// was, and no temporary file behind.
//
// This test was written by an AI agent (Claude).
func TestSaveFailureKeepsPreviousFile(t *testing.T) {
	path := statePath(t)
	store := NewStore(path)
	if err := store.SaveState(context.Background(), sampleState()); err != nil {
		t.Fatal(err)
	}

	cause := errors.New("disk full")
	original := syncFile
	syncFile = func(*os.File) error { return cause }
	t.Cleanup(func() { syncFile = original })
	if err := store.SaveState(context.Background(), domain.State{}); !errors.Is(err, cause) {
		t.Fatalf("got %v", err)
	}

	text, err := os.ReadFile(path)
	if err != nil || string(text) != sampleText {
		t.Fatalf("the previous file changed: %q, %v", text, err)
	}
	if names := entries(t, filepath.Dir(path)); !reflect.DeepEqual(names, []string{FileName}) {
		t.Fatalf("files left: %v", names)
	}
}

// TestSaveRenameFailure checks that when the temporary file cannot replace
// the state file, here because a directory that is not empty is in its
// place, the error is reported and the temporary file is removed.
//
// This test was written by an AI agent (Claude).
func TestSaveRenameFailure(t *testing.T) {
	path := statePath(t)
	if err := os.MkdirAll(filepath.Join(path, "inside"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := NewStore(path).SaveState(context.Background(), domain.State{}); err == nil || !strings.Contains(err.Error(), "renaming") {
		t.Fatalf("got %v", err)
	}
	if names := entries(t, filepath.Dir(path)); !reflect.DeepEqual(names, []string{FileName}) {
		t.Fatalf("files left: %v", names)
	}
}

// TestSaveDirectoryFailure checks that a state directory that cannot be
// created, because a file is in the place of a parent, is an error.
//
// This test was written by an AI agent (Claude).
func TestSaveDirectoryFailure(t *testing.T) {
	parent := writeState(t, "")
	if err := NewStore(filepath.Join(parent, "apothikarios", FileName)).SaveState(context.Background(), domain.State{}); err == nil {
		t.Fatal("expected an error")
	}
}

// TestConcurrentReadersSeeCompleteFiles checks that a reader of the state
// file always finds a complete file, the previous one or the new one, while
// another goroutine keeps writing it.
//
// This test was written by an AI agent (Claude).
func TestConcurrentReadersSeeCompleteFiles(t *testing.T) {
	path := statePath(t)
	store := NewStore(path)
	if err := store.SaveState(context.Background(), domain.State{}); err != nil {
		t.Fatal(err)
	}
	empty, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		for i := range 200 {
			state := domain.State{}
			if i%2 == 0 {
				state = sampleState()
			}
			if err := store.SaveState(context.Background(), state); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()

	for reads := 0; ; reads++ {
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%d complete reads", reads)
			return
		default:
		}
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(text) != sampleText && string(text) != string(empty) {
			t.Fatalf("partial file read: %q", text)
		}
	}
}

// permissions returns the permission bits of a path.
//
// This function was written by an AI agent (Claude).
func permissions(t *testing.T, path string) fs.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

// withUmask runs a function with the given umask of the process.
//
// This function was written by an AI agent (Claude).
func withUmask(umask int, run func()) {
	previous := syscall.Umask(umask)
	defer syscall.Umask(previous)
	run()
}

// TestModes checks that the missing directories are created with mode 0700
// and the state file and the lock file with mode 0600, whatever the umask,
// and that the directories and files that already exist keep their modes.
//
// This test was written by an AI agent (Claude).
func TestModes(t *testing.T) {
	for _, umask := range []int{0o022, 0o077, 0o377} {
		base := t.TempDir()
		if err := os.Chmod(base, 0o751); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(base, "state", "apothikarios", FileName)
		lock := NewLock(LockPath(filepath.Join(base, "lock", "apothikarios", FileName)))
		var saveErr, acquireErr error
		withUmask(umask, func() {
			saveErr = NewStore(path).SaveState(context.Background(), sampleState())
			acquireErr = lock.Acquire(context.Background())
		})
		if saveErr != nil || acquireErr != nil {
			t.Fatalf("umask %o: %v, %v", umask, saveErr, acquireErr)
		}
		if err := lock.Release(context.Background()); err != nil {
			t.Fatal(err)
		}
		for checked, want := range map[string]fs.FileMode{
			base:                                       0o751,
			filepath.Join(base, "state"):               0o700,
			filepath.Join(base, "state", "apothikarios"): 0o700,
			path:                                       0o600,
			filepath.Join(base, "lock"):                0o700,
			filepath.Join(base, "lock", "apothikarios"): 0o700,
			lock.path:                                  0o600,
		} {
			if got := permissions(t, checked); got != want {
				t.Fatalf("umask %o: %s has mode %o, want %o", umask, checked, got, want)
			}
		}
	}
}

// TestExistingModesKept checks that saving the state and taking the lock
// do not change the mode of a directory, a state file or a lock file that
// already exists.
//
// This test was written by an AI agent (Claude).
func TestExistingModesKept(t *testing.T) {
	directory := t.TempDir()
	if err := os.Chmod(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, FileName)
	lockPath := LockPath(path)
	for _, file := range []string{path, lockPath} {
		if err := os.WriteFile(file, nil, 0o640); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(file, 0o640); err != nil {
			t.Fatal(err)
		}
	}
	if err := NewStore(path).SaveState(context.Background(), sampleState()); err != nil {
		t.Fatal(err)
	}
	lock := NewLock(lockPath)
	if err := lock.Acquire(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := lock.Release(context.Background()); err != nil {
		t.Fatal(err)
	}
	for checked, want := range map[string]fs.FileMode{directory: 0o755, path: 0o640, lockPath: 0o640} {
		if got := permissions(t, checked); got != want {
			t.Fatalf("%s has mode %o, want %o", checked, got, want)
		}
	}
}
