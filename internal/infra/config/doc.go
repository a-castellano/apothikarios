// Package config finds, reads, validates and creates the configuration file
// of Apothikarios (decisions 0002, 0004 and 0006): it validates the file
// against the JSON Schema embedded in the executable, reports every problem
// in legible words, turns a valid file into the Configuration of the domain,
// and creates a new file with the schema line and a commented example.
//
// This package documentation was written by an AI agent (Claude).
package config
