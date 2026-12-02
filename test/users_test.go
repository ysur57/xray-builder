//go:build integration

package cmd_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const usersConfig = `{
	"inbounds": [
		{
			"settings": {
				"clients": [
					{
						"id": "bob-id",
						"email": "bob",
						"shortId": "bob-short"
					},
					{
						"id": "alice-id",
						"email": "alice",
						"shortId": "alice-short"
					}
				]
			},
			"streamSettings": {
				"realitySettings": {
					"shortIds": ["alice-short"]
				}
			}
		}
	]
}`

func testUsersOutput(t *testing.T, binary string) {
	t.Helper()

	t.Run("text follows config order", func(t *testing.T) {
		t.Parallel()

		path := createConfig(t, []byte(usersConfig))
		result := runCLI(t, binary, "--config", path, "users")
		require.Equal(t, 0, result.code, "stderr: %q", result.stderr)
		require.Empty(t, result.stderr)
		require.Equal(t, "bob\nalice\n", result.stdout)
	})

	jsonCases := []struct {
		name    string
		fixture string
		want    string
	}{
		{
			name:    "JSON includes enabled status in config order",
			fixture: usersConfig,
			want: `[
				{"id": "bob-id", "name": "bob", "enabled": false},
				{"id": "alice-id", "name": "alice", "enabled": true}
			]`,
		},
		{
			name:    "JSON empty user list",
			fixture: `{"inbounds": [{"settings": {"clients": []}}]}`,
			want:    `[]`,
		},
	}
	for _, tc := range jsonCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			path := createConfig(t, []byte(tc.fixture))
			result := runCLI(t, binary, "--config", path, "users", "--json")
			require.Equal(t, 0, result.code, "stderr: %q", result.stderr)
			require.Empty(t, result.stderr)
			require.JSONEq(t, tc.want, result.stdout)
		})
	}

	t.Run("JSON config without inbounds", func(t *testing.T) {
		t.Parallel()

		path := createConfig(t, []byte(`{"inbounds": []}`))
		result := runCLI(t, binary, "--config", path, "users", "--json")
		requireCliError(t, result, 1, "server config has no inbounds")
	})
}
