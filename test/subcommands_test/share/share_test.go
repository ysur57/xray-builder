package share_test

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"xray-builder/internal/linux"
	"xray-builder/internal/servercfg"
	"xray-builder/test/testcli"

	"github.com/skip2/go-qrcode"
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
		"&sid=2",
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
		"&sid=2",
		"&sni=example.org",
		"&spx=%2F",
		"&type=tcp#reality-tcp",
		"\n",
	}, "")
	require.Equal(t, expectedUrl, res.Stdout)
}

func TestShare_FallsBackToServerAddress(t *testing.T) {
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
	)
	cmd.Dir = testcli.ModuleRoot(t)

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stderr)

	expectedUrl := strings.Join([]string{
		"vless://carol-id@" + net.JoinHostPort(getExpectedServerHost(t), "443"),
		"?encryption=none",
		"&flow=xtls-rprx-vision",
		"&fp=firefox",
		"&pbk=fixture-public-key",
		"&security=reality",
		"&sid=2",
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
	require.Equal(t, "1", realitySettings.ShortID)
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

	expectedLink := strings.Join([]string{
		"vless://carol-id@proxy.example.com:443",
		"?encryption=none",
		"&flow=xtls-rprx-vision",
		"&fp=firefox",
		"&pbk=fixture-public-key",
		"&security=reality",
		"&sid=2",
		"&sni=example.org",
		"&spx=%2F",
		"&type=tcp#reality-tcp",
	}, "")

	expectedQR, err := qrcode.New(expectedLink, qrcode.Medium)
	require.NoError(t, err)
	require.Equal(t, expectedQR.ToSmallString(false)+"\n", res.Stdout)
}

func TestShare_XHTTPReality(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "xhttp_reality.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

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
		"&fp=firefox",
		"&path=%2Fxh",
		"&pbk=fixture-public-key",
		"&security=reality",
		"&sid=2",
		"&sni=example.org",
		"&type=xhttp#reality-xhttp",
		"\n",
	}, "")
	require.Equal(t, expectedUrl, res.Stdout)
}

func TestShare_XHTTPProxied(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "xhttp_proxied.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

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

	expectedUrl := "vless://carol-id@proxy.example.com:443" +
		"?alpn=h2&encryption=none&fp=firefox&host=proxy.example.com" +
		"&mode=stream-one&path=%2Fxh&security=tls&sni=proxy.example.com" +
		"&type=xhttp#xhttp\n"
	require.Equal(t, expectedUrl, res.Stdout)
}

func TestShare_ErrorIfInboundUnsupported(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "unsupported_inbound.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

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
	require.Equal(t, 1, res.ExitCode)
	require.Empty(t, res.Stdout)
	require.Equal(t,
		"host.CreateClientConfig: unsupported inbound: protocol=\"vless\" network=\"ws\" security=\"reality\"\n",
		res.Stderr,
	)
}

func TestShare_XHTTPWithoutDest(t *testing.T) {
	t.Parallel()

	executable := testcli.BuildBinary(t)

	configPath := filepath.Join(t.TempDir(), "server.json")
	require.NoError(t, os.WriteFile(configPath, testcli.ReadConfig(t, "xhttp_proxied.json"), linux.FileModeRead))

	keypairPath := filepath.Join(t.TempDir(), "keypair.json")
	require.NoError(t, os.WriteFile(keypairPath, testcli.ReadConfig(t, "keypair.json"), linux.FileModeRead))

	cmd := exec.CommandContext(t.Context(),
		executable,
		"share",
		"--user", "carol",
		"--config", configPath,
		"--keypair", keypairPath,
	)
	cmd.Dir = testcli.ModuleRoot(t)

	res := testcli.RunCommand(t, cmd)
	require.Equal(t, 0, res.ExitCode, "stderr: %s", res.Stderr)
	require.Empty(t, res.Stderr)

	expectedUrl := strings.Join([]string{
		"vless://carol-id@" + net.JoinHostPort(getExpectedServerHost(t), "443"),
		"?encryption=none",
		"&path=%2Fxh",
		"&security=none",
		"&type=xhttp#xhttp",
		"\n",
	}, "")
	require.Equal(t, expectedUrl, res.Stdout)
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

func getExpectedServerHost(t *testing.T) string {
	t.Helper()

	addrs, err := net.InterfaceAddrs()
	require.NoError(t, err)

	var fallback net.IP
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || !ipNet.IP.IsGlobalUnicast() {
			continue
		}
		if ip4 := ipNet.IP.To4(); ip4 != nil {
			return ip4.String()
		}
		if fallback == nil {
			fallback = ipNet.IP
		}
	}

	require.NotNil(t, fallback, "no global unicast server address found")

	return fallback.String()
}
