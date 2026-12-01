//go:build integration

// Package integration contains integration tests for the job scheduler: the claim
// loop, the overlap policy and the failure semantics, run against a real database.
// Run them with `make test-integration` (MySQL) or `make test-integration-pg`
// (PostgreSQL) from app/job.
package integration
