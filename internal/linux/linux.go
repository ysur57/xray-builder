package linux

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"

	"xray-builder/internal/models"
	"xray-builder/internal/servercfg"
)

const (
	FileModeRead os.FileMode = 0o644
	ShellPath                = "/usr/bin/sh"

	realityClientPort  = 443
	securityNone       = "none"
	securityReality    = "reality"
	securityTLS        = "tls"
	flowVision         = "xtls-rprx-vision"
	networkTCP         = "tcp"
	networkXHTTP       = "xhttp"
	xhttpModeStreamOne = "stream-one"
)

var ErrEmptyPath = errors.New("empty path")

type LinuxHost struct {
	XrayConfigPath  string
	XrayKeyPairPath string
	verbose         bool
}

type CmdOutput struct {
	stdOut string
	stdErr string
}

func NewLinuxHost(xrayConfigPath, xrayKeypairPath string, verbose bool) *LinuxHost {
	return &LinuxHost{
		XrayConfigPath:  xrayConfigPath,
		XrayKeyPairPath: xrayKeypairPath,
		verbose:         verbose,
	}
}

func (l *LinuxHost) GenerateKeyPair(ctx context.Context) (*models.KeyPair, error) {
	out, err := l.Shell(ctx, "xray x25519")
	if err != nil {
		return nil, errors.New(out.stdErr)
	}
	keyPair, err := FromStdOut(out.stdOut)
	if err != nil {
		return nil, err
	}

	return keyPair, nil
}

func (l *LinuxHost) GetServerAddr(ctx context.Context) (string, error) {
	out, err := l.Shell(ctx, "hostname -I")
	if err != nil {
		return "", err
	}
	addresses := strings.Fields(out.stdOut)
	if len(addresses) == 0 {
		return "", fmt.Errorf("malformed output: %s", out.stdOut)
	}

	return addresses[0], nil
}

func (l *LinuxHost) GenerateShortId(ctx context.Context) (*string, error) {
	out, err := l.Shell(ctx, "openssl rand -hex 8")
	if err != nil {
		return nil, err
	}
	result := strings.TrimSuffix(out.stdOut, "\n")

	return &result, nil
}

func (l *LinuxHost) WriteServerConfig(serverConfig *servercfg.ServerConfig) error {
	err := WriteToFile(l.XrayConfigPath, &serverConfig)
	if err != nil {
		return err
	}

	return nil
}

func (l *LinuxHost) SaveKeyPair(pair *models.KeyPair) error {
	err := WriteToFile(l.XrayKeyPairPath, &pair)
	if err != nil {
		return err
	}

	return nil
}

func (l *LinuxHost) RestartXray(ctx context.Context) error {
	_, err := l.Shell(ctx, "systemctl restart xray")
	if err != nil {
		return err
	}

	return nil
}

func (l *LinuxHost) IsSuperUser() (bool, error) { //revive:disable:unused-receiver
	currentUser, err := user.Current()
	if err != nil {
		return false, fmt.Errorf("os/user.Current: %w", err)
	}

	return currentUser.Username == "root", nil
}

func (l *LinuxHost) Shell(ctx context.Context, command string) (CmdOutput, error) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, ShellPath, "-c", command)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	if l.verbose {
		fmt.Fprintf(os.Stderr, "command %q: %v\n", command, err)
	}

	if err != nil {
		return CmdOutput{stdOut: stdout.String(), stdErr: stderr.String()}, fmt.Errorf("cmd.Run: %w", err)
	}

	return CmdOutput{stdOut: stdout.String(), stdErr: stderr.String()}, nil
}

func (l *LinuxHost) ApplyServerConfig(
	ctx context.Context,
	cfg *servercfg.ServerConfig,
	args models.Args,
) error {
	if args.DryRun {
		return nil
	}
	err := l.WriteServerConfig(cfg)
	if err != nil {
		return fmt.Errorf("write server config: %w", err)
	}
	if !args.NoRestart {
		err := l.RestartXray(ctx)
		if err != nil {
			return fmt.Errorf("server config saved, but Xray restart failed: %w", err)
		}
	}

	return nil
}

func (l *LinuxHost) CreateClientConfig(
	ctx context.Context,
	client servercfg.Client,
	inbound *servercfg.Inbound,
	dest *url.URL,
) (*servercfg.ClientConfig, error) {
	transport, err := resolveClientTransport(inbound)
	if err != nil {
		return nil, err
	}

	clientConfig, err := readClientTemplate()
	if err != nil {
		return nil, err
	}
	outbound := clientConfig.FirstOutbound()
	switch {
	case transport.security == securityNone && dest != nil:
		err = l.buildProxiedXHTTPClientConfig(ctx, client, inbound, outbound, dest)
	case transport.network == networkTCP:
		err = l.buildTCPRealityClientConfig(ctx, client, inbound, outbound, dest)
	case transport.security == securityReality:
		err = l.buildXHTTPRealityClientConfig(ctx, client, inbound, outbound, dest)
	default:
		err = l.buildPlainXHTTPClientConfig(ctx, client, inbound, outbound, dest)
	}
	if err != nil {
		return nil, err
	}

	return clientConfig, nil
}

func readClientTemplate() (*servercfg.ClientConfig, error) {
	clientConfig := servercfg.ClientConfig{}
	err := ReadJson(filepath.Join(resolveConfigPath(), "client.template.json"), &clientConfig)
	if err != nil {
		return nil, fmt.Errorf("read client template: %w", err)
	}
	if len(clientConfig.Outbounds) == 0 {
		return nil, errors.New("client template has no outbounds")
	}
	outbound := clientConfig.FirstOutbound()
	if outbound.Settings == nil {
		return nil, errors.New("client template proxy outbound has no settings")
	}
	if outbound.StreamSettings == nil {
		return nil, errors.New("client template proxy outbound has no streamSettings")
	}

	return &clientConfig, nil
}

type clientTransport struct {
	network  string
	security string
}

func normalizeNetwork(network string) (string, bool) {
	switch network {
	case "", networkTCP, "raw":
		return networkTCP, true
	case networkXHTTP:
		return networkXHTTP, true
	default:
		return "", false
	}
}

func isSupportedTransport(network, security string) bool {
	switch network {
	case networkTCP:
		return security == securityReality
	case networkXHTTP:
		return security == securityReality || security == securityNone
	default:
		return false
	}
}

func resolveClientTransport(inbound *servercfg.Inbound) (*clientTransport, error) {
	// TODO: support TLS (including CDN/reverse-proxy endpoints), ws, grpc, httpupgrade, kcp, and non-VLESS protocols.
	network, isKnown := normalizeNetwork(inbound.StreamSettings.Network)

	security := inbound.StreamSettings.Security
	if security == "" {
		security = securityNone
	}

	if inbound.Protocol != "vless" || !isKnown || !isSupportedTransport(network, security) {
		return nil, unsupportedInbound(inbound)
	}

	return &clientTransport{network: network, security: security}, nil
}

func unsupportedInbound(inbound *servercfg.Inbound) error {
	return fmt.Errorf(
		"unsupported inbound: protocol=%q network=%q security=%q",
		inbound.Protocol,
		inbound.StreamSettings.Network,
		inbound.StreamSettings.Security,
	)
}

func (l *LinuxHost) CreateClient(ctx context.Context, comment, network string) (*servercfg.Client, error) {
	shortId, err := l.GenerateShortId(ctx)
	if err != nil {
		return nil, fmt.Errorf("l.GenerateShortId: %w", err)
	}
	flow := "xtls-rprx-vision"
	if network == "xhttp" {
		flow = ""
	}

	return &servercfg.Client{
		Id:      *shortId,
		Flow:    flow,
		ShortId: *shortId,
		Comment: comment,
	}, nil
}

func (l *LinuxHost) ReadConfig() (*servercfg.ServerConfig, error) {
	config := servercfg.NewServerConfig(resolveConfigPath())
	err := ReadJson(l.XrayConfigPath, config)
	if err != nil {
		return nil, fmt.Errorf("ReadJson: %w", err)
	}

	return config, nil
}

func (l *LinuxHost) ReadKeyPair() (*models.KeyPair, error) {
	var result models.KeyPair
	err := ReadJson(l.XrayKeyPairPath, &result)
	if err != nil {
		return nil, fmt.Errorf("ReadJson: %w", err)
	}

	return &result, nil
}

func (l *LinuxHost) buildTCPRealityClientConfig(
	ctx context.Context,
	client servercfg.Client,
	inbound *servercfg.Inbound,
	outbound *servercfg.ClientOutbound,
	dest *url.URL,
) error {
	// TODO: remove ctx?
	_ = ctx

	settings := outbound.StreamSettings
	settings.Network = networkTCP
	settings.XhttpSettings = nil
	settings.Security = securityReality

	realitySettings, err := l.clientRealitySettings(
		settings.RealitySettings,
		inbound.StreamSettings.RealitySettings.ServerNames,
		client.ShortId,
	)
	if err != nil {
		return err
	}
	settings.RealitySettings = realitySettings

	address := dest.Host
	port, err := strconv.Atoi(dest.Port())
	if err != nil {
		return fmt.Errorf("strconv.Itoa: %w", err)
	}

	outbound.Settings.Vnext = []servercfg.ClientVnext{{
		Address: address,
		Port:    port,
		Users: []servercfg.ClientUser{{
			Id:         client.Id,
			Flow:       "",
			Encryption: "none",
			Comment:    client.Comment,
		}},
	}}

	return nil
}

func (l *LinuxHost) buildXHTTPRealityClientConfig(
	ctx context.Context,
	client servercfg.Client,
	inbound *servercfg.Inbound,
	outbound *servercfg.ClientOutbound,
	dest *url.URL,
) error {
	_ = ctx

	settings := outbound.StreamSettings
	settings.Network = networkXHTTP
	settings.XhttpSettings = getClientXHttpSettingsFromInbound(inbound.StreamSettings.XhttpSettings)
	settings.Security = securityReality

	realitySettings, err := l.clientRealitySettings(
		settings.RealitySettings,
		inbound.StreamSettings.RealitySettings.ServerNames,
		client.ShortId,
	)
	if err != nil {
		return err
	}
	settings.RealitySettings = realitySettings

	address := dest.Host
	port, err := strconv.Atoi(dest.Port())
	if err != nil {
		return fmt.Errorf("strconv.Itoa: %w", err)
	}

	outbound.Settings.Vnext = []servercfg.ClientVnext{{
		Address: address,
		Port:    port,
		Users: []servercfg.ClientUser{{
			Id:         client.Id,
			Flow:       "",
			Encryption: "none",
			Comment:    client.Comment,
		}},
	}}

	return nil
}

func (l *LinuxHost) buildPlainXHTTPClientConfig(
	ctx context.Context,
	client servercfg.Client,
	inbound *servercfg.Inbound,
	outbound *servercfg.ClientOutbound,
	dest *url.URL,
) error {
	_ = ctx

	settings := outbound.StreamSettings
	settings.Network = networkXHTTP
	settings.XhttpSettings = getClientXHttpSettingsFromInbound(inbound.StreamSettings.XhttpSettings)
	settings.Security = securityNone
	settings.RealitySettings = nil

	address := dest.Host
	port, err := strconv.Atoi(dest.Port())
	if err != nil {
		return fmt.Errorf("strconv.Itoa: %w", err)
	}

	outbound.Settings.Vnext = []servercfg.ClientVnext{{
		Address: address,
		Port:    port,
		Users: []servercfg.ClientUser{{
			Id:         client.Id,
			Flow:       "",
			Encryption: "none",
			Comment:    client.Comment,
		}},
	}}

	return nil
}

func (l *LinuxHost) buildProxiedXHTTPClientConfig(
	ctx context.Context,
	client servercfg.Client,
	inbound *servercfg.Inbound,
	outbound *servercfg.ClientOutbound,
	dest *url.URL,
) error {
	_ = ctx

	path := ""
	if inbound.StreamSettings.XhttpSettings != nil {
		path = inbound.StreamSettings.XhttpSettings.Path
	}

	settings := outbound.StreamSettings
	settings.Network = networkXHTTP
	settings.Security = securityTLS
	settings.RealitySettings = nil
	settings.XhttpSettings = &servercfg.ClientXhttpSettings{
		Path: path,
		Host: dest.Host,
		Mode: xhttpModeStreamOne,
	}
	settings.TLSSettings = &servercfg.ClientTLSSettings{
		ServerName:  dest.Host,
		Fingerprint: "firefox",
		ALPN:        []string{"h2"},
	}

	address := dest.Host
	port, err := strconv.Atoi(dest.Port())
	if err != nil {
		return fmt.Errorf("strconv.Itoa: %w", err)
	}

	outbound.Settings.Vnext = []servercfg.ClientVnext{{
		Address: address,
		Port:    port,
		Users: []servercfg.ClientUser{{
			Id:         client.Id,
			Flow:       "",
			Encryption: "none",
			Comment:    client.Comment,
		}},
	}}

	return nil
}

func getClientXHttpSettingsFromInbound(inbound *servercfg.XhttpSettingsObject) *servercfg.ClientXhttpSettings {
	if inbound == nil {
		return nil
	}

	return &servercfg.ClientXhttpSettings{Path: inbound.Path}
}

func (l *LinuxHost) clientRealitySettings(
	settings *servercfg.ClientRealitySettings,
	serverNames []string,
	shortId string,
) (*servercfg.ClientRealitySettings, error) {
	if len(serverNames) == 0 || strings.TrimSpace(serverNames[0]) == "" {
		return nil, errors.New("inbound REALITY serverNames must include a server name")
	}
	keyPair, err := l.ReadKeyPair()
	if err != nil {
		return nil, fmt.Errorf("read REALITY key pair: %w", err)
	}
	if keyPair.Public == "" {
		return nil, errors.New("REALITY key pair has no public key")
	}

	if settings == nil {
		settings = &servercfg.ClientRealitySettings{}
	}
	settings.ShortID = shortId
	settings.ServerName = serverNames[0]
	settings.PublicKey = keyPair.Public

	return settings, nil
}
