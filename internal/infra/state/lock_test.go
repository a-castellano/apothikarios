//go:build integration_tests || unit_tests || state_tests || state_unit_tests

package state

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
	"golang.org/x/sys/unix"
)

// testMachine and testStart are the machine and the start time that the
// lock writes while fixedHolder is in effect.
var (
	testMachine = "aptly-host"
	testStart   = time.Date(2026, 12, 12, 4, 0, 0, 0, time.FixedZone("CET", 3600))
)

// fixedHolder makes the lock write testMachine and testStart, until the
// test ends.
//
// This function was written by an AI agent (Claude).
func fixedHolder(t *testing.T) {
	t.Helper()
	originalHostname, originalNow := hostname, now
	hostname = func() (string, error) { return testMachine, nil }
	now = func() time.Time { return testStart }
	t.Cleanup(func() { hostname, now = originalHostname, originalNow })
}

// lockPath returns the path of a lock file in a new temporary directory.
//
// This function was written by an AI agent (Claude).
func lockPath(t *testing.T) string {
	t.Helper()
	return LockPath(statePath(t))
}

// TestSecondLockFailsAtOnce checks that a second lock request fails at once
// while the first one is held, saying which execution holds it, and
// succeeds once it is released (REQ-093). The lock file stays in place.
//
// This test was written by an AI agent (Claude).
func TestSecondLockFailsAtOnce(t *testing.T) {
	fixedHolder(t)
	ctx := context.Background()
	path := lockPath(t)
	first, second := NewLock(path), NewLock(path)
	if err := first.Acquire(ctx); err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	err := second.Acquire(ctx)
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("the request waited %v", elapsed)
	}
	var held *domain.LockHeldError
	if !errors.As(err, &held) || !errors.Is(err, domain.ErrLockHeld) {
		t.Fatalf("got %v, want a *domain.LockHeldError", err)
	}
	want := domain.LockHolder{PID: os.Getpid(), Machine: testMachine, StartedAt: testStart.UTC()}
	if held.Holder != want {
		t.Fatalf("holder: got %+v, want %+v", held.Holder, want)
	}

	if err := first.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if err := second.Acquire(ctx); err != nil {
		t.Fatalf("after the release: %v", err)
	}
	if err := second.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the lock file was removed: %v", err)
	}
}

// TestHolder checks that asking whether the lock is held reports the
// process ID, the machine and the start time of its holder, which the lock
// file holds as JSON, and nil once it is released (REQ-096).
//
// This test was written by an AI agent (Claude).
func TestHolder(t *testing.T) {
	fixedHolder(t)
	ctx := context.Background()
	path := lockPath(t)
	lock := NewLock(path)
	if err := lock.Acquire(ctx); err != nil {
		t.Fatal(err)
	}

	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var content map[string]any
	if err := json.Unmarshal(text, &content); err != nil {
		t.Fatal(err)
	}
	if content["pid"] != float64(os.Getpid()) || content["machine"] != testMachine || content["started_at"] != "2026-12-12T03:00:00Z" || len(content) != 3 {
		t.Fatalf("lock file: %s", text)
	}

	holder, err := NewLock(path).Holder(ctx)
	want := domain.LockHolder{PID: os.Getpid(), Machine: testMachine, StartedAt: testStart.UTC()}
	if err != nil || holder == nil || *holder != want {
		t.Fatalf("got %+v, %v, want %+v", holder, err, want)
	}

	if err := lock.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if holder, err := NewLock(path).Holder(ctx); err != nil || holder != nil {
		t.Fatalf("after the release: got %+v, %v", holder, err)
	}
	again := NewLock(path)
	if err := again.Acquire(ctx); err != nil {
		t.Fatalf("asking kept the lock: %v", err)
	}
	if err := again.Release(ctx); err != nil {
		t.Fatal(err)
	}
}

// TestHolderWithoutLockFile checks that no execution holds a lock whose
// file does not exist, and that asking does not create the file.
//
// This test was written by an AI agent (Claude).
func TestHolderWithoutLockFile(t *testing.T) {
	path := lockPath(t)
	if holder, err := NewLock(path).Holder(context.Background()); err != nil || holder != nil {
		t.Fatalf("got %+v, %v", holder, err)
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the lock file was created: %v", err)
	}
}

// TestHolderNotWrittenYet checks that a lock held by an execution that has
// not written the lock file yet, or that wrote something else, has a holder
// with zero fields, both when asking and when requesting the lock.
//
// This test was written by an AI agent (Claude).
func TestHolderNotWrittenYet(t *testing.T) {
	for name, text := range map[string]string{
		"empty":       "",
		"not JSON":    "4242",
		"bad date":    `{"pid": 4242, "machine": "aptly-host", "started_at": "yesterday"}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := lockPath(t)
			if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
				t.Fatal(err)
			}

			holder, err := NewLock(path).Holder(context.Background())
			if err != nil || holder == nil || *holder != (domain.LockHolder{}) {
				t.Fatalf("got %+v, %v", holder, err)
			}
			err = NewLock(path).Acquire(context.Background())
			var held *domain.LockHeldError
			if !errors.As(err, &held) || held.Holder != (domain.LockHolder{}) || err.Error() != domain.ErrLockHeld.Error() {
				t.Fatalf("got %v", err)
			}
		})
	}
}

// TestLockMisuse checks that a Lock that already holds the lock refuses to
// take it again, and that one that does not hold it refuses to release it.
//
// This test was written by an AI agent (Claude).
func TestLockMisuse(t *testing.T) {
	ctx := context.Background()
	lock := NewLock(lockPath(t))
	if err := lock.Release(ctx); !errors.Is(err, ErrNotHeld) {
		t.Fatalf("release without the lock: got %v", err)
	}
	if err := lock.Acquire(ctx); err != nil {
		t.Fatal(err)
	}
	if err := lock.Acquire(ctx); !errors.Is(err, ErrAlreadyHeld) {
		t.Fatalf("second acquire: got %v", err)
	}
	if err := lock.Release(ctx); err != nil {
		t.Fatal(err)
	}
	if err := lock.Release(ctx); !errors.Is(err, ErrNotHeld) {
		t.Fatalf("second release: got %v", err)
	}
}

// TestLockFileErrors checks the errors of a lock file whose directory
// cannot be created, that cannot be opened, or whose holder cannot be
// written; after the last one the lock is not held.
//
// This test was written by an AI agent (Claude).
func TestLockFileErrors(t *testing.T) {
	ctx := context.Background()
	parent := writeState(t, "")
	underFile := filepath.Join(parent, LockFileName)
	if err := NewLock(filepath.Join(parent, "apothikarios", LockFileName)).Acquire(ctx); err == nil {
		t.Fatal("a directory that cannot be created: expected an error")
	}
	if _, err := NewLock(underFile).Holder(ctx); err == nil {
		t.Fatal("asking about a file that cannot be opened: expected an error")
	}
	directory := lockPath(t)
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := NewLock(directory).Acquire(ctx); err == nil {
		t.Fatal("a lock file that cannot be opened: expected an error")
	}

	path := lockPath(t)
	cause := errors.New("no name")
	originalHostname := hostname
	hostname = func() (string, error) { return "", cause }
	err := NewLock(path).Acquire(ctx)
	hostname = originalHostname
	if !errors.Is(err, cause) {
		t.Fatalf("got %v", err)
	}
	originalSync := syncFile
	syncFile = func(*os.File) error { return cause }
	err = NewLock(path).Acquire(ctx)
	syncFile = originalSync
	if !errors.Is(err, cause) {
		t.Fatalf("got %v", err)
	}
	if holder, err := NewLock(path).Holder(ctx); err != nil || holder != nil {
		t.Fatalf("the lock is held after a failed request: %+v, %v", holder, err)
	}
}

// lockHolderVariable passes the path of the lock file to the test binary
// that TestLockReleasedWhenProcessEnds runs as a separate process.
const lockHolderVariable = "APOTHIKARIOS_TEST_LOCK_HOLDER"

// lockedLine is the line that the separate process writes once it holds the
// lock.
const lockedLine = "APOTHIKARIOS LOCK TAKEN"

// TestLockReleasedWhenProcessEnds checks that the lock is released when the
// process that holds it ends without releasing it (REQ-095): it runs this
// test binary again as a separate process that takes the lock and waits,
// checks that the lock is held by that process, kills it, and takes the
// lock.
//
// This test was written by an AI agent (Claude).
func TestLockReleasedWhenProcessEnds(t *testing.T) {
	ctx := context.Background()
	path := lockPath(t)
	command := exec.Command(os.Args[0], "-test.run=^TestLockHolderProcess$", "-test.v", "-test.count=1")
	command.Env = append(os.Environ(), lockHolderVariable+"="+path)
	output, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	command.Stderr = os.Stderr
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = command.Process.Kill() })

	taken := make(chan bool, 1)
	go func() {
		scanner := bufio.NewScanner(output)
		for scanner.Scan() {
			if strings.Contains(scanner.Text(), lockedLine) {
				taken <- true
				return
			}
		}
		taken <- false
	}()
	select {
	case ok := <-taken:
		if !ok {
			t.Fatal("the separate process ended without taking the lock")
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the separate process did not take the lock")
	}

	holder, err := NewLock(path).Holder(ctx)
	if err != nil || holder == nil || holder.PID != command.Process.Pid {
		t.Fatalf("got %+v, %v, want the process %d", holder, err, command.Process.Pid)
	}
	if err := NewLock(path).Acquire(ctx); !errors.Is(err, domain.ErrLockHeld) {
		t.Fatalf("while the process runs: got %v", err)
	}

	if err := command.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = command.Wait()

	lock := NewLock(path)
	if err := lock.Acquire(ctx); err != nil {
		t.Fatalf("after the process ended: %v", err)
	}
	if err := lock.Release(ctx); err != nil {
		t.Fatal(err)
	}
}

// TestLockHolderProcess is the separate process of
// TestLockReleasedWhenProcessEnds: it only runs when that test starts it.
// It takes the lock, says so, and waits to be killed without releasing it.
//
// This test was written by an AI agent (Claude).
func TestLockHolderProcess(t *testing.T) {
	path, found := os.LookupEnv(lockHolderVariable)
	if !found {
		t.Skip("only run by TestLockReleasedWhenProcessEnds")
	}
	if err := NewLock(path).Acquire(context.Background()); err != nil {
		t.Fatal(err)
	}
	os.Stdout.WriteString(lockedLine + "\n")
	time.Sleep(time.Minute)
	t.Fatal("not killed in time")
}
