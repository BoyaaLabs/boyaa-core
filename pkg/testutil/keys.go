// Package testutil provides helpers for tests. Keys are read only from env to avoid committing secrets.
package testutil

import "os"

// GetTestKey returns the value of the given env var if it is set and non-empty.
// Use for test private keys: when unset, tests should t.Skip("BOYAA_TEST_... not set").
func GetTestKey(envKey string) (string, bool) {
	s := os.Getenv(envKey)
	return s, s != ""
}
