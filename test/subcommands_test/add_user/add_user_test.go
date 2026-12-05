package add_user_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"xray-builder/internal/linux"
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

	originalServer := decodeServerConfig(t, originalConfig)
	updatedServer := decodeServerConfig(t, updatedConfig)

	originalClients := getClients(t, originalServer)
	updatedClients := getClients(t, updatedServer)
	require.Len(t, updatedClients, len(originalClients)+1)

	addedClient := updatedClients[len(updatedClients)-1]

	require.NotEmpty(t, addedClient["id"])
	addedShortId, ok := addedClient["shortId"].(string)
	require.True(t, ok)
	require.NotEmpty(t, addedShortId)
	require.Equal(t, "xtls-rprx-vision", addedClient["flow"])
	require.Equal(t, username, addedClient["email"])

	setClients(t, updatedServer, updatedClients[:len(updatedClients)-1])

	removeShortID(t, updatedServer, addedShortId)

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

	originalServer := decodeServerConfig(t, originalConfig)
	updatedServer := decodeServerConfig(t, updatedConfig)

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

	originalServer := decodeServerConfig(t, originalConfig)
	updatedServer := decodeServerConfig(t, updatedConfig)

	require.Equal(t, originalServer, updatedServer)
}

func decodeServerConfig(t *testing.T, data []byte) map[string]any {
	t.Helper()

	var config map[string]any
	require.NoError(t, json.Unmarshal(data, &config))

	return config
}

func firstInbound(t *testing.T, config map[string]any) map[string]any {
	t.Helper()

	inbounds, ok := config["inbounds"].([]any)
	require.True(t, ok, `"inbounds" must be an array`)
	require.NotEmpty(t, inbounds, `"inbounds" must not be empty`)

	inbound, ok := inbounds[0].(map[string]any)
	require.True(t, ok, `"inbounds[0]" must be an object`)

	return inbound
}

func getClients(t *testing.T, config map[string]any) []map[string]any {
	t.Helper()

	settings, ok := firstInbound(t, config)["settings"].(map[string]any)
	require.True(t, ok, `"settings" must be an object`)

	clients, ok := settings["clients"].([]any)
	require.True(t, ok, `"settings.clients" must be an array`)

	result := make([]map[string]any, 0, len(clients))
	for _, elem := range clients {
		jsonClient, ok := elem.(map[string]any)
		require.True(t, ok, `"clients[*]" must be an object`)
		result = append(result, jsonClient)
	}

	return result
}

func setClients(t *testing.T, config map[string]any, clients []map[string]any) {
	t.Helper()

	settings, ok := firstInbound(t, config)["settings"].(map[string]any)
	require.True(t, ok, `"settings" must be an object`)

	settings["clients"] = clients
}

func removeShortID(t *testing.T, config map[string]any, shortID string) {
	t.Helper()

	streamSettings, ok := firstInbound(t, config)["streamSettings"].(map[string]any)
	require.True(t, ok, `"streamSettings" must be an object`)

	realitySettings, ok := streamSettings["realitySettings"].(map[string]any)
	require.True(t, ok, `"realitySettings" must be an object`)

	shortIDs, ok := realitySettings["shortIds"].([]any)
	require.True(t, ok, `"shortIds" must be an array`)

	filtered := make([]any, 0, len(shortIDs))
	for _, id := range shortIDs {
		if id != shortID {
			filtered = append(filtered, id)
		}
	}
	realitySettings["shortIds"] = filtered
}
