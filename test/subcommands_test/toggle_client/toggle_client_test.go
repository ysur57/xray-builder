package toggle_client_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"xray-builder/internal/linux"
	"xray-builder/test/subcmdhelpers"
	"xray-builder/test/testcli"

	"github.com/stretchr/testify/require"
)

func TestToggleClient_DisablesUserByEmail(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "toggle_client.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	username := "alice"
	expectedShortId := "1"
	cmd := exec.CommandContext(t.Context(),
		executable,
		"disable",
		"--user", username,
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stdout)

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	originalClients := subcmdhelpers.GetClients(t, originalServer)
	updatedClients := subcmdhelpers.GetClients(t, updatedServer)
	require.Len(t, updatedClients, len(originalClients))

	require.NotContains(t, subcmdhelpers.GetShortIds(t, updatedServer), expectedShortId)

	subcmdhelpers.AddShortId(t, updatedServer, expectedShortId)

	restored, err := json.Marshal(updatedServer)
	require.NoError(t, err)
	require.JSONEq(t, string(originalConfig), string(restored))
}

func TestToggleClient_DisablesUserById(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "toggle_client.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"disable",
		"--user", "alice-id",
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stdout)

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	require.Equal(t, []string{"2"}, subcmdhelpers.GetShortIds(t, updatedServer))

	originalClients := subcmdhelpers.GetClients(t, originalServer)
	updatedClients := subcmdhelpers.GetClients(t, updatedServer)
	require.Len(t, updatedClients, len(originalClients))

	subcmdhelpers.AddShortId(t, updatedServer, "1")

	restored, err := json.Marshal(updatedServer)
	require.NoError(t, err)
	require.JSONEq(t, string(originalConfig), string(restored))
}

func TestToggleClient_EnablesUserByEmail(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "toggle_client.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"enable",
		"--user", "bob",
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stdout)

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	originalClients := subcmdhelpers.GetClients(t, originalServer)
	updatedClients := subcmdhelpers.GetClients(t, updatedServer)
	require.Len(t, updatedClients, len(originalClients))

	require.Contains(t, subcmdhelpers.GetShortIds(t, updatedServer), "3")

	subcmdhelpers.RemoveShortId(t, updatedServer, "3")

	restored, err := json.Marshal(updatedServer)
	require.NoError(t, err)
	require.JSONEq(t, string(originalConfig), string(restored))
}

func TestToggleClient_EnablesUserById(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "toggle_client.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"enable",
		"--user", "bob-id",
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stdout)

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	require.Equal(t,
		[]string{"2", "1", "3"},
		subcmdhelpers.GetShortIds(t, updatedServer),
	)

	originalClients := subcmdhelpers.GetClients(t, originalServer)
	updatedClients := subcmdhelpers.GetClients(t, updatedServer)
	require.Len(t, updatedClients, len(originalClients))

	subcmdhelpers.RemoveShortId(t, updatedServer, "3")

	restored, err := json.Marshal(updatedServer)
	require.NoError(t, err)
	require.JSONEq(t, string(originalConfig), string(restored))
}

func TestToggleClient_ErrorIfUserNotFound(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "toggle_client.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"disable",
		"--user", "missing",
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 1, res.ExitCode)
	require.Empty(t, res.Stdout)
	require.Contains(t, res.Stderr, "user not found")

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	require.Equal(t, originalServer, updatedServer)
}

func TestToggleClient_DryRunDoesNothing(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "toggle_client.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	username := "alice"
	cmd := exec.CommandContext(t.Context(),
		executable,
		"disable",
		"--user", username,
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
		"--dry-run",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Equal(t, fmt.Sprintf("would disable user %q\n", username), res.Stdout)

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	require.Equal(t, originalServer, updatedServer)
}

func TestToggleClient_DryRunEnableDoesNothing(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "toggle_client.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	username := "bob"
	cmd := exec.CommandContext(t.Context(),
		executable,
		"enable",
		"--user", username,
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
		"--dry-run",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Contains(t, res.Stdout, fmt.Sprintf(`would enable user %q`, username))

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	require.Equal(t, originalServer, updatedServer)
}
