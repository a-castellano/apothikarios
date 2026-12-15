package systemd

import (
	"fmt"
	"strings"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// The names of the units that Apothikarios manages (decision 0009).
const (
	// ServiceName is the name of the service that runs state maintain.
	ServiceName = "apothikarios.service"
	// TimerName is the name of the timer that starts the service.
	TimerName = "apothikarios.timer"
)

// executable is the path of the executable that the service runs.
const executable = "/usr/bin/apothikarios"

// configVariable is the environment variable that names the configuration
// file (decision 0008).
const configVariable = "APOTHIKARIOS_CONFIG"

// stateDirectory is the StateDirectory of the service: the default
// directory of the state file, /var/lib/apothikarios for root and
// $XDG_STATE_HOME/apothikarios for any other user (decision 0007).
const stateDirectory = "apothikarios"

// weekdayNames are the names that OnCalendar gives the weekdays, by number,
// from 0 (Sunday).
var weekdayNames = [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

// weekdayOrder is the order of the weekdays in OnCalendar: Monday first, as
// systemd writes them.
var weekdayOrder = [7]int{1, 2, 3, 4, 5, 6, 0}

// serviceContent returns the text of apothikarios.service: a oneshot
// service that runs state maintain with the configuration file in
// APOTHIKARIOS_CONFIG, and with StateDirectory only when the state file is
// in its default location, since StateDirectory can name no other
// directory (decision 0009).
//
// This function was written by an AI agent (Claude).
func serviceContent(settings domain.TimerSettings) string {
	var text strings.Builder
	text.WriteString("# Written by Apothikarios, which keeps it up to date (timer install).\n")
	text.WriteString("[Unit]\n")
	text.WriteString("Description=Apothikarios: bring aptly to the state of its configuration\n")
	text.WriteString("\n[Service]\n")
	text.WriteString("Type=oneshot\n")
	text.WriteString("ExecStart=" + executable + " state maintain\n")
	text.WriteString("Environment=" + quote(configVariable+"="+settings.ConfigPath) + "\n")
	if settings.StateInDefaultLocation {
		text.WriteString("StateDirectory=" + stateDirectory + "\n")
	}
	return text.String()
}

// timerContent returns the text of apothikarios.timer: it starts the
// service at the times of the schedule, with Persistent=true, so that an
// execution missed while the machine was off runs as soon as it starts
// (decision 0009).
//
// This function was written by an AI agent (Claude).
func timerContent(schedule domain.ParsedSchedule) string {
	var text strings.Builder
	text.WriteString("# Written by Apothikarios, which keeps it up to date (timer install).\n")
	text.WriteString("[Unit]\n")
	text.WriteString("Description=Run Apothikarios at the times of its execution_schedule\n")
	text.WriteString("\n[Timer]\n")
	text.WriteString("OnCalendar=" + onCalendar(schedule) + "\n")
	text.WriteString("Persistent=true\n")
	text.WriteString("\n[Install]\n")
	text.WriteString("WantedBy=timers.target\n")
	return text.String()
}

// onCalendar returns the OnCalendar expression of a schedule, such as
// "Mon,Fri *-*-* 02,14:00,30:00": the weekdays, every date, and the hours
// and minutes at second 0. Each field is written as the explicit list of
// its values, never as a range or a step, so that its meaning is never in
// doubt (decision 0009). systemd reads it in local time, as the schedule
// is meant.
//
// This function was written by an AI agent (Claude).
func onCalendar(schedule domain.ParsedSchedule) string {
	weekdays := make([]string, 0, len(weekdayOrder))
	matched := schedule.Weekdays()
	for _, day := range weekdayOrder {
		for _, value := range matched {
			if value == day {
				weekdays = append(weekdays, weekdayNames[day])
			}
		}
	}
	return fmt.Sprintf("%s *-*-* %s:%s:00", strings.Join(weekdays, ","), twoDigits(schedule.Hours()), twoDigits(schedule.Minutes()))
}

// twoDigits returns values as a list separated by commas, each one with
// two digits.
//
// This function was written by an AI agent (Claude).
func twoDigits(values []int) string {
	texts := make([]string, len(values))
	for i, value := range values {
		texts[i] = fmt.Sprintf("%02d", value)
	}
	return strings.Join(texts, ",")
}

// quote returns a value of an Environment= setting between double quotes,
// with the characters that systemd would read otherwise escaped: a
// backslash and a double quote with a backslash, and the percent sign,
// which starts a specifier, doubled.
//
// This function was written by an AI agent (Claude).
func quote(value string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`).Replace(value)
	return `"` + escaped + `"`
}

// installedConfigPath returns the configuration file that an installed
// service names in APOTHIKARIOS_CONFIG, in any of its Environment= lines,
// and whether it names one. It reads the lines that quote writes and also
// those written by hand, with or without quotes and with several
// assignments in a line.
//
// This function was written by an AI agent (Claude).
func installedConfigPath(service string) (string, bool) {
	path, found := "", false
	for line := range strings.Lines(service) {
		value, isEnvironment := strings.CutPrefix(strings.TrimSpace(line), "Environment=")
		if !isEnvironment {
			continue
		}
		for _, assignment := range splitAssignments(value) {
			if configPath, ok := strings.CutPrefix(assignment, configVariable+"="); ok {
				// A later assignment wins, as in systemd.
				path, found = configPath, true
			}
		}
	}
	return path, found
}

// splitAssignments splits the value of an Environment= line into its
// assignments: they are separated by spaces, and a double-quoted part keeps
// its spaces and has its backslash escapes removed. A doubled percent sign
// is read as one.
//
// This function was written by an AI agent (Claude).
func splitAssignments(value string) []string {
	var assignments []string
	var current strings.Builder
	quoted, escaped, started := false, false, false
	for _, char := range strings.ReplaceAll(value, "%%", "%") {
		switch {
		case escaped:
			current.WriteRune(char)
			escaped = false
		case quoted && char == '\\':
			escaped = true
		case char == '"':
			quoted, started = !quoted, true
		case !quoted && (char == ' ' || char == '\t'):
			if started {
				assignments = append(assignments, current.String())
				current.Reset()
				started = false
			}
		default:
			current.WriteRune(char)
			started = true
		}
	}
	if started {
		assignments = append(assignments, current.String())
	}
	return assignments
}
