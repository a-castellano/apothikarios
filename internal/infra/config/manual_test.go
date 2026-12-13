//go:build integration_tests || unit_tests || config_tests || config_unit_tests

package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// manualDirectory is the directory of the manual (documentation milestone),
// from this package.
const manualDirectory = "../../../docs/manual"

// yamlFence opens a YAML code block in Markdown. Every block opened with it
// in the manual is a complete configuration file; snippets that are not
// configurations use another language, such as text.
const yamlFence = "```yaml"

// manualExample is a YAML configuration example of the manual.
type manualExample struct {
	// file is the name of the manual file that holds the example.
	file string
	// line is the line of the file where the code block opens.
	line int
	// text is the content of the code block.
	text string
}

// manualExamples returns every YAML code block of the files of the manual,
// in the order of the files and of their lines.
//
// This function was written by an AI agent (Claude).
func manualExamples(t *testing.T) []manualExample {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(manualDirectory, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatalf("no file of the manual in %s", manualDirectory)
	}
	var examples []manualExample
	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		examples = append(examples, fileExamples(t, filepath.Base(path), string(content))...)
	}
	return examples
}

// fileExamples returns the YAML code blocks of the content of one file of
// the manual, failing the test when a block is never closed.
//
// This function was written by an AI agent (Claude).
func fileExamples(t *testing.T, file string, content string) []manualExample {
	t.Helper()
	var examples []manualExample
	var current *manualExample
	var body strings.Builder
	for number, line := range strings.Split(content, "\n") {
		switch {
		case current == nil && strings.TrimSpace(line) == yamlFence:
			current = &manualExample{file: file, line: number + 1}
			body.Reset()
		case current != nil && strings.TrimSpace(line) == "```":
			current.text = body.String()
			examples = append(examples, *current)
			current = nil
		case current != nil:
			body.WriteString(line + "\n")
		}
	}
	if current != nil {
		t.Fatalf("%s:%d: the YAML block is never closed", file, current.line)
	}
	return examples
}

// TestManualExamples checks that every YAML configuration example of the
// manual passes the embedded schema and the semantic checks of the
// configuration, so that a reader can copy any of them as a configuration
// file (documentation milestone).
//
// This test was written by an AI agent (Claude).
func TestManualExamples(t *testing.T) {
	examples := manualExamples(t)
	if len(examples) < 10 {
		t.Fatalf("only %d YAML examples found in the manual", len(examples))
	}
	for _, example := range examples {
		configuration, err := readText(t, example.text)
		if err != nil {
			t.Errorf("%s:%d: the example does not pass the schema: %v", example.file, example.line, err)
			continue
		}
		if err := domain.CheckConfiguration(context.Background(), configuration); err != nil {
			t.Errorf("%s:%d: the example does not pass the checks: %v", example.file, example.line, err)
		}
	}
}

// TestFileExamplesFindsEveryBlock checks that the extraction of the examples
// takes only the YAML blocks, with their whole content, and fails on a block
// that is never closed, so that TestManualExamples cannot skip an example.
//
// This test was written by an AI agent (Claude).
func TestFileExamplesFindsEveryBlock(t *testing.T) {
	content := "# Title\n\n```yaml\napi:\n  url: \"http://a\"\n```\n\n```text\nnot: yaml\n```\n\n```yaml\napi:\n  socket: \"/run/a.sock\"\n```\n"
	examples := fileExamples(t, "test.md", content)
	if len(examples) != 2 {
		t.Fatalf("got %d examples, want 2: %+v", len(examples), examples)
	}
	if examples[0].line != 3 || examples[0].text != "api:\n  url: \"http://a\"\n" {
		t.Errorf("first example: %+v", examples[0])
	}
	if examples[1].line != 12 || examples[1].text != "api:\n  socket: \"/run/a.sock\"\n" {
		t.Errorf("second example: %+v", examples[1])
	}
}
