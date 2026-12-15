//go:build integration_tests || unit_tests || config_tests || config_unit_tests

package config

import (
	"errors"
	"testing"

	"github.com/a-castellano/apothikarios/internal/infra/userdirs"
)

// testEnvironment returns an environment with the given variables, for root
// or another user, whose home directory is /home/user.
//
// This function was written by an AI agent (Claude).
func testEnvironment(root bool, variables map[string]string) userdirs.Environment {
	return userdirs.Environment{
		LookupEnv: func(key string) (string, bool) {
			value, found := variables[key]
			return value, found
		},
		Root:    root,
		HomeDir: func() (string, error) { return "/home/user", nil },
	}
}

// TestLocatePrecedence checks the order of precedence of the location of the
// configuration file (REQ-008, decisions 0006 and 0008): --config, then
// APOTHIKARIOS_CONFIG, then the default for root and for another user, with
// and without XDG_CONFIG_HOME.
//
// This test was written by an AI agent (Claude).
func TestLocatePrecedence(t *testing.T) {
	both := map[string]string{EnvironmentVariable: "/env/config.yaml", "XDG_CONFIG_HOME": "/xdg"}
	cases := []struct {
		name      string
		flag      string
		root      bool
		variables map[string]string
		want      string
	}{
		{"--config wins over the variable", "/flag/config.yaml", false, both, "/flag/config.yaml"},
		{"--config wins for root", "relative.yaml", true, both, "relative.yaml"},
		{"the variable wins over the default", "", false, both, "/env/config.yaml"},
		{"the variable wins for root", "", true, both, "/env/config.yaml"},
		{"an empty variable is not set", "", false, map[string]string{EnvironmentVariable: ""}, "/home/user/.config/apothikarios/config.yaml"},
		{"root default", "", true, map[string]string{"XDG_CONFIG_HOME": "/xdg"}, "/etc/apothikarios/config.yaml"},
		{"user default with XDG_CONFIG_HOME", "", false, map[string]string{"XDG_CONFIG_HOME": "/xdg"}, "/xdg/apothikarios/config.yaml"},
		{"user default without XDG_CONFIG_HOME", "", false, nil, "/home/user/.config/apothikarios/config.yaml"},
		{"user default with an empty XDG_CONFIG_HOME", "", false, map[string]string{"XDG_CONFIG_HOME": ""}, "/home/user/.config/apothikarios/config.yaml"},
		{"user default with a relative XDG_CONFIG_HOME", "", false, map[string]string{"XDG_CONFIG_HOME": "xdg"}, "/home/user/.config/apothikarios/config.yaml"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Locate(c.flag, testEnvironment(c.root, c.variables))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("got %s, want %s", got, c.want)
			}
		})
	}
}

// TestLocateWithoutHome checks that a user other than root without
// XDG_CONFIG_HOME and without a home directory gets an error.
//
// This test was written by an AI agent (Claude).
func TestLocateWithoutHome(t *testing.T) {
	environment := testEnvironment(false, nil)
	cause := errors.New("no home")
	environment.HomeDir = func() (string, error) { return "", cause }
	if _, err := Locate("", environment); !errors.Is(err, userdirs.ErrNoHomeDirectory) || !errors.Is(err, cause) {
		t.Fatalf("got %v", err)
	}
}

// TestSystemEnvironment checks that the environment of the process reads
// its variables and its user.
//
// This test was written by an AI agent (Claude).
func TestSystemEnvironment(t *testing.T) {
	t.Setenv(EnvironmentVariable, "/from/the/environment.yaml")
	got, err := Locate("", userdirs.SystemEnvironment())
	if err != nil || got != "/from/the/environment.yaml" {
		t.Fatalf("got %q, %v", got, err)
	}
}
