# CI and development environment setup

- Order: 1
- Status: Not started

## Goal

Set up the development environment so that every Go task can be run in it: unit tests and, when they apply, integration tests.

## Scope

- The setup follows the developer's other Go projects, such as `home-ip-monitor`.
- What [0013](../decisions/0013-code-structure-and-tests.md) fixes for the environment: the module `github.com/a-castellano/apothikarios` (`go.mod`), a `Makefile` with the test build tags (`unit_tests`, `integration_tests`, `<package>_tests`, `<package>_unit_tests`), `development/docker-compose.yml` with the Go container, and the GitLab CI pipeline.
- Access to GitLab for Claude: the developer installs `glab`, the GitLab command line client, and sets it up with a token of the developer's GitLab instance limited to this project, so that Claude can read the status of the pipelines and the logs of the jobs after each push.
- The integration tests against aptly, their services in `docker-compose.yml` and their CI stage come with the [aptly container environment](aptly-containers.md) milestone. Building the executable and the nfpm package comes once `cmd/apothikarios` exists.

## Acceptance criteria

- [ ] `go.mod` declares the module `github.com/a-castellano/apothikarios` and Go 1.27.
- [ ] `development/docker-compose.yml` starts the `golang` container from `base_golang_1_27`, with the project mounted and the Go module cache kept in `development/.gomodcache/`.
- [ ] `.gitignore` excludes `development/.gomodcache/` and the coverage reports (`cover/`, `coverage.html`).
- [ ] The `Makefile` has: `lint` (`go vet`), `test` (`unit_tests`), `test_integration` (`integration_tests`), the per-package targets (`test_<package>`, `test_<package>_unit`), `race`, `coverage`, `coverhtml` and `help`.
- [ ] `make lint`, `make test`, `make test_integration` and `make coverage` finish without errors inside the container, run through `podman compose -f development/docker-compose.yml exec golang ...`.
- [ ] Tests that depend on a time zone import `time/tzdata`, so that they pass inside the container whatever time zone data the image has.
- [ ] `.gitlab-ci.yml` uses `base_golang_1_27` and has the lint, unit test, coverage and SonarQube analysis stages (`development/sonar-project.properties`).
- [ ] The pipeline passes on GitLab and SonarQube receives the coverage.
- [ ] Claude can read, with `glab`, the status of the pipelines of the milestone branch and the logs of their jobs.
