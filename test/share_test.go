//go:build integration

package cmd_test //revive:disable-line:package-directory-mismatch

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"xray-builder/internal/servercfg"

	"github.com/stretchr/testify/require"
)

const plainXHTTPConfig = `{
	"inbounds": [
		{
			"listen": "127.0.0.1",
			"port": 10000,
			"protocol": "vless",
			"settings": {
				"clients": [
					{
						"id": "c3fd26b4-9335-4f75-ad6f-3bd4eadae7be",
						"shortId": "0123456789abcdef",
						"email": "qwert"
					}
				]
			},
			"streamSettings": {
				"network": "xhttp",
				"security": "none",
				"realitySettings": {
					"serverNames": null,
					"shortIds": ["0123456789abcdef"]
				},
				"xhttpSettings": {
					"path": "/xh/"
				}
			}
		}
	]
}`

const tcpRealityConfig = `{
	"inbounds": [
		{
			"listen": "0.0.0.0",
			"port": 443,
			"protocol": "vless",
			"settings": {
				"clients": [
					{
						"id": "c3fd26b4-9335-4f75-ad6f-3bd4eadae7be",
						"flow": "xtls-rprx-vision",
						"shortId": "0123456789abcdef",
						"email": "qwert"
					}
				]
			},
			"streamSettings": {
				"network": "tcp",
				"security": "reality",
				"realitySettings": {
					"serverNames": ["example.com"],
					"shortIds": ["0123456789abcdef"]
				}
			}
		}
	]
}`

func TestCliShare(t *testing.T) {
	t.Parallel()

	//nolint:usetesting // Use the same template lookup as go run.
	buildDir, err := os.MkdirTemp("/tmp", "go-build-xray-builder-share-")
	require.NoError(t, err)
	t.Cleanup(func() {
		err := os.RemoveAll(buildDir)
		if err != nil {
			t.Errorf("remove CLI build directory: %v", err)
		}
	})
	binary := buildCLI(t, buildDir)
	configPath := createConfig(t, []byte(plainXHTTPConfig))
	missingKeypair := filepath.Join(t.TempDir(), "missing-keypair.json")

	t.Run("XHTTP link without REALITY", func(t *testing.T) {
		t.Parallel()

		cmd := exec.CommandContext(t.Context(), binary, "--config", configPath, "--keypair", missingKeypair,
			"share", "-u", "qwert")
		cmd.Dir = repoRoot
		result := runCLICommand(t, cmd)
		require.Equal(t, 0, result.code, "stderr: %q", result.stderr)
		require.Empty(t, result.stderr)
		const want = "vless://c3fd26b4-9335-4f75-ad6f-3bd4eadae7be@127.0.0.1:10000" +
			"?encryption=none&path=%2Fxh%2F&security=none&type=xhttp#xhttp\n"
		require.Equal(t, want, result.stdout)
	})

	t.Run("XHTTP client JSON without REALITY", func(t *testing.T) {
		t.Parallel()

		cmd := exec.CommandContext(t.Context(), binary, "--config", configPath, "--keypair", missingKeypair,
			"share", "-u", "qwert", "--format", "json")
		cmd.Dir = repoRoot
		result := runCLICommand(t, cmd)
		require.Equal(t, 0, result.code, "stderr: %q", result.stderr)
		require.Empty(t, result.stderr)

		var config servercfg.ClientConfig
		require.NoError(t, json.Unmarshal([]byte(result.stdout), &config))
		require.NotEmpty(t, config.Outbounds)
		outbound := config.FirstOutbound()
		require.Equal(t, "vless", outbound.Protocol)
		require.Equal(t, "none", outbound.StreamSettings.Security)
		require.Equal(t, "/xh/", outbound.StreamSettings.XhttpSettings.Path)
		require.NotContains(t, result.stdout, `"realitySettings"`)
		require.Len(t, outbound.Settings.Vnext, 1)
		server := outbound.Settings.Vnext[0]
		require.Equal(t, "127.0.0.1", server.Address)
		require.Equal(t, 10000, server.Port)
		require.Len(t, server.Users, 1)
		require.Equal(t, "c3fd26b4-9335-4f75-ad6f-3bd4eadae7be", server.Users[0].Id)
	})

	t.Run("unsupported inbound shape", func(t *testing.T) {
		t.Parallel()

		config := strings.Replace(plainXHTTPConfig, `"network": "xhttp"`, `"network": "ws"`, 1)
		config = strings.Replace(config, `"security": "none"`, `"security": "tls"`, 1)
		path := createConfig(t, []byte(config))
		cmd := exec.CommandContext(t.Context(), binary, "--config", path, "--keypair", missingKeypair,
			"share", "-u", "qwert")
		cmd.Dir = repoRoot
		requireCliError(t, runCLICommand(t, cmd), 1, "unsupported inbound")
	})

	t.Run("XHTTP link falls back to the server address", func(t *testing.T) {
		t.Parallel()

		config := strings.Replace(plainXHTTPConfig, `"listen": "127.0.0.1"`, `"listen": "0.0.0.0"`, 1)
		path := createConfig(t, []byte(config))
		dir := t.TempDir()
		writeTestExecutable(t, filepath.Join(dir, "hostname"), "#!/usr/bin/sh\nprintf '192.0.2.10 \n'\n")

		cmd := exec.CommandContext(t.Context(), binary, "--config", path, "--keypair", missingKeypair,
			"share", "-u", "qwert")
		cmd.Dir = repoRoot
		cmd.Env = append(cmd.Environ(), "PATH="+dir)
		result := runCLICommand(t, cmd)
		require.Equal(t, 0, result.code, "stderr: %q", result.stderr)
		require.Empty(t, result.stderr)
		const want = "vless://c3fd26b4-9335-4f75-ad6f-3bd4eadae7be@192.0.2.10:10000" +
			"?encryption=none&path=%2Fxh%2F&security=none&type=xhttp#xhttp\n"
		require.Equal(t, want, result.stdout)
	})

	t.Run("REALITY requires a server name", func(t *testing.T) {
		t.Parallel()

		config := strings.Replace(plainXHTTPConfig, `"security": "none"`, `"security": "reality"`, 1)
		path := createConfig(t, []byte(config))
		cmd := exec.CommandContext(t.Context(), binary, "--config", path, "share", "-u", "qwert")
		cmd.Dir = repoRoot
		requireCliError(t, runCLICommand(t, cmd), 1, "REALITY serverNames")
	})

	t.Run("REALITY link uses legacy key pair", func(t *testing.T) {
		t.Parallel()

		config := strings.Replace(plainXHTTPConfig, `"security": "none"`, `"security": "reality"`, 1)
		config = strings.Replace(config, `"serverNames": null`, `"serverNames": ["example.com"]`, 1)
		path := createConfig(t, []byte(config))
		dir := t.TempDir()
		keypairPath := filepath.Join(dir, "keypair.json")
		require.NoError(t, os.WriteFile(keypairPath, []byte(`{"Pub":"fixture-public-key"}`), 0o600))
		writeTestExecutable(t, filepath.Join(dir, "hostname"), "#!/usr/bin/sh\nprintf '192.0.2.10 \n'\n")

		cmd := exec.CommandContext(t.Context(), binary, "--config", path, "--keypair", keypairPath,
			"share", "-u", "qwert")
		cmd.Dir = repoRoot
		cmd.Env = append(cmd.Environ(), "PATH="+dir)
		result := runCLICommand(t, cmd)
		require.Equal(t, 0, result.code, "stderr: %q", result.stderr)
		require.Empty(t, result.stderr)
		const want = "vless://c3fd26b4-9335-4f75-ad6f-3bd4eadae7be@192.0.2.10:443" +
			"?encryption=none&fp=firefox&path=%2Fxh%2F&pbk=fixture-public-key&security=reality" +
			"&sid=0123456789abcdef&sni=example.com&type=xhttp#reality-xhttp\n"
		require.Equal(t, want, result.stdout)
	})

	t.Run("TCP REALITY link uses legacy key pair", func(t *testing.T) {
		t.Parallel()

		path := createConfig(t, []byte(tcpRealityConfig))
		dir := t.TempDir()
		keypairPath := filepath.Join(dir, "keypair.json")
		require.NoError(t, os.WriteFile(keypairPath, []byte(`{"Pub":"fixture-public-key"}`), 0o600))
		writeTestExecutable(t, filepath.Join(dir, "hostname"), "#!/usr/bin/sh\nprintf '192.0.2.10 \n'\n")

		cmd := exec.CommandContext(t.Context(), binary, "--config", path, "--keypair", keypairPath,
			"share", "-u", "qwert")
		cmd.Dir = repoRoot
		cmd.Env = append(cmd.Environ(), "PATH="+dir)
		result := runCLICommand(t, cmd)
		require.Equal(t, 0, result.code, "stderr: %q", result.stderr)
		require.Empty(t, result.stderr)
		const want = "vless://c3fd26b4-9335-4f75-ad6f-3bd4eadae7be@192.0.2.10:443" +
			"?encryption=none&flow=xtls-rprx-vision&fp=firefox&pbk=fixture-public-key" +
			"&security=reality&sid=0123456789abcdef&sni=example.com&spx=%2F&type=tcp#reality-tcp\n"
		require.Equal(t, want, result.stdout)
	})
}
