// Package state keeps the state file and the lock of Apothikarios (decision
// 0007): where they are, the JSON format of the state file, its atomic
// writes, and the flock lock that keeps two executions from running at the
// same time.
//
// This package documentation was written by an AI agent (Claude).
package state
