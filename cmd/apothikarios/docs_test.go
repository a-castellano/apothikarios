//go:build integration_tests || unit_tests || docs_tests

package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// skippedDirectories are the directories whose Markdown files are not part
// of the versioned documentation: Git ignores them, or they hold downloaded
// or generated files.
var skippedDirectories = map[string]bool{
	".git":             true,
	"internal-context": true,
	".gomodcache":      true,
	".testdata":        true,
	"build":            true,
	"cover":            true,
	"packages":         true,
}

// markdownLink matches the target of an inline Markdown link or image.
var markdownLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// externalLink matches a link with a scheme, such as https: or mailto:.
var externalLink = regexp.MustCompile(`^[a-z][a-z0-9+.-]*:`)

// markdownHeading matches a heading and captures its text.
var markdownHeading = regexp.MustCompile(`^#{1,6}\s+(.+?)\s*#*\s*$`)

// anchorRemoved matches what GitHub and GitLab remove from a heading to
// build its anchor: anything that is not a letter, a digit, an underscore,
// a hyphen or a space.
var anchorRemoved = regexp.MustCompile(`[^\p{L}\p{N}_\- ]`)

// markdownFiles returns the Markdown files of the versioned documentation
// under root.
//
// This function was written by an AI agent (Claude).
func markdownFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && skippedDirectories[entry.Name()] {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// withoutCode returns the lines of a Markdown text that are outside fenced
// code blocks and inline code spans, where links and headings are written.
//
// This function was written by an AI agent (Claude).
func withoutCode(text string) []string {
	var lines []string
	inside := false
	for line := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inside = !inside
			continue
		}
		if inside {
			lines = append(lines, "")
			continue
		}
		lines = append(lines, removeCodeSpans(line))
	}
	return lines
}

// removeCodeSpans removes the inline code spans of a line, keeping their
// text in headings, where it is part of the anchor, but not their content
// as links.
//
// This function was written by an AI agent (Claude).
func removeCodeSpans(line string) string {
	parts := strings.Split(line, "`")
	for i := 1; i < len(parts); i += 2 {
		parts[i] = strings.ReplaceAll(parts[i], "](", "] (")
	}
	return strings.Join(parts, "")
}

// headingAnchor returns the anchor that GitHub gives to a heading, and
// whether GitLab gives it the same one: GitLab also joins consecutive
// hyphens, which GitHub keeps.
//
// This function was written by an AI agent (Claude).
func headingAnchor(heading string) (string, bool) {
	anchor := strings.ReplaceAll(anchorRemoved.ReplaceAllString(strings.ToLower(heading), ""), " ", "-")
	return anchor, !strings.Contains(anchor, "--")
}

// fileAnchors returns the anchors of the headings of a Markdown file, each
// with whether it is the same on GitHub and on GitLab. A repeated heading
// gets the suffixes -1, -2... as on both platforms.
//
// This function was written by an AI agent (Claude).
func fileAnchors(t *testing.T, path string) map[string]bool {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	anchors := map[string]bool{}
	seen := map[string]int{}
	for _, line := range withoutCode(string(content)) {
		match := markdownHeading.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		anchor, portable := headingAnchor(match[1])
		if count := seen[anchor]; count > 0 {
			seen[anchor] = count + 1
			anchor = anchor + "-" + strconv.Itoa(count)
		} else {
			seen[anchor] = 1
		}
		anchors[anchor] = portable
	}
	return anchors
}

// checkLink returns the problem of a link written in the Markdown file
// source, or an empty string when the link works on GitHub and on GitLab.
//
// This function was written by an AI agent (Claude).
func checkLink(t *testing.T, source string, link string) string {
	t.Helper()
	if strings.HasPrefix(link, "/") {
		return "is absolute: it would not work on GitHub and GitLab"
	}
	path, anchor, _ := strings.Cut(link, "#")
	target := source
	if path != "" {
		target = filepath.Join(filepath.Dir(source), path)
	}
	info, err := os.Stat(target)
	if err != nil {
		return "names a file that does not exist"
	}
	if anchor == "" {
		return ""
	}
	if info.IsDir() {
		target = filepath.Join(target, "README.md")
	}
	portable, found := fileAnchors(t, target)[anchor]
	switch {
	case !found:
		return "names a heading that does not exist"
	case !portable:
		return "names a heading whose anchor differs between GitHub and GitLab"
	}
	return ""
}

// TestDocumentationLinks checks that every link between the documents of
// the repository is relative, names a file that exists and, when it has an
// anchor, a heading of that file whose anchor is the same on GitHub and on
// GitLab (documentation milestone).
//
// This test was written by an AI agent (Claude).
func TestDocumentationLinks(t *testing.T) {
	files := markdownFiles(t, repositoryRoot(t))
	if len(files) < 20 {
		t.Fatalf("only %d Markdown files found", len(files))
	}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for number, line := range withoutCode(string(content)) {
			for _, match := range markdownLink.FindAllStringSubmatch(line, -1) {
				link := match[1]
				if externalLink.MatchString(link) {
					continue
				}
				if problem := checkLink(t, file, link); problem != "" {
					t.Errorf("%s:%d: the link %s %s", file, number+1, link, problem)
				}
			}
		}
	}
}

// TestCheckLink checks that the link check finds a missing file, a missing
// heading, an absolute link and a heading whose anchor differs between
// GitHub and GitLab, and accepts relative links to files, directories and
// headings, so that TestDocumentationLinks cannot pass on broken links.
//
// This test was written by an AI agent (Claude).
func TestCheckLink(t *testing.T) {
	directory := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(directory, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	source := write("source.md", "# Source\n\n## `timer show` and `timer install`\n\n## A - B\n\n## Twice\n\n## Twice\n\n```text\n## Not a heading\n```\n")
	write("sub/README.md", "# Sub\n\n## Inside\n")
	cases := map[string]string{
		"sub/":                          "",
		"sub/README.md#inside":          "",
		"sub/#inside":                   "",
		"#timer-show-and-timer-install": "",
		"#twice":                        "",
		"#twice-1":                      "",
		"missing.md":                    "names a file that does not exist",
		"sub/README.md#outside":         "names a heading that does not exist",
		"#not-a-heading":                "names a heading that does not exist",
		"/etc/passwd":                   "is absolute: it would not work on GitHub and GitLab",
		"#a---b":                        "names a heading whose anchor differs between GitHub and GitLab",
	}
	for link, want := range cases {
		if got := checkLink(t, source, link); got != want {
			t.Errorf("link %s: got %q, want %q", link, got, want)
		}
	}
}
