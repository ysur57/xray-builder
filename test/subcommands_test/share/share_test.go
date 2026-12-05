package share_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"xray-builder/internal/linux"
	"xray-builder/internal/servercfg"
	"xray-builder/test/testcli"

	"github.com/stretchr/testify/require"
)

func TestShare_FormatDefaultsToUrl(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "share_user.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

	originalConfig := testcli.ReadConfig(t, "share_user.json")

	cmd := exec.CommandContext(t.Context(),
		executable,
		"share",
		"--user", "carol",
		"--config", configPath,
		"--keypair", keypairPath,
		"--dest", "proxy.example.com:443",
	)
	cmd.Dir = testcli.ModuleRoot(t)

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stderr)

	expectedUrl := strings.Join([]string{
		"vless://carol-id@proxy.example.com:443",
		"?encryption=none",
		"&flow=xtls-rprx-vision",
		"&fp=firefox",
		"&pbk=fixture-public-key",
		"&security=reality",
		"&sid=2222222222222222",
		"&sni=example.org",
		"&spx=%2F",
		"&type=tcp#reality-tcp",
		"\n",
	}, "")
	require.Equal(t, expectedUrl, res.Stdout)

	config, err := os.ReadFile(configPath)
	require.NoError(t, err)
	require.Equal(t, originalConfig, config)
}

func TestShare_DestPort(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "share_user.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"share",
		"--user", "carol",
		"--config", configPath,
		"--keypair", keypairPath,
		"--dest", "proxy.example.com:8443",
	)
	cmd.Dir = testcli.ModuleRoot(t)

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stderr)

	expectedUrl := strings.Join([]string{
		"vless://carol-id@proxy.example.com:8443",
		"?encryption=none",
		"&flow=xtls-rprx-vision",
		"&fp=firefox",
		"&pbk=fixture-public-key",
		"&security=reality",
		"&sid=2222222222222222",
		"&sni=example.org",
		"&spx=%2F",
		"&type=tcp#reality-tcp",
		"\n",
	}, "")
	require.Equal(t, expectedUrl, res.Stdout)
}

func TestShare_FallsBackToServerAddress(t *testing.T) {
	t.Parallel()
	// TODO: dest and port should not be required, the builder should fall back to the server address
	t.Skip("TODO: dest and port should not be required, the builder should fall back to the server address")

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "share_user.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

	stubDir := t.TempDir()

	cmd := exec.CommandContext(t.Context(),
		executable,
		"share",
		"--user", "carol",
		"--config", configPath,
		"--keypair", keypairPath,
	)
	cmd.Dir = testcli.ModuleRoot(t)
	cmd.Env = append(cmd.Environ(),
		"PATH="+stubDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stderr)

	expectedUrl := strings.Join([]string{
		"vless://carol-id@192.0.2.10:443",
		"?encryption=none",
		"&flow=xtls-rprx-vision",
		"&fp=firefox",
		"&pbk=fixture-public-key",
		"&security=reality",
		"&sid=2222222222222222",
		"&sni=example.org",
		"&spx=%2F",
		"&type=tcp#reality-tcp",
		"\n",
	}, "")
	require.Equal(t, expectedUrl, res.Stdout)
}

func TestShare_JSON(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "share_user.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"share",
		"--user", "alice",
		"--config", configPath,
		"--keypair", keypairPath,
		"--dest", "proxy.example.com:8443",
		"--format", "json",
	)
	cmd.Dir = testcli.ModuleRoot(t)

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stderr)

	var clientConfig servercfg.ClientConfig
	require.NoError(t, json.Unmarshal([]byte(res.Stdout), &clientConfig))
	require.NotEmpty(t, clientConfig.Outbounds)

	outbound := clientConfig.FirstOutbound()
	require.Equal(t, "vless", outbound.Protocol)
	require.NotNil(t, outbound.Settings)
	require.NotNil(t, outbound.StreamSettings)
	require.Equal(t, "tcp", outbound.StreamSettings.Network)
	require.Equal(t, "reality", outbound.StreamSettings.Security)

	require.Len(t, outbound.Settings.Vnext, 1)
	vnext := outbound.Settings.Vnext[0]
	require.Equal(t, "proxy.example.com", vnext.Address)
	require.Equal(t, 8443, vnext.Port)
	require.Len(t, vnext.Users, 1)
	require.Equal(t, "alice-id", vnext.Users[0].Id)
	require.Equal(t, "xtls-rprx-vision", vnext.Users[0].Flow)
	require.Equal(t, "none", vnext.Users[0].Encryption)
	require.Equal(t, "alice", vnext.Users[0].Comment)

	require.NotNil(t, outbound.StreamSettings.RealitySettings)
	realitySettings := outbound.StreamSettings.RealitySettings
	require.Equal(t, "example.org", realitySettings.ServerName)
	require.Equal(t, "fixture-public-key", realitySettings.PublicKey)
	require.Equal(t, "1111111111111111", realitySettings.ShortID)
	require.Equal(t, "firefox", realitySettings.Fingerprint)
	require.Equal(t, "/", realitySettings.SpiderX)
}

func TestShare_QR(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "share_user.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"share",
		"--user", "carol",
		"--config", configPath,
		"--keypair", keypairPath,
		// TODO: dest and port should not be required
		"--dest", "proxy.example.com:443",
		"--format", "qr",
	)
	cmd.Dir = testcli.ModuleRoot(t)

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stderr)
	require.NotEmpty(t, res.Stdout)
	// TODO: verify QR code output
}

func TestShare_ErrorIfUserNotFound(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "share_user.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

	originalConfig := testcli.ReadConfig(t, "share_user.json")

	cmd := exec.CommandContext(t.Context(),
		executable,
		"share",
		"--user", "missing",
		"--config", configPath,
		"--keypair", keypairPath,
		"--dest", "proxy.example.com:443",
	)
	cmd.Dir = testcli.ModuleRoot(t)

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 1, res.ExitCode)
	require.Empty(t, res.Stdout)
	require.Contains(t, res.Stderr, "user not found")

	unchangedConfig, err := os.ReadFile(configPath)
	require.NoError(t, err)
	require.Equal(t, originalConfig, unchangedConfig)
}

func TestShare_ErrorIfFormatInvalid(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "share_user.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"share",
		"--user", "carol",
		"--config", configPath,
		"--keypair", keypairPath,
		"--format", "yaml",
	)
	cmd.Dir = testcli.ModuleRoot(t)

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 2, res.ExitCode)
	require.Empty(t, res.Stdout)
	require.Contains(t, res.Stderr, "--format must be link, json, or qr")
}
