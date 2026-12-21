package kong_test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestFillIDFIPS140Only re-runs the ID tests in a child process with GODEBUG=fips140=only, so the UUIDv8
// (SHA-256) path is exercised even when the suite itself runs without FIPS 140 enforcement. Importing the
// package must not panic in that mode, and FillID must produce the expected UUIDv8 IDs.
func TestFillIDFIPS140Only(t *testing.T) {
	//nolint:gosec // re-executes the current test binary
	cmd := exec.Command(os.Args[0], "-test.run=^(TestFillEntityID|TestFillIDUUIDVersion)$", "-test.v", "-test.count=1")
	cmd.Env = append(os.Environ(), "GODEBUG=fips140=only")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	require.Contains(t, string(out), "--- PASS: TestFillIDUUIDVersion", string(out))
}
