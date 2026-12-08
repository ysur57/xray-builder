package setup_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"xray-builder/test/testcli"

	"github.com/stretchr/testify/require"
)

const xrayKeyGenerator = `#!/usr/bin/sh
printf '%s\n' 'PrivateKey: fixture-private-key' 'PublicKey: fixture-public-key'
`

func TestSetup_CreatesConfig(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	expectedConfig := testcli.ReadConfig(t, "setup.json")

	configPath := filepath.Join(dir, "server.json")
	//nolint:gosec // The fake xray binary must be executable.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "xray"), []byte(xrayKeyGenerator), 0o700))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"setup",
		"--destination", "example.org",
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)

	createdConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)
	require.JSONEq(t, string(expectedConfig), string(createdConfig))
}

func TestSetup_OverrideTemplatePath(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	otherConfigFileName := "xhttp_config.json"
	expectedConfig := testcli.ReadConfig(t, otherConfigFileName)

	configPath := filepath.Join(dir, "server.json")
	//nolint:gosec // The fake xray binary must be executable.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "xray"), []byte(xrayKeyGenerator), 0o700))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"setup",
		"--destination", "example.org",
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--template", "server-xhttp.template.json",
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)

	createdConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)
	require.JSONEq(t, string(expectedConfig), string(createdConfig))
}

func TestSetup_OverridePort(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	expectedConfig := testcli.ReadConfig(t, "setup_port.json")

	configPath := filepath.Join(dir, "server.json")
	//nolint:gosec // The fake xray binary must be executable.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "xray"), []byte(xrayKeyGenerator), 0o700))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"setup",
		"--destination", "example.org",
		"--port", "8443",
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)

	createdConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)
	require.JSONEq(t, string(expectedConfig), string(createdConfig))
}
