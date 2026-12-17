//go:build integration_tests || unit_tests || cli_tests || cli_unit_tests

package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/spf13/cobra"
	"go.uber.org/mock/gomock"

	"github.com/a-castellano/apothikarios/internal/app"
	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
)

// noSuggestions is the answer without any suggestion: only the directive
// that tells the shell not to suggest files either.
const noSuggestions = ":4\n"

// complete asks the command line of the harness for suggestions, as the
// completion scripts do: the last argument is the word being typed. It
// returns what it writes to the standard output, and fails the test when
// the exit code is not 0.
//
// This function was written by an AI agent (Claude).
func (h *harness) complete(t *testing.T, words ...string) string {
	t.Helper()
	h.stdout.Reset()
	if code := h.run(t, with([]string{cobra.ShellCompRequestCmd}, words...)...); code != ExitOK {
		t.Fatalf("%q: exit code %d, stderr %s", words, code, h.stderr.String())
	}
	return h.stdout.String()
}

// namedResources are resources of every kind, with two names each.
//
// This function was written by an AI agent (Claude).
func namedResources() domain.Configuration {
	return domain.Configuration{Resources: domain.Resources{
		Mirrors:      []domain.Mirror{{Name: "nodejs"}, {Name: "with space"}},
		LocalRepos:   []domain.LocalRepo{{Name: "tools"}, {Name: "it's"}},
		Merges:       []domain.Merge{{Name: "ubuntu"}, {Name: "a:colon"}},
		Publications: []domain.Publication{{Name: "stable"}, {Name: "testing"}},
	}}
}

// TestCompleteCommandsAndOptions checks that the commands and the options
// are suggested with the descriptions that --help shows, that the options
// are only suggested after a dash, and that no completion command is
// suggested (REQ-108, REQ-109, decision 0014). None of it reads the
// configuration: the mock fails on any call.
//
// This test was written by an AI agent (Claude).
func TestCompleteCommandsAndOptions(t *testing.T) {
	h := newHarness(t)
	want := "config\tCreate and check the configuration file\n" +
		"help\tHelp about any command\n" +
		"local-repo\tList, inspect and synchronize local repos\n" +
		"merge\tList and inspect merges\n" +
		"mirror\tList, inspect and update mirrors\n" +
		"publication\tList and inspect publications\n" +
		"snapshot\tCreate snapshots\n" +
		"state\tCheck and maintain the state of aptly\n" +
		"timer\tShow and install the systemd timer\n" + noSuggestions
	if got := h.complete(t, ""); got != want {
		t.Fatalf("commands:\n%s\nwant:\n%s", got, want)
	}
	want = "inspect\tShow a mirror of aptly\n" +
		"list\tList the mirrors of aptly\n" +
		"update\tUpdate a mirror outside its schedule, and what depends on it\n" + noSuggestions
	if got := h.complete(t, "mirror", ""); got != want {
		t.Fatalf("verbs:\n%s\nwant:\n%s", got, want)
	}
	got := h.complete(t, "mirror", "update", "--")
	for _, option := range []string{
		"--config\tpath of the configuration file; it takes precedence over APOTHIKARIOS_CONFIG\n",
		"--dry-run\treport what the command would do, without changing aptly or the configuration\n",
		"--help\thelp for update\n",
	} {
		if !strings.Contains(got, option) {
			t.Fatalf("options:\n%s\nwant %q", got, option)
		}
	}
	if len(h.settings) != 0 {
		t.Fatalf("the use cases were built %d times", len(h.settings))
	}
}

// TestCompletionDescriptionsAreThoseOfHelp checks that every command is
// suggested by its noun with the description of its own help, and that its
// options are suggested with theirs.
//
// This test was written by an AI agent (Claude).
func TestCompletionDescriptionsAreThoseOfHelp(t *testing.T) {
	root := (&commandLine{}).rootCommand()
	for _, noun := range root.Commands() {
		h := newHarness(t)
		verbs := h.complete(t, noun.Name(), "")
		for _, verb := range noun.Commands() {
			if !strings.Contains(verbs, verb.Name()+"\t"+verb.Short+"\n") {
				t.Fatalf("%s: %q is not suggested with its description:\n%s", noun.Name(), verb.Name(), verbs)
			}
			help := newHarness(t)
			help.run(t, noun.Name(), verb.Name(), "--help")
			options := h.complete(t, noun.Name(), verb.Name(), "--")
			for line := range strings.Lines(options) {
				name, description, found := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
				if found && (!strings.Contains(help.stdout.String(), name) || !strings.Contains(help.stdout.String(), description)) {
					t.Fatalf("%s %s: the help does not show %s with %q", noun.Name(), verb.Name(), name, description)
				}
			}
		}
	}
}

// TestCompleteNames checks the names that each command suggests: those of
// the resources of its kind, in snapshot create those of the kind already
// typed, and none once the command has all its arguments or takes no name
// (REQ-109).
//
// This test was written by an AI agent (Claude).
func TestCompleteNames(t *testing.T) {
	mirrors, repos := "nodejs\nwith space\n", "tools\nit's\n"
	tests := []struct {
		// words are the words before the one being typed.
		words []string
		// want are the suggestions, without the directive.
		want string
	}{
		{[]string{"mirror", "inspect"}, mirrors},
		{[]string{"mirror", "update"}, mirrors},
		{[]string{"mirror", "update", "--dry-run"}, mirrors},
		{[]string{"local-repo", "inspect"}, repos},
		{[]string{"local-repo", "packages"}, repos},
		{[]string{"local-repo", "sync"}, repos},
		{[]string{"merge", "inspect"}, "ubuntu\na:colon\n"},
		{[]string{"publication", "inspect"}, "stable\ntesting\n"},
		{[]string{"snapshot", "create"}, "mirror\nlocal-repo\n"},
		{[]string{"snapshot", "create", "mirror"}, mirrors},
		{[]string{"snapshot", "create", "local-repo"}, repos},
		{[]string{"snapshot", "create", "merge"}, ""},
		{[]string{"snapshot", "create", "mirror", "nodejs"}, ""},
		{[]string{"mirror", "inspect", "nodejs"}, ""},
		{[]string{"publication", "inspect", "stable"}, ""},
		{[]string{"mirror", "list"}, ""},
		{[]string{"state", "maintain"}, ""},
	}
	for _, tc := range tests {
		t.Run(strings.Join(tc.words, " "), func(t *testing.T) {
			h := newHarness(t)
			h.useCases.EXPECT().CheckConfiguration(gomock.Any()).Return(app.ConfigCheckResult{Configuration: namedResources()}, nil).AnyTimes()
			if got := h.complete(t, with(tc.words, "")...); got != tc.want+noSuggestions {
				t.Fatalf("got %q, want %q", got, tc.want+noSuggestions)
			}
		})
	}
}

// TestCompleteSkipsNamesThatCannotBeSuggested checks that a name that the
// scripts would receive changed, with a tab, a line break or spaces at its
// ends, is not suggested, while the others are.
//
// This test was written by an AI agent (Claude).
func TestCompleteSkipsNamesThatCannotBeSuggested(t *testing.T) {
	h := newHarness(t)
	configuration := domain.Configuration{Resources: domain.Resources{Mirrors: []domain.Mirror{
		{Name: "tab\tbed"}, {Name: "two\nlines"}, {Name: "return\r"}, {Name: " before"}, {Name: "after "}, {Name: "nodejs"},
	}}}
	h.useCases.EXPECT().CheckConfiguration(gomock.Any()).Return(app.ConfigCheckResult{Configuration: configuration}, nil)
	if got := h.complete(t, "mirror", "inspect", ""); got != "nodejs\n"+noSuggestions {
		t.Fatalf("got %q", got)
	}
}

// TestCompleteOptionValues checks that nothing, not even files, is
// suggested as the value of --output or --config, in both ways of writing
// them.
//
// This test was written by an AI agent (Claude).
func TestCompleteOptionValues(t *testing.T) {
	for _, words := range [][]string{
		{"mirror", "list", "--output", ""},
		{"mirror", "list", "--output="},
		{"--config", ""},
		{"--config="},
		{"mirror", "inspect", "--config", ""},
	} {
		if got := newHarness(t).complete(t, words...); got != noSuggestions {
			t.Fatalf("%q: got %q", words, got)
		}
	}
}

// TestCompleteNeverAsks checks that the names are read with the value of
// --config and without a terminal, and that a configuration file that does
// not exist is not offered to be created, although the command line has a
// terminal (decision 0014).
//
// This test was written by an AI agent (Claude).
func TestCompleteNeverAsks(t *testing.T) {
	h := newHarness(t)
	terminal := &fakeTerminal{interactive: true, answer: true}
	h.terminal = terminal
	if err := os.Remove(h.configPath); err != nil {
		t.Fatal(err)
	}
	h.useCases.EXPECT().CheckConfiguration(gomock.Any()).Return(app.ConfigCheckResult{}, errors.New("no file"))
	if got := h.complete(t, "--config", "/etc/one.yaml", "mirror", "inspect", ""); got != noSuggestions {
		t.Fatalf("got %q", got)
	}
	if len(terminal.questions) != 0 || len(h.settings) != 1 || h.settings[0].ConfigFlag != "/etc/one.yaml" || h.settings[0].Terminal != nil {
		t.Fatalf("questions %q, settings %+v", terminal.questions, h.settings)
	}
}

// mirrorConfiguration is a valid configuration with one mirror of the given
// name, on the aptly of the given URL.
//
// This function was written by an AI agent (Claude).
func mirrorConfiguration(url, name string) string {
	return "api:\n  url: " + url + "\nmirrors:\n  " + name + ":\n    original_repo:\n      url: http://repo.example.com/debian\n" +
		"      distribution: stable\n      components: [main]\n    snapshot_trigger: snapshot_on_new_packages\n"
}

// writeConfiguration writes a configuration file, with its directories.
//
// This function was written by an AI agent (Claude).
func writeConfiguration(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// completeOnRealAdapters asks for the suggestions of the words through
// Complete, on the real use cases and adapters, with the logs at the debug
// level. It returns the standard output and the standard error.
//
// This function was written by an AI agent (Claude).
func completeOnRealAdapters(t *testing.T, environment userdirs.Environment, words ...string) (string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Complete(captureContext(t, &stdout), Environment{
		Stdout:  &stdout,
		Stderr:  &stderr,
		Level:   slog.LevelDebug,
		Factory: NewFactory("1.2.3", environment),
	}, with([]string{cobra.ShellCompRequestCmd}, words...))
	if code != ExitOK {
		t.Fatalf("%q: exit code %d", words, code)
	}
	return stdout.String(), stderr.String()
}

// TestCompleteConfigurationFile checks that the names come from the file of
// --config, then from that of APOTHIKARIOS_CONFIG, and then from the
// default one (decision 0006).
//
// This test was written by an AI agent (Claude).
func TestCompleteConfigurationFile(t *testing.T) {
	directory := t.TempDir()
	flag, variable := filepath.Join(directory, "flag.yaml"), filepath.Join(directory, "variable.yaml")
	writeConfiguration(t, flag, mirrorConfiguration("http://127.0.0.1:1", "from-flag"))
	writeConfiguration(t, variable, mirrorConfiguration("http://127.0.0.1:1", "from-variable"))

	withVariable := testEnvironment(t, "APOTHIKARIOS_CONFIG", variable)
	if got, _ := completeOnRealAdapters(t, withVariable, "--config", flag, "mirror", "update", ""); got != "from-flag\n"+noSuggestions {
		t.Fatalf("--config: got %q", got)
	}
	if got, _ := completeOnRealAdapters(t, withVariable, "mirror", "update", ""); got != "from-variable\n"+noSuggestions {
		t.Fatalf("APOTHIKARIOS_CONFIG: got %q", got)
	}
	withDefault := testEnvironment(t)
	configHome, _ := withDefault.LookupEnv("XDG_CONFIG_HOME")
	writeConfiguration(t, filepath.Join(configHome, "apothikarios", "config.yaml"), mirrorConfiguration("http://127.0.0.1:1", "from-default"))
	if got, _ := completeOnRealAdapters(t, withDefault, "mirror", "update", ""); got != "from-default\n"+noSuggestions {
		t.Fatalf("default location: got %q", got)
	}
}

// TestCompleteWithoutValidConfiguration checks that without a configuration
// that passes config check no name is suggested and no error is shown,
// neither in the standard output nor in the standard error, and that the
// commands and the options are still suggested (REQ-109).
//
// This test was written by an AI agent (Claude).
func TestCompleteWithoutValidConfiguration(t *testing.T) {
	valid := mirrorConfiguration("http://127.0.0.1:1", "nodejs")
	merge := "merges:\n  ubuntu:\n    sources:\n      - mirror: missing\n"
	contents := map[string]string{
		"not YAML":               "mirrors: [",
		"against the schema":     valid + "unknown: true\n",
		"semantically not valid": valid + merge,
	}
	paths := map[string]string{
		"missing":        filepath.Join(t.TempDir(), "config.yaml"),
		"cannot be read": t.TempDir(),
	}
	for name, content := range contents {
		paths[name] = filepath.Join(t.TempDir(), "config.yaml")
		writeConfiguration(t, paths[name], content)
	}
	environments := map[string]userdirs.Environment{"cannot be located": homelessEnvironment()}
	for name, path := range paths {
		environments[name] = testEnvironment(t, "APOTHIKARIOS_CONFIG", path)
	}
	for name, environment := range environments {
		t.Run(name, func(t *testing.T) {
			got, stderr := completeOnRealAdapters(t, environment, "mirror", "update", "")
			// cobra always writes this line, which the scripts discard.
			if got != noSuggestions || stderr != "Completion ended with directive: ShellCompDirectiveNoFileComp\n" {
				t.Fatalf("names: stdout %q, stderr %q", got, stderr)
			}
			if got, _ := completeOnRealAdapters(t, environment, "mirror", "up"); !strings.HasPrefix(got, "update\t") {
				t.Fatalf("commands: got %q", got)
			}
			if got, _ := completeOnRealAdapters(t, environment, "mirror", "update", "--dry"); !strings.HasPrefix(got, "--dry-run\t") {
				t.Fatalf("options: got %q", got)
			}
		})
	}
}

// files returns the path of every file and directory under a directory.
//
// This function was written by an AI agent (Claude).
func files(t *testing.T, directory string) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(directory, func(path string, _ fs.DirEntry, err error) error {
		found = append(found, path)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// TestCompleteTouchesNothing checks that suggesting names sends no request
// to aptly and creates no file, neither the state file nor its lock
// (decision 0014).
//
// This test was written by an AI agent (Claude).
func TestCompleteTouchesNothing(t *testing.T) {
	var requests atomic.Int32
	aptly := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	defer aptly.Close()
	environment := testEnvironment(t)
	home, _ := environment.HomeDir()
	configHome, _ := environment.LookupEnv("XDG_CONFIG_HOME")
	path := filepath.Join(configHome, "apothikarios", "config.yaml")
	content := mirrorConfiguration(aptly.URL, "nodejs")
	writeConfiguration(t, path, content)
	before := files(t, home)

	if got, _ := completeOnRealAdapters(t, environment, "snapshot", "create", "mirror", ""); got != "nodejs\n"+noSuggestions {
		t.Fatalf("got %q", got)
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != content {
		t.Fatalf("configuration %q, error %v", after, err)
	}
	if found := files(t, home); requests.Load() != 0 || !slices.Equal(found, before) {
		t.Fatalf("%d requests to aptly, files %q, want %q", requests.Load(), found, before)
	}
}

// TestNoCompletionCommand checks that apothikarios completion is a usage
// error, since no command prints the scripts, and that no help shows it nor
// the hidden command of the scripts (REQ-108).
//
// This test was written by an AI agent (Claude).
func TestNoCompletionCommand(t *testing.T) {
	expectUsageError(t, newHarness(t), []string{"completion"}, "")
	expectUsageError(t, newHarness(t), []string{"completion", "bash"}, "")
	h := newHarness(t)
	if code := h.run(t, "--help"); code != ExitOK || strings.Contains(h.stdout.String(), "complet") {
		t.Fatalf("exit code %d, help:\n%s", code, h.stdout.String())
	}
}

// TestIsCompletion checks which command lines are requests of the
// completion scripts.
//
// This test was written by an AI agent (Claude).
func TestIsCompletion(t *testing.T) {
	for _, args := range [][]string{{"__complete", "mirror", ""}, {"__completeNoDesc", ""}, {"__complete"}} {
		if !IsCompletion(args) {
			t.Fatalf("%q is not a request of the scripts", args)
		}
	}
	for _, args := range [][]string{nil, {"mirror", "list"}, {"mirror", "inspect", "__complete"}, {"completion"}} {
		if IsCompletion(args) {
			t.Fatalf("%q is a request of the scripts", args)
		}
	}
}

// TestWriteCompletionScript checks that the script of each shell asks the
// executable for the suggestions, with descriptions, instead of holding the
// commands, and that another shell is an error (decision 0014).
//
// This test was written by an AI agent (Claude).
func TestWriteCompletionScript(t *testing.T) {
	for shell, start := range map[Shell]string{Bash: "# bash completion", Zsh: "#compdef apothikarios\n", Fish: "# fish completion for apothikarios"} {
		var script bytes.Buffer
		if err := WriteCompletionScript(shell, &script); err != nil {
			t.Fatal(err)
		}
		text := script.String()
		if !strings.HasPrefix(text, start) || !strings.Contains(text, " __complete ") || strings.Contains(text, "__completeNoDesc") || strings.Contains(text, "local-repo") {
			t.Fatalf("%s:\n%s", shell, text)
		}
	}
	if err := WriteCompletionScript("powershell", &bytes.Buffer{}); err == nil {
		t.Fatal("no error for a shell without a script")
	}
}
