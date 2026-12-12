package aptly

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go.opentelemetry.io/otel/attribute"

	"github.com/a-castellano/apothikarios/internal/domain"
)

// apiLocalRepo is a local repo as GET /api/repos lists it.
//
// This type was written by an AI agent (Claude).
type apiLocalRepo struct {
	// Name is the name of the local repo.
	Name string `json:"Name"`
}

// apiPackage is a package as GET /api/repos/{name}/packages?format=details
// lists it.
//
// This type was written by an AI agent (Claude).
type apiPackage struct {
	// Key is the aptly key of the package.
	Key string `json:"Key"`
	// Package is the package name.
	Package string `json:"Package"`
	// Version is the package version.
	Version string `json:"Version"`
	// Architecture is the package architecture.
	Architecture string `json:"Architecture"`
	// SHA256 is the SHA256 of the package file.
	SHA256 string `json:"SHA256"`
}

// packageRefs is the body of DELETE /api/repos/{name}/packages.
//
// This type was written by an AI agent (Claude).
type packageRefs struct {
	// PackageRefs are the keys of the packages.
	PackageRefs []string `json:"PackageRefs"`
}

// addFilesResult is the return value of POST /api/repos/{name}/file/{dir}.
// The task succeeds even when some files are not added; they are listed in
// FailedFiles, and the reason is among the warnings of Report.
//
// This type was written by an AI agent (Claude).
type addFilesResult struct {
	// FailedFiles are the files that were not added.
	FailedFiles []string `json:"FailedFiles"`
	// Report says what happened.
	Report struct {
		// Warnings explain the files that were not added.
		Warnings []string `json:"Warnings"`
	} `json:"Report"`
}

// repoPath returns the path of a local repo, or of one of its parts.
//
// This function was written by an AI agent (Claude).
func repoPath(name string, part ...string) string {
	path := "/repos/" + segment(name)
	for _, p := range part {
		path += "/" + p
	}
	return path
}

// ListLocalRepos returns every local repo of aptly.
//
// This function was written by an AI agent (Claude).
func (c *Client) ListLocalRepos(ctx context.Context) ([]domain.AptlyLocalRepo, error) {
	var repos []domain.AptlyLocalRepo
	err := traced(ctx, "Client.ListLocalRepos", "local repos cannot be listed",
		outcome{message: "local repos have been listed"}, nil, func(ctx context.Context) error {
			answer, err := getJSON[[]apiLocalRepo](ctx, c, "/repos")
			for _, repo := range answer {
				repos = append(repos, domain.AptlyLocalRepo{Name: repo.Name})
			}
			return err
		})
	return repos, err
}

// CreateLocalRepo creates a local repo of the configuration in aptly. Its
// comment belongs only to Apothikarios (REQ-016), so it is not sent.
//
// This function was written by an AI agent (Claude).
func (c *Client) CreateLocalRepo(ctx context.Context, repo domain.LocalRepo) error {
	return traced(ctx, "Client.CreateLocalRepo", "local repo cannot be created",
		outcome{message: "local repo has been created", info: true},
		[]attribute.KeyValue{attribute.String(attributeLocalRepo, repo.Name)}, func(ctx context.Context) error {
			_, err := c.do(ctx, request{method: http.MethodPost, path: "/repos", body: apiLocalRepo{Name: repo.Name}})
			return err
		})
}

// DeleteLocalRepo removes a local repo from aptly, as a task. It never
// forces it: aptly refuses to delete a local repo that has snapshots
// (decided by the developer for the aptly API client milestone).
//
// This function was written by an AI agent (Claude).
func (c *Client) DeleteLocalRepo(ctx context.Context, name string) error {
	return traced(ctx, "Client.DeleteLocalRepo", "local repo cannot be deleted",
		outcome{message: "local repo has been deleted", info: true},
		[]attribute.KeyValue{attribute.String(attributeLocalRepo, name)}, func(ctx context.Context) error {
			_, err := c.runTask(ctx, request{method: http.MethodDelete, path: repoPath(name)}, false)
			return err
		})
}

// LocalRepoPackages returns the packages of a local repo, with their
// fields.
//
// This function was written by an AI agent (Claude).
func (c *Client) LocalRepoPackages(ctx context.Context, name string) ([]domain.Package, error) {
	var packages []domain.Package
	err := traced(ctx, "Client.LocalRepoPackages", "packages of the local repo cannot be listed",
		outcome{message: "packages of the local repo have been listed"},
		[]attribute.KeyValue{attribute.String(attributeLocalRepo, name)}, func(ctx context.Context) error {
			answer, err := getJSON[[]apiPackage](ctx, c, repoPath(name, "packages")+"?format=details")
			for _, p := range answer {
				packages = append(packages, domain.Package{
					Key: p.Key, Name: p.Package, Version: p.Version, Architecture: p.Architecture, SHA256: p.SHA256,
				})
			}
			return err
		})
	return packages, err
}

// RemovePackages removes packages from a local repo, by key, as a task.
//
// This function was written by an AI agent (Claude).
func (c *Client) RemovePackages(ctx context.Context, repo string, keys []string) error {
	return traced(ctx, "Client.RemovePackages", "packages cannot be removed from the local repo",
		outcome{message: "packages have been removed from the local repo", info: true},
		[]attribute.KeyValue{attribute.String(attributeLocalRepo, repo), attribute.Int(attributeCount, len(keys))},
		func(ctx context.Context) error {
			if len(keys) == 0 {
				return nil
			}
			_, err := c.runTask(ctx, request{method: http.MethodDelete, path: repoPath(repo, "packages"),
				body: packageRefs{PackageRefs: keys}}, false)
			return err
		})
}

// AddPackageFiles uploads files of the directory of a local repo with the
// Files API to the upload directory of the execution, and adds them to the
// repo from there, as a task (decision 0012). aptly removes the files it
// adds; the upload directory is removed after each addition, so that a file
// that was not added is never added to another repo.
//
// Files are uploaded with the name they have, since aptly keeps it in its
// pool. The upload directory is flat, so files of different subdirectories
// with the same name are added in separate rounds. A file that aptly does
// not add, such as one that would replace a package of the repo (REQ-041),
// makes the operation fail, after the others are added.
//
// This function was written by an AI agent (Claude).
func (c *Client) AddPackageFiles(ctx context.Context, repo string, files []domain.PackageFile) error {
	return traced(ctx, "Client.AddPackageFiles", "package files cannot be added to the local repo",
		outcome{message: "package files have been added to the local repo", info: true},
		[]attribute.KeyValue{attribute.String(attributeLocalRepo, repo), attribute.Int(attributeCount, len(files))},
		func(ctx context.Context) error {
			for _, round := range uploadRounds(files) {
				if err := c.addRound(ctx, repo, round); err != nil {
					return err
				}
			}
			return nil
		})
}

// uploadRounds splits the files into rounds in which no two files have the
// same name, keeping their order.
//
// This function was written by an AI agent (Claude).
func uploadRounds(files []domain.PackageFile) [][]domain.PackageFile {
	var rounds [][]domain.PackageFile
	var names []map[string]bool
	for _, file := range files {
		name := filepath.Base(file.Path)
		placed := false
		for i := range rounds {
			if !names[i][name] {
				rounds[i] = append(rounds[i], file)
				names[i][name] = true
				placed = true
				break
			}
		}
		if !placed {
			rounds = append(rounds, []domain.PackageFile{file})
			names = append(names, map[string]bool{name: true})
		}
	}
	return rounds
}

// addRound uploads a round of files, adds them to the repo and removes the
// upload directory.
//
// This function was written by an AI agent (Claude).
func (c *Client) addRound(ctx context.Context, repo string, files []domain.PackageFile) error {
	for _, file := range files {
		if err := c.upload(ctx, file.Path); err != nil {
			return err
		}
	}
	value, err := c.runTask(ctx, request{method: http.MethodPost, path: repoPath(repo, "file", segment(c.uploadDirectory))}, true)
	removeErr := c.removeUploadDirectory(ctx)
	if err != nil {
		return err
	}
	result, err := decode[addFilesResult](c, request{method: http.MethodPost, path: repoPath(repo, "file")}, value)
	if err != nil {
		return err
	}
	if len(result.FailedFiles) > 0 {
		return fmt.Errorf("%w: aptly did not add %s to the local repo %s: %s", domain.ErrAptlyRefused,
			strings.Join(baseNames(result.FailedFiles), ", "), repo, c.redact(strings.Join(result.Report.Warnings, "; ")))
	}
	return removeErr
}

// baseNames returns the names of files given by their paths on the aptly
// server.
//
// This function was written by an AI agent (Claude).
func baseNames(paths []string) []string {
	names := make([]string, len(paths))
	for i, path := range paths {
		names[i] = filepath.Base(path)
	}
	return names
}

// upload uploads a file to the upload directory with PUT
// /api/files/{dir}/{file}, which takes the content as it is.
//
// This function was written by an AI agent (Claude).
func (c *Client) upload(ctx context.Context, path string) error {
	_, err := c.do(ctx, request{
		method: http.MethodPut,
		path:   "/files/" + segment(c.uploadDirectory) + "/" + segment(filepath.Base(path)),
		open:   func() (io.ReadCloser, error) { return os.Open(path) },
	})
	return err
}

// RemoveUploadDirectory removes the upload directory of the execution from
// aptly, if anything is left in it (decision 0012). aptly answers the same
// whether the directory exists or not.
//
// This function was written by an AI agent (Claude).
func (c *Client) RemoveUploadDirectory(ctx context.Context) error {
	return traced(ctx, "Client.RemoveUploadDirectory", "upload directory cannot be removed",
		outcome{message: "upload directory has been removed"}, nil, c.removeUploadDirectory)
}

// removeUploadDirectory removes the upload directory, without a span of its
// own.
//
// This function was written by an AI agent (Claude).
func (c *Client) removeUploadDirectory(ctx context.Context) error {
	_, err := c.do(ctx, request{method: http.MethodDelete, path: "/files/" + segment(c.uploadDirectory)})
	return err
}
