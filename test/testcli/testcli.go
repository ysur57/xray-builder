package testcli

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func BuildBinary(t *testing.T) string {
	t.Helper()

	// resolveConfigPath() treats executables under /tmp/go-build* as `go run`
	// builds and resolves templates from ./configs. Building here lets
	// setup/share find configs/ when the CLI runs with cwd == module root.
	//nolint:usetesting // t.TempDir() lacks the literal /tmp/go-build prefix.
	dir, err := os.MkdirTemp("/tmp", "go-build-xray-builder-")
	if err != nil {
		t.Fatalf("create build dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	binary := filepath.Join(dir, "xray-builder")

	cmd := exec.CommandContext(
		t.Context(),
		"go",
		"build",
		"-buildvcs=false",
		"-o", binary,
		"-gcflags=all=-N -l",
		"./cmd/xray-builder",
	)
	cmd.Dir = ModuleRoot(t)
	_, err = cmd.CombinedOutput()
	require.NoError(t, err)

	return binary
}

func ModuleRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		_, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("go.mod not found above %q", dir)
		}
		dir = parent
	}
}

// ReadConfig reads a JSON fixture from the configs/ directory next to the
// calling test file, e.g. test/subcommands_test/add_user/configs/add_user.json.
func ReadConfig(t *testing.T, name string) []byte {
	t.Helper()

	_, file, _, ok := runtime.Caller(1)
	if !ok {
		t.Fatalf("resolve caller for fixture %q", name)
	}

	path := filepath.Join(filepath.Dir(file), "configs", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %q: %v", path, err)
	}

	return data
}

type RunCmdResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// RunCommand runs cmd and captures output. A non-zero exit is returned in
// Result.ExitCode; only a failure to start fails the test.
func RunCommand(t *testing.T, cmd *exec.Cmd) RunCmdResult {
	t.Helper()

	if dir := os.Getenv("XRAY_BUILDER_TEST_COVERDIR"); dir != "" {
		//nolint:usetesting // GOCOVERDIR counters are read after the tests exit.
		coverDir, err := os.MkdirTemp(dir, "cli-")
		if err != nil {
			t.Fatalf("create coverage dir: %v", err)
		}
		cmd.Env = append(cmd.Environ(), "GOCOVERDIR="+coverDir)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			t.Fatalf("run %q: %v", cmd.Args, err)
		}
	}

	return RunCmdResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: cmd.ProcessState.ExitCode(),
	}
}
