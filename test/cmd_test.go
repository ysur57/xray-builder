//go:build integration

package cmd_test

import (
	"bytes"
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const repoRoot = ".."

//go:embed testdata/server.json
var configFixture []byte

func TestCliSuite(t *testing.T) {
	t.Parallel()

	binary := buildCLI(t, t.TempDir())

	t.Run("help prints usage", func(t *testing.T) {
		t.Parallel()

		result := runCLI(t, binary, "--help")
		require.Equal(t, 0, result.code, "stderr: %q", result.stderr)
		require.Empty(t, result.stderr)
		require.Contains(t, result.stdout, "Usage:")
	})

	t.Run("usage errors", func(t *testing.T) {
		t.Parallel()
		testUsageErrors(t, binary)
	})

	t.Run("missing config", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "server.json.missing")
		result := runCLI(t, binary, "--config", path, "users")
		requireCliError(t, result, 1, path)
	})

	t.Run("users output", func(t *testing.T) {
		t.Parallel()
		testUsersOutput(t, binary)
	})

	t.Run("failed mutations", func(t *testing.T) {
		t.Parallel()
		testErrorInMutations(t, binary)
	})

	t.Run("dry run preserves config", func(t *testing.T) {
		t.Parallel()

		path := createConfig(t, configFixture)
		result := runCLI(t, binary, "--config", path, "--dry-run", "--user", "bob", "add")
		require.Equal(t, 0, result.code, "stderr: %q", result.stderr)
		require.Equal(t, "would add user \"bob\"\n", result.stdout)
		require.Empty(t, result.stderr)
		requireConfigUnchanged(t, path)
	})
}

func testUsageErrors(t *testing.T, binary string) {
	t.Helper()

	cases := []struct {
		name    string
		message string
		args    []string
	}{
		{name: "no command", message: "a subcommand is required"},
		{name: "missing --user", args: []string{"add"}, message: "--user is required"},
		{name: "unknown flag", args: []string{"--unknown"}, message: "unknown argument"},
		{
			name:    "invalid share format",
			args:    []string{"--user", "alice", "share", "--format", "yaml"},
			message: "--format must be link, json, or qr",
		},
		{
			name:    "dry-run on users",
			args:    []string{"--dry-run", "users"},
			message: "require a modifying command",
		},
		{
			name:    "no-restart on share",
			args:    []string{"--no-restart", "--user", "alice", "share"},
			message: "require a modifying command",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			requireCliError(t, runCLI(t, binary, tc.args...), 2, tc.message)
		})
	}
}

func testErrorInMutations(t *testing.T, binary string) {
	t.Helper()

	cases := []struct {
		command string
		user    string
		message string
	}{
		{command: "remove", user: "missing", message: "user not found"},
		{command: "enable", user: "missing", message: "user not found"},
		{command: "disable", user: "missing", message: "user not found"},
		{command: "add", user: "alice", message: "user already exists"},
	}

	for _, tc := range cases {
		t.Run(tc.command+" "+tc.user, func(t *testing.T) {
			t.Parallel()

			path := createConfig(t, configFixture)
			result := runCLI(t, binary, "--config", path, "--no-restart", "--user", tc.user, tc.command)
			requireCliError(t, result, 1, tc.message)
			requireConfigUnchanged(t, path)
		})
	}
}

func buildCLI(t *testing.T, dir string) string {
	t.Helper()

	binary := filepath.Join(dir, "xray-builder")
	cmd := exec.CommandContext(t.Context(), "go", "build", "-buildvcs=false", "-o", binary, "./cmd/xray-builder")
	cmd.Dir = repoRoot
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "build CLI output:\n%s", output)

	return binary
}

type cliResult struct {
	stdout string
	stderr string
	code   int
}

func runCLI(t *testing.T, binary string, args ...string) cliResult {
	t.Helper()

	return runCLICommand(t, exec.CommandContext(t.Context(), binary, args...))
}

func runCLICommand(t *testing.T, cmd *exec.Cmd) cliResult {
	t.Helper()

	if coverageDir := os.Getenv("XRAY_BUILDER_TEST_COVERDIR"); coverageDir != "" {
		//nolint:usetesting // The coverage target reads the counters after the tests exit.
		dir, err := os.MkdirTemp(coverageDir, "cli-")
		require.NoError(t, err, "create CLI coverage directory")
		cmd.Env = append(cmd.Environ(), "GOCOVERDIR="+dir)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		require.ErrorAs(t, err, &exitErr, "run CLI with %q", cmd.Args[1:])
	}

	return cliResult{stdout: stdout.String(), stderr: stderr.String(), code: cmd.ProcessState.ExitCode()}
}

func requireCliError(t *testing.T, result cliResult, code int, message string) {
	t.Helper()

	require.Equal(t, code, result.code, "stderr: %q", result.stderr)
	require.Contains(t, result.stderr, message)
	require.Empty(t, result.stdout)
	require.NotContains(t, result.stderr, "panic:")
}

func createConfig(t *testing.T, fixture []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "server.json")
	err := os.WriteFile(path, fixture, 0o600) // #nosec G703 -- path is inside a test-owned temporary directory.
	require.NoError(t, err, "write config fixture")

	return path
}

func requireConfigUnchanged(t *testing.T, path string) {
	t.Helper()

	current, err := os.ReadFile(path)
	require.NoError(t, err, "read config after command")
	require.Equal(t, configFixture, current, "config changed after command")
}
