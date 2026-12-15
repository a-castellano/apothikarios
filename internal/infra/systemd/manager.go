package systemd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	logger "github.com/a-castellano/go-services/infra/logger"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
)

// systemDirectory is where the units of root are written (decision 0009).
const systemDirectory = "/etc/systemd/system"

// userDirectory is the directory of the user units inside the
// configuration directory of a user (decision 0009).
const userDirectory = "systemd/user"

// daemonReload is the systemctl command that makes systemd read the units
// again after they are written or removed.
const daemonReload = "daemon-reload"

// The modes of what the manager creates: units, like the directories that
// hold them, can be read by anyone, as systemd expects.
const (
	directoryMode fs.FileMode = 0o755
	unitMode      fs.FileMode = 0o644
)

// Manager writes, installs and keeps up to date the units of the timer of a
// user (decision 0009): system units for root, managed with systemctl, and
// user units for any other user, managed with systemctl --user.
//
// This type was written by an AI agent (Claude).
type Manager struct {
	// directory is where the units are written.
	directory string
	// user says whether the units are user units.
	user bool
	// runner runs systemctl and loginctl.
	runner Runner
	// username returns the name of the user, for loginctl.
	username func() (string, error)
}

// The manager implements the port of the domain.
var _ domain.TimerManager = (*Manager)(nil)

// NewManager returns the manager of the units of the user of the
// environment: in /etc/systemd/system for root, and in
// $XDG_CONFIG_HOME/systemd/user for any other user, with ~/.config when
// XDG_CONFIG_HOME is not set, empty or relative.
//
// This function was written by an AI agent (Claude).
func NewManager(environment userdirs.Environment) (*Manager, error) {
	directory, err := userdirs.Directory(environment, userdirs.ConfigHome, systemDirectory, userDirectory)
	if err != nil {
		return nil, err
	}
	return &Manager{directory: directory, user: !environment.Root, runner: execRunner{}, username: currentUsername}, nil
}

// currentUsername returns the name of the user that runs the process.
//
// This function was written by an AI agent (Claude).
func currentUsername() (string, error) {
	current, err := user.Current()
	if err != nil {
		return "", err
	}
	return current.Username, nil
}

// Units returns both units as they would be written, and where. Without
// execution_schedule, or with one that does not parse, there is no timer.
//
// This function was written by an AI agent (Claude).
func (m *Manager) Units(settings domain.TimerSettings) (domain.TimerUnits, error) {
	if settings.Schedule == nil {
		return domain.TimerUnits{}, domain.ErrNoExecutionSchedule
	}
	schedule, err := settings.Schedule.Parse()
	if err != nil {
		return domain.TimerUnits{}, fmt.Errorf("execution_schedule: %w", err)
	}
	return domain.TimerUnits{
		Service: domain.TimerUnit{Path: m.path(ServiceName), Content: serviceContent(settings)},
		Timer:   domain.TimerUnit{Path: m.path(TimerName), Content: timerContent(schedule)},
	}, nil
}

// Install writes both units, reloads systemd, and enables and starts the
// timer (REQ-090).
//
// This function was written by an AI agent (Claude).
func (m *Manager) Install(ctx context.Context, settings domain.TimerSettings) error {
	ctx, span, log := m.startSpan(ctx, "Manager.Install")
	defer span.End()
	err := m.install(ctx, settings)
	if err != nil {
		failSpan(ctx, span, log, "timer cannot be installed", err)
		return err
	}
	log.DebugContext(ctx, "timer has been installed", logKeyDirectory, m.directory)
	return nil
}

// install does the work of Install.
//
// This function was written by an AI agent (Claude).
func (m *Manager) install(ctx context.Context, settings domain.TimerSettings) error {
	units, err := m.Units(settings)
	if err != nil {
		return err
	}
	if err := userdirs.CreateDirectories(m.directory, directoryMode); err != nil {
		return fmt.Errorf("creating %s: %w", m.directory, err)
	}
	for _, unit := range []domain.TimerUnit{units.Service, units.Timer} {
		if err := writeUnit(unit); err != nil {
			return err
		}
	}
	if err := m.systemctl(ctx, daemonReload); err != nil {
		return err
	}
	return m.systemctl(ctx, "enable", "--now", TimerName)
}

// Update keeps the installed units up to date with the configuration
// (REQ-091): when execution_schedule changed, it rewrites the timer and
// reloads systemd; when it was removed, it disables the timer and removes
// both units. Units installed for another configuration file are left as
// they are (settled by the developer for the systemd units milestone), and
// so is the service, which keeps the configuration file of the
// installation.
//
// This function was written by an AI agent (Claude).
func (m *Manager) Update(ctx context.Context, settings domain.TimerSettings) (domain.TimerUpdate, error) {
	ctx, span, log := m.startSpan(ctx, "Manager.Update")
	defer span.End()
	update, err := m.update(ctx, log, settings)
	if err != nil {
		failSpan(ctx, span, log, "timer cannot be kept up to date", err)
		return update, err
	}
	span.SetAttributes(attribute.String(attributeUpdate, string(update)))
	switch update {
	case domain.TimerRewritten:
		log.DebugContext(ctx, "timer has been rewritten with the new execution_schedule")
	case domain.TimerRemoved:
		log.DebugContext(ctx, "timer has been removed because execution_schedule was removed")
	default:
		log.DebugContext(ctx, "timer needs no change", logKeyUpdate, string(update))
	}
	return update, nil
}

// update does the work of Update.
//
// This function was written by an AI agent (Claude).
func (m *Manager) update(ctx context.Context, log logger.Client, settings domain.TimerSettings) (domain.TimerUpdate, error) {
	service, serviceFound, err := readUnit(m.path(ServiceName))
	if err != nil {
		return "", err
	}
	timer, timerFound, err := readUnit(m.path(TimerName))
	if err != nil {
		return "", err
	}
	if !serviceFound && !timerFound {
		return domain.TimerNotInstalled, nil
	}
	installed, named := installedConfigPath(service)
	if !named || filepath.Clean(installed) != filepath.Clean(settings.ConfigPath) {
		log.DebugContext(ctx, "timer belongs to another configuration file and is left as it is",
			logKeyConfigPath, settings.ConfigPath, logKeyInstalledConfigPath, installed)
		return domain.TimerOtherConfiguration, nil
	}
	if settings.Schedule == nil {
		return domain.TimerRemoved, m.remove(ctx)
	}
	units, err := m.Units(settings)
	if err != nil {
		return "", err
	}
	if timerFound && timer == units.Timer.Content {
		return domain.TimerUnchanged, nil
	}
	if err := writeUnit(units.Timer); err != nil {
		return "", err
	}
	return domain.TimerRewritten, m.systemctl(ctx, daemonReload)
}

// remove disables and stops the timer, removes both units and reloads
// systemd.
//
// This function was written by an AI agent (Claude).
func (m *Manager) remove(ctx context.Context) error {
	if err := m.systemctl(ctx, "disable", "--now", TimerName); err != nil {
		return err
	}
	for _, name := range []string{TimerName, ServiceName} {
		if err := os.Remove(m.path(name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("removing %s: %w", m.path(name), err)
		}
	}
	return m.systemctl(ctx, daemonReload)
}

// LingeringEnabled says whether the user timer runs without a session of
// the user, asking loginctl. Root has no user timer, so it is always true.
//
// This function was written by an AI agent (Claude).
func (m *Manager) LingeringEnabled(ctx context.Context) (bool, error) {
	if !m.user {
		return true, nil
	}
	ctx, span, log := m.startSpan(ctx, "Manager.LingeringEnabled")
	defer span.End()
	enabled, err := m.lingering(ctx)
	if err != nil {
		failSpan(ctx, span, log, "lingering cannot be checked", err)
		return false, err
	}
	span.SetAttributes(attribute.Bool(attributeLingering, enabled))
	log.DebugContext(ctx, "lingering has been checked")
	return enabled, nil
}

// lingering asks loginctl whether lingering is enabled for the user.
//
// This function was written by an AI agent (Claude).
func (m *Manager) lingering(ctx context.Context) (bool, error) {
	name, err := m.username()
	if err != nil {
		return false, fmt.Errorf("finding the user: %w", err)
	}
	output, err := m.runner.Run(ctx, "loginctl", "show-user", name, "--property=Linger", "--value")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(output) == "yes", nil
}

// systemctl runs systemctl with the arguments, with --user for user units.
//
// This function was written by an AI agent (Claude).
func (m *Manager) systemctl(ctx context.Context, args ...string) error {
	if m.user {
		args = append([]string{"--user"}, args...)
	}
	_, err := m.runner.Run(ctx, "systemctl", args...)
	return err
}

// path returns the path of a unit.
//
// This function was written by an AI agent (Claude).
func (m *Manager) path(name string) string {
	return filepath.Join(m.directory, name)
}

// startSpan starts the span of an operation of the manager, with the
// directory of the units and whether they are user units.
//
// This function was written by an AI agent (Claude).
func (m *Manager) startSpan(ctx context.Context, operation string) (context.Context, trace.Span, logger.Client) {
	return startSpan(ctx, operation, attribute.String(attributeDirectory, m.directory), attribute.Bool(attributeUserUnits, m.user))
}

// readUnit returns the text of a unit and whether it exists.
//
// This function was written by an AI agent (Claude).
func readUnit(path string) (string, bool, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("reading %s: %w", path, err)
	}
	return string(content), true, nil
}

// writeUnit writes a unit atomically: into a temporary file of its
// directory, which then replaces it, so that systemd never reads a unit
// half written.
//
// This function was written by an AI agent (Claude).
func writeUnit(unit domain.TimerUnit) error {
	temporary, err := os.CreateTemp(filepath.Dir(unit.Path), "."+filepath.Base(unit.Path)+".*")
	if err != nil {
		return fmt.Errorf("writing %s: %w", unit.Path, err)
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.WriteString(unit.Content); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("writing %s: %w", unit.Path, err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("writing %s: %w", unit.Path, err)
	}
	if err := os.Chmod(temporary.Name(), unitMode); err != nil {
		return fmt.Errorf("writing %s: %w", unit.Path, err)
	}
	if err := os.Rename(temporary.Name(), unit.Path); err != nil {
		return fmt.Errorf("writing %s: %w", unit.Path, err)
	}
	return nil
}
