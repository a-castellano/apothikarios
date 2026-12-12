// Package aptly is the client of the aptly REST API (decision 0012): it
// implements the ports of the domain that talk to aptly.
//
// Every request goes through one place, Client.do, which adds the basic
// authentication, bounds the wait for an answer, retries while another
// process holds the database of aptly, and classifies the answer: done,
// refused or failed by aptly (domain.ErrAptlyRefused), or aptly not
// available (domain.ErrAptlyUnavailable). Long operations run as tasks of
// aptly, which Client.runTask follows until they end. The password never
// appears in an error or a log record (REQ-007).
//
// This package documentation was written by an AI agent (Claude).
package aptly
