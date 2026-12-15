//go:build integration_tests || unit_tests || aptly_tests || aptly_unit_tests

package aptly

import (
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// TestPasswordNeverShown checks that the password, and the basic
// authentication header that carries it, appear in no error, no log record
// and no span, also when aptly's answers contain them: in the error of an
// answer, after the retries of a database held by another process, in an
// error page of a proxy, in the output of a failed task and in the warnings
// of files that were not added. The username is not secret and is left as
// it is.
//
// This test was written by an AI agent (Claude).
func TestPasswordNeverShown(t *testing.T) {
	const username, password = "apothikarios", "Pa55-w0rd-s3cret"
	header := "Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+password))
	echo := "user " + username + " password " + password + " header " + header
	fake := &fakeAptly{
		routes: map[string]reply{
			"GET /api/version":   {http.StatusUnauthorized, `{"error":"` + echo + `"}`},
			"GET /api/repos":     {http.StatusConflict, `{"error":"Aptly db locked: ` + echo + `"}`},
			"GET /api/mirrors":   {http.StatusBadGateway, "<html>" + echo + "</html>"},
			"GET /api/snapshots": {http.StatusOK, `not json ` + echo},
		},
		finish: func(id int) (taskState, string) {
			if id == 1 {
				return taskFailed, "Task failed with error: " + echo
			}
			return taskSucceeded, ""
		},
		returnValue: `{"FailedFiles":["/upload/tools.deb"],"Report":{"Warnings":["` + echo + `"]}}`,
	}
	server := newTestServer(t, fake.handle)
	client, _ := testClient(t, server, &domain.Credentials{Username: username, Password: password})
	ctx, logs := captureLogs(t)
	recorder := recordSpans(t)

	file := filepath.Join(t.TempDir(), "tools.deb")
	if err := os.WriteFile(file, []byte("package"), 0o600); err != nil {
		t.Fatal(err)
	}
	// An answer that cannot be read is checked apart: its error does not
	// repeat the answer, so it has no username to keep.
	if _, err := client.ListSnapshots(ctx); err == nil || strings.Contains(err.Error(), password) {
		t.Fatalf("unreadable answer: got %v", err)
	}
	errs := []error{
		client.CheckVersion(ctx),
		func() error { _, err := client.ListLocalRepos(ctx); return err }(),
		func() error { _, err := client.ListMirrors(ctx); return err }(),
		client.DeleteMirror(ctx, "debian"),
		client.AddPackageFiles(ctx, "tools", []domain.PackageFile{{Path: file}}),
	}
	for i, err := range errs {
		if err == nil {
			t.Fatalf("operation %d did not fail", i)
		}
		message := err.Error()
		if strings.Contains(message, password) || strings.Contains(message, header[len("Basic "):]) {
			t.Fatalf("operation %d shows the password: %s", i, message)
		}
		if !strings.Contains(message, "user "+username) {
			t.Fatalf("operation %d hides the username: %s", i, message)
		}
	}
	for _, r := range server.received() {
		if r.authorization != header {
			t.Fatalf("request %s %s has authorization %q", r.method, r.path, r.authorization)
		}
	}
	if strings.Contains(logs.String(), password) || strings.Contains(logs.String(), header[len("Basic "):]) {
		t.Fatalf("the logs show the password: %s", logs)
	}
	if !strings.Contains(logs.String(), "user "+username) {
		t.Fatalf("the logs do not have the errors: %s", logs)
	}
	for _, span := range recorder.Ended() {
		texts := []string{span.Status().Description}
		for _, event := range span.Events() {
			for _, kv := range event.Attributes {
				texts = append(texts, kv.Value.Emit())
			}
		}
		for _, kv := range span.Attributes() {
			texts = append(texts, kv.Value.Emit())
		}
		for _, text := range texts {
			if strings.Contains(text, password) || strings.Contains(text, header[len("Basic "):]) {
				t.Fatalf("span %s shows the password: %s", span.Name(), text)
			}
		}
	}
}

// TestRedactorWithoutPassword checks that nothing is removed from messages
// when there is no password.
//
// This test was written by an AI agent (Claude).
func TestRedactorWithoutPassword(t *testing.T) {
	for _, credentials := range []*domain.Credentials{nil, {Username: "apothikarios"}} {
		if got := newRedactor(credentials).Replace("user apothikarios"); got != "user apothikarios" {
			t.Fatalf("got %q", got)
		}
	}
}
