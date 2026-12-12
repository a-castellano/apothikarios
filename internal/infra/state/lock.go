package state

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
	"go.opentelemetry.io/otel/attribute"
	"golang.org/x/sys/unix"
)

// ErrNotHeld is returned by Release when this Lock does not hold the lock.
var ErrNotHeld = errors.New("the lock is not held by this execution")

// ErrAlreadyHeld is returned by Acquire when this Lock already holds the
// lock: a second Acquire without Release is a mistake of the caller.
var ErrAlreadyHeld = errors.New("the lock is already held by this execution")

// lockContent is the JSON document that the holder of the lock writes into
// the lock file (decision 0007). It is only information.
//
// This type was written by an AI agent (Claude).
type lockContent struct {
	// PID is the process ID of the holder.
	PID int `json:"pid"`
	// Machine is the name of the machine where the holder runs.
	Machine string `json:"machine"`
	// StartedAt is when the holder took the lock, in RFC 3339 and UTC.
	StartedAt string `json:"started_at"`
}

// hostname returns the name of the machine. Tests replace it.
var hostname = os.Hostname

// now returns the current time. Tests replace it.
var now = time.Now

// Lock is the lock of decision 0007: a non-blocking exclusive flock on the
// lock file, which holds the process ID, the machine and the start time of
// the execution that took it. The lock file is never removed. It implements
// domain.ExecutionLock.
//
// flock locks belong to an open file, not to a process: two Locks of the
// same file exclude each other even inside the same process, and the
// operating system releases the lock when the file is closed or the process
// ends (REQ-095).
//
// This type was written by an AI agent (Claude).
type Lock struct {
	// path is the path of the lock file, as LockPath returns it.
	path string
	// mutex protects file.
	mutex sync.Mutex
	// file is the open lock file while this Lock holds the lock, or nil.
	file *os.File
}

// NewLock returns the lock of the lock file at the given path.
//
// This function was written by an AI agent (Claude).
func NewLock(path string) *Lock {
	return &Lock{path: path}
}

// The lock is the execution lock of the domain.
var _ domain.ExecutionLock = (*Lock)(nil)

// Acquire takes the lock without waiting (REQ-093). It creates the
// directory, with mode 0700, and the lock file, with mode 0600, when they
// are missing. When another execution holds the lock, it fails at once with
// a *domain.LockHeldError that says which one; that is a warning, not a
// failure of the operation, so the span is not marked as failed: the caller
// decides what it means (REQ-097). Once it holds the lock, it writes the
// process ID, the machine and the start time into the file.
//
// This function was written by an AI agent (Claude).
func (l *Lock) Acquire(ctx context.Context) error {
	ctx, span, log := startSpan(ctx, "Lock.Acquire", attribute.String(attributeFilePath, l.path))
	defer span.End()
	log = log.With(logKeyPath, l.path)

	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.file != nil {
		err := fmt.Errorf("acquiring the lock %s: %w", l.path, ErrAlreadyHeld)
		failSpan(ctx, span, log, "lock is already held by this execution", err)
		return err
	}
	if err := userdirs.CreateDirectories(filepath.Dir(l.path), directoryMode); err != nil {
		failSpan(ctx, span, log, "lock directory cannot be created", err)
		return err
	}
	file, err := openLockFile(l.path)
	if err != nil {
		err = fmt.Errorf("opening the lock file %s: %w", l.path, err)
		failSpan(ctx, span, log, "lock file cannot be opened", err)
		return err
	}
	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		holder := readHolder(file)
		_ = file.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			span.SetAttributes(attribute.Bool(attributeLockHeld, true))
			log.DebugContext(ctx, "lock is held by another execution", holderAttributes(holder)...)
			return &domain.LockHeldError{Holder: holder}
		}
		err = fmt.Errorf("locking the lock file %s: %w", l.path, err)
		failSpan(ctx, span, log, "lock cannot be taken", err)
		return err
	}
	span.SetAttributes(attribute.Bool(attributeLockHeld, false))
	if err := writeHolder(file); err != nil {
		_ = file.Close()
		err = fmt.Errorf("writing the lock file %s: %w", l.path, err)
		failSpan(ctx, span, log, "lock file cannot be written", err)
		return err
	}
	l.file = file
	log.DebugContext(ctx, "lock has been taken")
	return nil
}

// Release releases the lock that Acquire took and closes the lock file,
// which stays in place (REQ-095). It fails with ErrNotHeld when this Lock
// does not hold the lock.
//
// This function was written by an AI agent (Claude).
func (l *Lock) Release(ctx context.Context) error {
	ctx, span, log := startSpan(ctx, "Lock.Release", attribute.String(attributeFilePath, l.path))
	defer span.End()
	log = log.With(logKeyPath, l.path)

	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.file == nil {
		err := fmt.Errorf("releasing the lock %s: %w", l.path, ErrNotHeld)
		failSpan(ctx, span, log, "lock is not held by this execution", err)
		return err
	}
	unlockErr := unix.Flock(int(l.file.Fd()), unix.LOCK_UN)
	closeErr := l.file.Close()
	l.file = nil
	if err := errors.Join(unlockErr, closeErr); err != nil {
		err = fmt.Errorf("releasing the lock %s: %w", l.path, err)
		failSpan(ctx, span, log, "lock cannot be released", err)
		return err
	}
	log.DebugContext(ctx, "lock has been released")
	return nil
}

// Holder reports which execution holds the lock, without keeping it
// (REQ-096): it asks for the lock without waiting and, if it gets it,
// releases it at once and returns nil. When the lock file does not exist,
// no execution holds the lock. It never creates the file. A holder whose
// fields are zero holds the lock but has not written the file yet.
//
// This function was written by an AI agent (Claude).
func (l *Lock) Holder(ctx context.Context) (*domain.LockHolder, error) {
	ctx, span, log := startSpan(ctx, "Lock.Holder", attribute.String(attributeFilePath, l.path))
	defer span.End()
	log = log.With(logKeyPath, l.path)

	file, err := os.Open(l.path)
	if errors.Is(err, fs.ErrNotExist) {
		span.SetAttributes(attribute.Bool(attributeLockHeld, false))
		log.DebugContext(ctx, "lock file does not exist, so no execution holds the lock")
		return nil, nil
	}
	if err != nil {
		err = fmt.Errorf("opening the lock file %s: %w", l.path, err)
		failSpan(ctx, span, log, "lock file cannot be opened", err)
		return nil, err
	}
	defer file.Close()

	err = unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if err == nil {
		_ = unix.Flock(int(file.Fd()), unix.LOCK_UN)
		span.SetAttributes(attribute.Bool(attributeLockHeld, false))
		log.DebugContext(ctx, "no execution holds the lock")
		return nil, nil
	}
	if !errors.Is(err, unix.EWOULDBLOCK) {
		err = fmt.Errorf("checking the lock file %s: %w", l.path, err)
		failSpan(ctx, span, log, "lock cannot be checked", err)
		return nil, err
	}
	holder := readHolder(file)
	span.SetAttributes(attribute.Bool(attributeLockHeld, true))
	log.DebugContext(ctx, "lock is held by another execution", holderAttributes(holder)...)
	return &holder, nil
}

// openLockFile opens the lock file for reading and writing, and creates it
// with mode 0600 when it is missing. A new file gets its mode explicitly,
// since the umask could narrow it; an existing one keeps the mode it has.
//
// This function was written by an AI agent (Claude).
func openLockFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, fileMode)
	if errors.Is(err, fs.ErrExist) {
		return os.OpenFile(path, os.O_RDWR, 0)
	}
	if err != nil {
		return nil, err
	}
	if err := file.Chmod(fileMode); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

// writeHolder replaces the content of the lock file with the process ID,
// the machine and the start time of this execution, and flushes it.
//
// This function was written by an AI agent (Claude).
func writeHolder(file *os.File) error {
	machine, err := hostname()
	if err != nil {
		return fmt.Errorf("finding the name of the machine: %w", err)
	}
	text, err := json.Marshal(lockContent{PID: os.Getpid(), Machine: machine, StartedAt: formatTime(now())})
	if err != nil {
		return err
	}
	if err := file.Truncate(0); err != nil {
		return err
	}
	if _, err := file.WriteAt(append(text, '\n'), 0); err != nil {
		return err
	}
	return syncFile(file)
}

// readHolder reads the holder from the lock file. A file that is empty or
// not valid gives a holder with zero fields: the lock is held, by an
// execution that has not written the file yet.
//
// This function was written by an AI agent (Claude).
func readHolder(file *os.File) domain.LockHolder {
	text, err := io.ReadAll(file)
	if err != nil {
		return domain.LockHolder{}
	}
	var content lockContent
	if err := json.Unmarshal(text, &content); err != nil {
		return domain.LockHolder{}
	}
	started, err := time.Parse(time.RFC3339, content.StartedAt)
	if err != nil {
		return domain.LockHolder{}
	}
	return domain.LockHolder{PID: content.PID, Machine: content.Machine, StartedAt: started.UTC()}
}

// holderAttributes returns the log attributes of a lock holder.
//
// This function was written by an AI agent (Claude).
func holderAttributes(holder domain.LockHolder) []any {
	return []any{
		logKeyHolderPID, holder.PID,
		logKeyHolderMachine, holder.Machine,
		logKeyHolderStartedAt, holder.StartedAt,
	}
}
