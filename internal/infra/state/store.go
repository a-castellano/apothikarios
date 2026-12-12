package state

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
	"go.opentelemetry.io/otel/attribute"
)

// formatVersion is the version of the format of the state file that this
// version of Apothikarios reads and writes (decision 0007).
const formatVersion = 1

// InvalidStateError reports a state file that exists but is not valid: not
// JSON, of another version, or with a value that is not allowed. Apothikarios
// reports it and stops without changing aptly (decision 0007).
//
// This type was written by an AI agent (Claude).
type InvalidStateError struct {
	// Path is the path of the state file.
	Path string
	// Err says what is wrong.
	Err error
}

// Error returns the message of the error, with the path of the file.
//
// This function was written by an AI agent (Claude).
func (e *InvalidStateError) Error() string {
	return fmt.Sprintf("the state file %s is not valid: %v", e.Path, e.Err)
}

// Unwrap returns what is wrong.
//
// This function was written by an AI agent (Claude).
func (e *InvalidStateError) Unwrap() error {
	return e.Err
}

// fileState is the JSON document of the state file (decision 0007).
//
// This type was written by an AI agent (Claude).
type fileState struct {
	// Version is the version of the format.
	Version int `json:"version"`
	// LastExecution is the last execution, missing before the first one
	// finishes.
	LastExecution *fileExecution `json:"last_execution,omitempty"`
	// Resources holds the actions, keyed by the kind of resource, the name
	// of the resource and the configuration field of the schedule.
	Resources map[domain.ResourceKind]map[string]map[string]fileAction `json:"resources"`
}

// fileExecution is the last execution in the state file.
//
// This type was written by an AI agent (Claude).
type fileExecution struct {
	// StartedAt is when it started, in RFC 3339 and UTC.
	StartedAt string `json:"started_at"`
	// FinishedAt is when it finished, in RFC 3339 and UTC.
	FinishedAt string `json:"finished_at"`
	// Result is success or failure.
	Result domain.ExecutionResult `json:"result"`
}

// fileAction is the record of an action in the state file.
//
// This type was written by an AI agent (Claude).
type fileAction struct {
	// FirstSeen is when the action was first found, in RFC 3339 and UTC.
	FirstSeen string `json:"first_seen"`
	// LastSuccess is when it last succeeded, in RFC 3339 and UTC, missing
	// until it succeeds for the first time.
	LastSuccess string `json:"last_success,omitempty"`
}

// syncFile flushes a file to the disk. Tests replace it to make a write fail
// halfway.
var syncFile = (*os.File).Sync

// Store loads and saves the state file. It implements domain.StateStore.
//
// This type was written by an AI agent (Claude).
type Store struct {
	// path is the path of the state file, as Locate returns it.
	path string
}

// NewStore returns a store of the state file at the given path.
//
// This function was written by an AI agent (Claude).
func NewStore(path string) *Store {
	return &Store{path: path}
}

// The store is the state store of the domain.
var _ domain.StateStore = (*Store)(nil)

// LoadState reads the state file (decision 0007). A missing file is the
// empty state of a first execution. A file that cannot be read is an error,
// and one that is not valid is an *InvalidStateError: not JSON, with a key
// that the format does not have, of another version, with a kind of
// resource, a result or a date that is not valid, or without first_seen.
//
// This function was written by an AI agent (Claude).
func (s *Store) LoadState(ctx context.Context) (domain.State, error) {
	ctx, span, log := startSpan(ctx, "Store.LoadState", attribute.String(attributeFilePath, s.path))
	defer span.End()
	log = log.With(logKeyPath, s.path)

	text, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		span.SetAttributes(attribute.Bool(attributeStateFound, false))
		log.DebugContext(ctx, "state file does not exist yet, starting with an empty state")
		return domain.State{}, nil
	}
	if err != nil {
		err = fmt.Errorf("reading the state file %s: %w", s.path, err)
		failSpan(ctx, span, log, "state file cannot be read", err)
		return domain.State{}, err
	}
	state, err := decodeState(text)
	if err != nil {
		err = &InvalidStateError{Path: s.path, Err: err}
		failSpan(ctx, span, log, "state file is not valid", err)
		return domain.State{}, err
	}
	span.SetAttributes(attribute.Bool(attributeStateFound, true), attribute.Int(attributeStateActions, len(state.Actions)))
	log.DebugContext(ctx, "state file has been loaded", logKeyCount, len(state.Actions))
	return state, nil
}

// decodeState turns the text of a state file into the state.
//
// This function was written by an AI agent (Claude).
func decodeState(text []byte) (domain.State, error) {
	var document fileState
	if err := json.Unmarshal(text, &document, json.RejectUnknownMembers(true)); err != nil {
		return domain.State{}, err
	}
	if document.Version != formatVersion {
		return domain.State{}, fmt.Errorf("version %d is not supported, only version %d", document.Version, formatVersion)
	}
	state := domain.State{Actions: make(map[domain.ActionKey]domain.ActionRecord)}
	if document.LastExecution != nil {
		execution, err := decodeExecution(*document.LastExecution)
		if err != nil {
			return domain.State{}, fmt.Errorf("last_execution: %w", err)
		}
		state.LastExecution = &execution
	}
	for kind, resources := range document.Resources {
		if !kind.Valid() {
			return domain.State{}, fmt.Errorf("resources: %q is not a kind of resource", kind)
		}
		for name, actions := range resources {
			for field, action := range actions {
				key := domain.ActionKey{Resource: domain.ResourceRef{Kind: kind, Name: name}, Field: field}
				record, err := decodeAction(action)
				if err != nil {
					return domain.State{}, fmt.Errorf("resources: %s: %w", key, err)
				}
				state.Actions[key] = record
			}
		}
	}
	return state, nil
}

// decodeExecution turns the last execution of the file into its record.
//
// This function was written by an AI agent (Claude).
func decodeExecution(execution fileExecution) (domain.ExecutionRecord, error) {
	if execution.Result != domain.ExecutionSuccess && execution.Result != domain.ExecutionFailure {
		return domain.ExecutionRecord{}, fmt.Errorf("result %q is neither %s nor %s", execution.Result, domain.ExecutionSuccess, domain.ExecutionFailure)
	}
	started, err := parseTime("started_at", execution.StartedAt)
	if err != nil {
		return domain.ExecutionRecord{}, err
	}
	finished, err := parseTime("finished_at", execution.FinishedAt)
	if err != nil {
		return domain.ExecutionRecord{}, err
	}
	return domain.ExecutionRecord{StartedAt: started, FinishedAt: finished, Result: execution.Result}, nil
}

// decodeAction turns the record of an action of the file into its record.
//
// This function was written by an AI agent (Claude).
func decodeAction(action fileAction) (domain.ActionRecord, error) {
	firstSeen, err := parseTime("first_seen", action.FirstSeen)
	if err != nil {
		return domain.ActionRecord{}, err
	}
	record := domain.ActionRecord{FirstSeen: firstSeen}
	if action.LastSuccess != "" {
		if record.LastSuccess, err = parseTime("last_success", action.LastSuccess); err != nil {
			return domain.ActionRecord{}, err
		}
	}
	return record, nil
}

// parseTime reads a date of the file, in RFC 3339.
//
// This function was written by an AI agent (Claude).
func parseTime(field, text string) (time.Time, error) {
	moment, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: %q is not a date in RFC 3339 format", field, text)
	}
	return moment.UTC(), nil
}

// formatTime writes a date for the file, in UTC and RFC 3339.
//
// This function was written by an AI agent (Claude).
func formatTime(moment time.Time) string {
	return moment.UTC().Format(time.RFC3339)
}

// encodeState turns the state into the text of a state file, indented so
// that a person can read it.
//
// This function was written by an AI agent (Claude).
func encodeState(state domain.State) ([]byte, error) {
	document := fileState{Version: formatVersion, Resources: map[domain.ResourceKind]map[string]map[string]fileAction{}}
	if execution := state.LastExecution; execution != nil {
		document.LastExecution = &fileExecution{
			StartedAt:  formatTime(execution.StartedAt),
			FinishedAt: formatTime(execution.FinishedAt),
			Result:     execution.Result,
		}
	}
	for key, record := range state.Actions {
		resources, found := document.Resources[key.Resource.Kind]
		if !found {
			resources = map[string]map[string]fileAction{}
			document.Resources[key.Resource.Kind] = resources
		}
		actions, found := resources[key.Resource.Name]
		if !found {
			actions = map[string]fileAction{}
			resources[key.Resource.Name] = actions
		}
		action := fileAction{FirstSeen: formatTime(record.FirstSeen)}
		if !record.LastSuccess.IsZero() {
			action.LastSuccess = formatTime(record.LastSuccess)
		}
		actions[key.Field] = action
	}
	var text bytes.Buffer
	if err := json.MarshalWrite(&text, document, json.Deterministic(true), jsontext.WithIndent("  ")); err != nil {
		return nil, err
	}
	text.WriteByte('\n')
	return text.Bytes(), nil
}

// SaveState writes the state file atomically (decision 0007): the new
// content goes to a temporary file in the same directory, which is flushed
// to the disk and renamed over the state file, so that the state file is
// never left half written and a reader always sees the previous content or
// the new one. The directory is created, with mode 0700, when it is missing.
// A new state file gets mode 0600, and an existing one keeps its mode.
//
// This function was written by an AI agent (Claude).
func (s *Store) SaveState(ctx context.Context, state domain.State) error {
	ctx, span, log := startSpan(ctx, "Store.SaveState",
		attribute.String(attributeFilePath, s.path),
		attribute.Int(attributeStateActions, len(state.Actions)))
	defer span.End()
	log = log.With(logKeyPath, s.path)

	text, err := encodeState(state)
	if err != nil {
		err = fmt.Errorf("encoding the state: %w", err)
		failSpan(ctx, span, log, "state cannot be encoded", err)
		return err
	}
	if err := userdirs.CreateDirectories(filepath.Dir(s.path), directoryMode); err != nil {
		failSpan(ctx, span, log, "state directory cannot be created", err)
		return err
	}
	if err := replaceFile(s.path, text); err != nil {
		failSpan(ctx, span, log, "state file cannot be written", err)
		return err
	}
	log.DebugContext(ctx, "state file has been saved", logKeyCount, len(state.Actions))
	return nil
}

// replaceFile writes the text into a new temporary file in the directory of
// the path, flushes it and renames it over the path, then flushes the
// directory so that the rename survives a crash. The temporary file gets the
// mode of the file it replaces, or mode 0600 when there is none, so that
// the mode of an existing state file never changes. It is removed if
// anything fails before the rename.
//
// This function was written by an AI agent (Claude).
func replaceFile(path string, text []byte) (err error) {
	directory := filepath.Dir(path)
	mode := fileMode
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	temporary, err := os.CreateTemp(directory, "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("creating a temporary file in %s: %w", directory, err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(temporary.Name())
		}
	}()
	chmodErr := temporary.Chmod(mode)
	_, writeErr := temporary.Write(text)
	syncErr := syncFile(temporary)
	closeErr := temporary.Close()
	if err := errors.Join(chmodErr, writeErr, syncErr, closeErr); err != nil {
		return fmt.Errorf("writing the temporary file %s: %w", temporary.Name(), err)
	}
	if err := os.Rename(temporary.Name(), path); err != nil {
		return fmt.Errorf("renaming %s to %s: %w", temporary.Name(), path, err)
	}
	return syncDirectory(directory)
}

// syncDirectory flushes a directory to the disk, so that a rename inside it
// is not lost if the machine stops right after it.
//
// This function was written by an AI agent (Claude).
func syncDirectory(directory string) error {
	handle, err := os.Open(directory)
	if err != nil {
		return fmt.Errorf("opening the directory %s: %w", directory, err)
	}
	syncErr := handle.Sync()
	closeErr := handle.Close()
	if err := errors.Join(syncErr, closeErr); err != nil {
		return fmt.Errorf("flushing the directory %s: %w", directory, err)
	}
	return nil
}
