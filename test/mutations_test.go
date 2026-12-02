//go:build integration

package cmd_test

import (
	"bytes"
	"embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

//go:embed testdata/mutations/*.json
var mutationFixtures embed.FS

const restartRecorder = `#!/usr/bin/sh
printf '%s\n' "$#" "$@" >> "$XRAY_BUILDER_TEST_RESTART_LOG"
`

const xrayKeyGenerator = `#!/usr/bin/sh
if [ "$#" -ne 1 ] || [ "$1" != x25519 ]; then
    exit 1
fi
printf '%s\n' 'PrivateKey: fixture-private-key' 'PublicKey: fixture-public-key'
`

func TestCliConfigMutations(t *testing.T) {
	t.Parallel()

	//nolint:usetesting // Setup looks for the /tmp/go-build prefix to select the checked-in configs directory.
	buildDir, err := os.MkdirTemp("/tmp", "go-build-xray-builder-")
	require.NoError(t, err, "create CLI build directory")
	t.Cleanup(func() {
		err := os.RemoveAll(buildDir)
		if err != nil {
			t.Errorf("remove CLI build directory: %v", err)
		}
	})
	binary := buildCLI(t, buildDir)

	cases := []struct {
		name  string
		input string
		want  string
		args  []string
	}{
		{
			name:  "setup",
			input: "enabled.json",
			want:  "setup.json",
			args:  []string{"setup", "--destination", "example.com"},
		},
		{name: "remove", input: "enabled.json", want: "removed.json", args: []string{"--user", "alice", "remove"}},
		{name: "enable", input: "disabled.json", want: "enabled.json", args: []string{"--user", "alice", "enable"}},
		{name: "disable", input: "enabled.json", want: "disabled.json", args: []string{"--user", "alice", "disable"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := runConfigMutation(t, binary, tc.input, "", true, tc.args...)
			require.JSONEq(t, string(readMutationFixture(t, tc.want)), string(got))
		})
	}

	t.Run("no restart saves config without restarting", func(t *testing.T) {
		t.Parallel()

		got := runConfigMutation(t, binary, "enabled.json", "", false, "--no-restart", "--user", "alice", "remove")
		require.JSONEq(t, string(readMutationFixture(t, "removed.json")), string(got))
	})

	t.Run("add generates different ids", func(t *testing.T) {
		t.Parallel()

		openssl, err := exec.LookPath("openssl")
		require.NoError(t, err, "add requires OpenSSL on PATH")
		openssl, err = filepath.Abs(openssl)
		require.NoError(t, err, "resolve the OpenSSL executable")
		want := readMutationFixture(t, "added.json")

		first := runConfigMutation(t, binary, "enabled.json", openssl, true, "--user", "bob", "add")
		firstId := requireAddedConfig(t, want, first)
		second := runConfigMutation(t, binary, "enabled.json", openssl, true, "--user", "bob", "add")
		secondId := requireAddedConfig(t, want, second)

		require.NotEqual(t, firstId, secondId, "independent add runs must generate different IDs")
	})
}

func requireAddedConfig(t *testing.T, want, got []byte) string {
	t.Helper()

	var config struct {
		Inbounds []struct {
			Settings struct {
				Clients []struct {
					ID string `json:"id"`
				} `json:"clients"`
			} `json:"settings"`
		} `json:"inbounds"`
	}
	require.NoError(t, json.Unmarshal(got, &config))
	require.Len(t, config.Inbounds, 1)
	clients := config.Inbounds[0].Settings.Clients
	require.Len(t, clients, 3)
	id := clients[2].ID
	require.NotEmpty(t, id, "the added client must have an ID")

	encodedID, err := json.Marshal(id)
	require.NoError(t, err)
	expected := bytes.ReplaceAll(want, []byte(`"GENERATED_ID"`), encodedID)
	require.JSONEq(t, string(expected), string(got))

	return id
}

func runConfigMutation(t *testing.T, binary, input, openssl string, wantRestart bool, args ...string) []byte {
	t.Helper()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	keypairPath := filepath.Join(dir, "keypair.json")
	restartLog := filepath.Join(dir, "restart.log")

	// #nosec G703 -- The config path is inside a test-owned directory.
	err := os.WriteFile(configPath, readMutationFixture(t, input), 0o600)
	require.NoError(t, err, "write input config")
	writeTestExecutable(t, filepath.Join(dir, "systemctl"), restartRecorder)
	writeTestExecutable(t, filepath.Join(dir, "xray"), xrayKeyGenerator)
	if openssl != "" {
		require.NoError(t, os.Symlink(openssl, filepath.Join(dir, "openssl")), "link the real OpenSSL executable")
	}

	args = append([]string{"--config", configPath, "--keypair", keypairPath}, args...)
	cmd := exec.CommandContext(t.Context(), binary, args...)
	cmd.Dir = repoRoot
	cmd.Env = append(cmd.Environ(), "PATH="+dir, "XRAY_BUILDER_TEST_RESTART_LOG="+restartLog)
	result := runCLICommand(t, cmd)
	require.Equal(t, 0, result.code, "stderr: %q", result.stderr)

	restarts, err := os.ReadFile(restartLog)
	if wantRestart {
		require.NoError(t, err, "read recorded systemctl calls")
		require.Equal(t, "2\nrestart\nxray\n", string(restarts), "expected one call to systemctl restart xray")
	} else {
		require.ErrorIs(t, err, os.ErrNotExist, "expected no call to systemctl restart xray")
	}

	got, err := os.ReadFile(configPath)
	require.NoError(t, err, "read config after mutation")

	return got
}

func writeTestExecutable(t *testing.T, path, script string) {
	t.Helper()

	// #nosec G306 G703 -- The executable path is inside a test-owned directory.
	err := os.WriteFile(path, []byte(script), 0o700)
	require.NoError(t, err, "write test executable %s", path)
}

func readMutationFixture(t *testing.T, name string) []byte {
	t.Helper()

	fixture, err := mutationFixtures.ReadFile("testdata/mutations/" + name)
	require.NoError(t, err, "read mutation fixture %s", name)

	return fixture
}
