// Package commit provides tools for parsing, validating, and normalizing
// conventional commit messages according to the Conventional Commits specification.
//
// The package supports parsing commit messages into structured data, validating
// them against conventional commits rules, and formatting them consistently.
//
// Basic usage:
//
//	msg := "feat(api): add user authentication"
//	cm, err := commit.Parse(msg)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	if err := cm.Validate(); err != nil {
//	    log.Fatal(err)
//	}
//
//	formatted := cm.Format()
//
// The package enforces the following rules:
//   - Subjects must start with lowercase letters
//   - Subjects must not end with periods
//   - Maximum subject line length of 72 characters
//   - Maximum body line length of 100 characters
//   - Type must be one of the supported conventional commit types
//
// Supported commit types include: feat, fix, docs, style, refactor, perf,
// test, build, ci, chore, and revert.
package commit
