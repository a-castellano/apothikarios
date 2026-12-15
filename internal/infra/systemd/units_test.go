//go:build integration_tests || unit_tests || systemd_tests || systemd_unit_tests

package systemd

import (
	"testing"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestServiceContent checks the text of apothikarios.service: a oneshot
// service that runs state maintain with the absolute path of the
// configuration file in APOTHIKARIOS_CONFIG, quoted and escaped for
// systemd, with StateDirectory only when the state file is in its default
// location.
//
// This test was written by an AI agent (Claude).
func TestServiceContent(t *testing.T) {
	const header = "# Written by Apothikarios, which keeps it up to date (timer install).\n" +
		"[Unit]\n" +
		"Description=Apothikarios: bring aptly to the state of its configuration\n" +
		"\n[Service]\n" +
		"Type=oneshot\n" +
		"ExecStart=/usr/bin/apothikarios state maintain\n"
	cases := []struct {
		name     string
		settings domain.TimerSettings
		want     string
	}{
		{"default state location", domain.TimerSettings{ConfigPath: "/etc/apothikarios/config.yaml", StateInDefaultLocation: true},
			header + "Environment=\"APOTHIKARIOS_CONFIG=/etc/apothikarios/config.yaml\"\nStateDirectory=apothikarios\n"},
		{"other state location", domain.TimerSettings{ConfigPath: "/home/builder/.config/apothikarios/config.yaml"},
			header + "Environment=\"APOTHIKARIOS_CONFIG=/home/builder/.config/apothikarios/config.yaml\"\n"},
		{"path to escape", domain.TimerSettings{ConfigPath: `/srv/my "repos"/100%\config.yaml`},
			header + `Environment="APOTHIKARIOS_CONFIG=/srv/my \"repos\"/100%%\\config.yaml"` + "\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := serviceContent(c.settings)
			if got != c.want {
				t.Fatalf("got\n%s\nwant\n%s", got, c.want)
			}
			if path, found := installedConfigPath(got); !found || path != c.settings.ConfigPath {
				t.Fatalf("the service names %q, %v", path, found)
			}
		})
	}
}

// TestTimerContent checks the text of apothikarios.timer.
//
// This test was written by an AI agent (Claude).
func TestTimerContent(t *testing.T) {
	parsed, err := domain.Schedule{Weekday: "*", Hour: "3", Minute: "0"}.Parse()
	if err != nil {
		t.Fatal(err)
	}
	want := "# Written by Apothikarios, which keeps it up to date (timer install).\n" +
		"[Unit]\n" +
		"Description=Run Apothikarios at the times of its execution_schedule\n" +
		"\n[Timer]\n" +
		"OnCalendar=Mon,Tue,Wed,Thu,Fri,Sat,Sun *-*-* 03:00:00\n" +
		"Persistent=true\n" +
		"\n[Install]\n" +
		"WantedBy=timers.target\n"
	if got := timerContent(parsed); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

// TestOnCalendar checks the OnCalendar expression of schedules with lists,
// ranges, steps and * in each field: every field is written as the
// explicit list of its values, weekdays from Monday, and Sunday written as
// 0 or 7 is the same day.
//
// This test was written by an AI agent (Claude).
func TestOnCalendar(t *testing.T) {
	cases := []struct {
		schedule domain.Schedule
		want     string
	}{
		{domain.Schedule{Weekday: "*", Hour: "*", Minute: "*/15"},
			"Mon,Tue,Wed,Thu,Fri,Sat,Sun *-*-* 00,01,02,03,04,05,06,07,08,09,10,11,12,13,14,15,16,17,18,19,20,21,22,23:00,15,30,45:00"},
		{domain.Schedule{Weekday: "1-5", Hour: "2,14", Minute: "0,30"}, "Mon,Tue,Wed,Thu,Fri *-*-* 02,14:00,30:00"},
		{domain.Schedule{Weekday: "0", Hour: "8-10", Minute: "5"}, "Sun *-*-* 08,09,10:05:00"},
		{domain.Schedule{Weekday: "7,6", Hour: "*/8", Minute: "0-50/25"}, "Sat,Sun *-*-* 00,08,16:00,25,50:00"},
		{domain.Schedule{Weekday: "*/2", Hour: "23", Minute: "*"},
			"Tue,Thu,Sat,Sun *-*-* 23:00,01,02,03,04,05,06,07,08,09,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59:00"},
		{domain.Schedule{Weekday: "1-3,5", Hour: "0-6/3,12", Minute: "59"}, "Mon,Tue,Wed,Fri *-*-* 00,03,06,12:59:00"},
	}
	for _, c := range cases {
		parsed, err := c.schedule.Parse()
		if err != nil {
			t.Fatal(err)
		}
		if got := onCalendar(parsed); got != c.want {
			t.Fatalf("%+v: got %q, want %q", c.schedule, got, c.want)
		}
	}
}

// TestInstalledConfigPath checks how the configuration file is read from
// an installed service, also from lines written by hand.
//
// This test was written by an AI agent (Claude).
func TestInstalledConfigPath(t *testing.T) {
	cases := []struct {
		name  string
		unit  string
		want  string
		found bool
	}{
		{"unquoted", "[Service]\nEnvironment=APOTHIKARIOS_CONFIG=/etc/apothikarios/config.yaml\n", "/etc/apothikarios/config.yaml", true},
		{"several assignments", "Environment=LANG=C \"APOTHIKARIOS_CONFIG=/srv/a b.yaml\" TZ=UTC\n", "/srv/a b.yaml", true},
		{"tabs and spaces", "  Environment=\tAPOTHIKARIOS_CONFIG=/a.yaml  \n", "/a.yaml", true},
		{"later wins", "Environment=APOTHIKARIOS_CONFIG=/a.yaml\nEnvironment=APOTHIKARIOS_CONFIG=/b.yaml\n", "/b.yaml", true},
		{"escapes", `Environment="APOTHIKARIOS_CONFIG=/x \"y\" 50%% \\z"` + "\n", `/x "y" 50% \z`, true},
		{"other variables", "Environment=LANG=C\nExecStart=/usr/bin/apothikarios state maintain\n", "", false},
		{"empty", "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, found := installedConfigPath(c.unit); got != c.want || found != c.found {
				t.Fatalf("got %q, %v", got, found)
			}
		})
	}
}
