package remove_user_test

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

func TestRemoveUser_RemovesUserByEmail(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "remove_user.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	username := "alice"
	cmd := exec.CommandContext(t.Context(),
		executable,
		"remove",
		"--user", username,
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)

	expectedRemovedUser := `{
		"id": "alice-id",
		"flow": "xtls-rprx-vision",
		"shortId": "1111111111111111",
		"email": "alice"
	}`
	require.JSONEq(t, expectedRemovedUser, res.Stdout)

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var removedClient map[string]any
	require.NoError(t, json.Unmarshal([]byte(expectedRemovedUser), &removedClient))

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	originalClients := subcmdhelpers.GetClients(t, originalServer)
	updatedClients := subcmdhelpers.GetClients(t, updatedServer)
	require.Len(t, updatedClients, len(originalClients)-1)

	subcmdhelpers.SetClients(t, updatedServer, append(updatedClients, removedClient))

	removedShortId, ok := removedClient["shortId"].(string)
	require.True(t, ok)
	require.NotEmpty(t, removedShortId)
	subcmdhelpers.AddShortId(t, updatedServer, removedShortId)

	restored, err := json.Marshal(updatedServer)
	require.NoError(t, err)
	require.JSONEq(t, string(originalConfig), string(restored))
}

func TestRemoveUser_RemovesUserById(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "remove_user.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"remove",
		"--user", "alice-id",
		"--config", configPath,
		"--keypair", filepath.Join(dir, "keypair.json"),
		"--no-restart",
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)

	expectedRemovedUser := `{
		"id": "alice-id",
		"flow": "xtls-rprx-vision",
		"shortId": "1111111111111111",
		"email": "alice"
	}`
	require.JSONEq(t, expectedRemovedUser, res.Stdout)

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var removedClient map[string]any
	require.NoError(t, json.Unmarshal([]byte(expectedRemovedUser), &removedClient))

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	originalClients := subcmdhelpers.GetClients(t, originalServer)
	updatedClients := subcmdhelpers.GetClients(t, updatedServer)
	require.Len(t, updatedClients, len(originalClients)-1)

	subcmdhelpers.SetClients(t, updatedServer, append(updatedClients, removedClient))

	removedShortId, ok := removedClient["shortId"].(string)
	require.True(t, ok)
	require.NotEmpty(t, removedShortId)
	subcmdhelpers.AddShortId(t, updatedServer, removedShortId)

	restored, err := json.Marshal(updatedServer)
	require.NoError(t, err)
	require.JSONEq(t, string(originalConfig), string(restored))
}

func TestRemoveUser_ErrorIfUserNotFound(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "remove_user.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"remove",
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

func TestRemoveUser_DryRunDoesNothing(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)
	dir := t.TempDir()

	originalConfig := testcli.ReadConfig(t, "remove_user.json")

	configPath := filepath.Join(dir, "server.json")
	require.NoError(t, os.WriteFile(configPath, originalConfig, linux.FileModeRead))

	username := "alice"
	cmd := exec.CommandContext(t.Context(),
		executable,
		"remove",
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
	require.Contains(t, res.Stdout, fmt.Sprintf(`would remove user %q`, username))

	updatedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)

	originalServer := subcmdhelpers.DecodeServerConfig(t, originalConfig)
	updatedServer := subcmdhelpers.DecodeServerConfig(t, updatedConfig)

	require.Equal(t, originalServer, updatedServer)
}
