package subcmdhelpers

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func DecodeServerConfig(t *testing.T, data []byte) map[string]any {
	t.Helper()

	var config map[string]any
	require.NoError(t, json.Unmarshal(data, &config))

	return config
}

func FirstInbound(t *testing.T, config map[string]any) map[string]any {
	t.Helper()

	inbounds, ok := config["inbounds"].([]any)
	require.True(t, ok, `"inbounds" must be an array`)
	require.NotEmpty(t, inbounds, `"inbounds" must not be empty`)

	inbound, ok := inbounds[0].(map[string]any)
	require.True(t, ok, `"inbounds[0]" must be an object`)

	return inbound
}

func GetClients(t *testing.T, config map[string]any) []map[string]any {
	t.Helper()

	settings, ok := FirstInbound(t, config)["settings"].(map[string]any)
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

func SetClients(t *testing.T, config map[string]any, clients []map[string]any) {
	t.Helper()

	settings, ok := FirstInbound(t, config)["settings"].(map[string]any)
	require.True(t, ok, `"settings" must be an object`)

	settings["clients"] = clients
}

func GetShortIds(t *testing.T, config map[string]any) []string {
	t.Helper()

	streamSettings, ok := FirstInbound(t, config)["streamSettings"].(map[string]any)
	require.True(t, ok, `"streamSettings" must be an object`)

	realitySettings, ok := streamSettings["realitySettings"].(map[string]any)
	require.True(t, ok, `"realitySettings" must be an object`)

	shortIds, ok := realitySettings["shortIds"].([]any)
	require.True(t, ok, `"shortIds" must be an array`)

	result := make([]string, 0, len(shortIds))
	for _, elem := range shortIds {
		shortId, ok := elem.(string)
		require.True(t, ok, `"shortIds[*]" must be a string`)
		result = append(result, shortId)
	}

	return result
}

func RemoveShortId(t *testing.T, config map[string]any, shortID string) {
	t.Helper()

	streamSettings, ok := FirstInbound(t, config)["streamSettings"].(map[string]any)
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

func AddShortId(t *testing.T, config map[string]any, shortId string) {
	t.Helper()

	streamSettings, ok := FirstInbound(t, config)["streamSettings"].(map[string]any)
	require.True(t, ok, `"streamSettings" must be an object`)

	realitySettings, ok := streamSettings["realitySettings"].(map[string]any)
	require.True(t, ok, `"realitySettings" must be an object`)

	shortIds, ok := realitySettings["shortIds"].([]any)
	require.True(t, ok, `"shortIds" must be an array`)

	realitySettings["shortIds"] = append(shortIds, shortId)
}

func FindClientByEmail(t *testing.T, clients []map[string]any, email string) map[string]any {
	t.Helper()

	for _, client := range clients {
		if client["email"] == email {
			return client
		}
	}

	require.FailNow(t, "client not found", "email: %s", email)

	return nil
}
