// Package app holds the use cases of Apothikarios: one per command of
// decision 0008, such as checking the configuration or maintaining the state
// of aptly (decision 0013). The use cases work with the domain through its
// ports only, and each one returns a result that internal/cli turns into
// text, JSON and an exit code.
//
// Written by an AI agent (Claude).
package app
