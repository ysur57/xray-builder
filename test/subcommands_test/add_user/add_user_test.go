package add_user_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"xray-builder/internal/linux"
	"xray-builder/test/subcmdhelpers"
	"xray-builder/test/testcli"

	"github.com/stretchr/testify/require"
)

func TestAddUser(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "add_user.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	username := "bob"
	cmd := exec.CommandContext(t.Context(),
		executable,
		"add",
		"--user", username,
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	originalClients := subcmdhelpers.GetClients(t, originalServer)
	updatedClients := subcmdhelpers.GetClients(t, updatedServer)
	require.Len(t, updatedClients, len(originalClients)+1)

	addedClient := updatedClients[len(updatedClients)-1]

	require.NotEmpty(t, addedClient["id"])
	addedShortId, ok := addedClient["shortId"].(string)
	require.True(t, ok)
	require.NotEmpty(t, addedShortId)
	require.Equal(t, "xtls-rprx-vision", addedClient["flow"])
	require.Equal(t, username, addedClient["email"])

	subcmdhelpers.SetClients(t, updatedServer, updatedClients[:len(updatedClients)-1])

	subcmdhelpers.RemoveShortId(t, updatedServer, addedShortId)

	normalized, err := json.Marshal(updatedServer)
	require.NoError(t, err)
	require.JSONEq(t, string(originalConfig), string(normalized))
}

func TestAddUser_ErrorIfUserAlreadyExists(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "add_user.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	username := "alice"
	cmd := exec.CommandContext(t.Context(),
		executable,
		"add",
		"--user", username,
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 1, res.ExitCode)
	require.Contains(t, res.Stderr, "user already exists")

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	require.Equal(t, originalServer, updatedServer)
}

func TestAddUser_DryRunDoesNothing(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "add_user.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	username := "bob"
	cmd := exec.CommandContext(t.Context(),
		executable,
		"add",
		"--user", username,
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
		"--dry-run",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode)
	require.Contains(t, res.Stdout, "would add user")

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	require.Equal(t, originalServer, updatedServer)
}
