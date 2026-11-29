package linux

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"

	"xray-builder/internal/servercfg"
	"xray-builder/models"
)

const (
	FileModeRead os.FileMode = 0o644
	ShellPath                = "/usr/bin/sh"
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
	options *models.MutationArgs,
) error {
	if options.DryRun {
		return nil
	}
	err := l.WriteServerConfig(cfg)
	if err != nil {
		return fmt.Errorf("write server config: %w", err)
	}
	if !options.NoRestart {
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
) (*servercfg.ClientConfig, error) {
	clientConfig := servercfg.ClientConfig{}
	err := ReadJson(filepath.Join(resolveConfigPath(), "client.template.json"), &clientConfig)
	if err != nil {
		return nil, fmt.Errorf("read client template: %w", err)
	}
	first := clientConfig.FirstOutbound()

	stream := &inbound.StreamSettings
	settings := first.StreamSettings
	settings.Network = stream.Network
	settings.XhttpSettings = stream.XhttpSettings

	settings.Security = stream.Security
	if settings.Security == "" {
		settings.Security = "none"
	}

	serverAddr := inbound.Listen
	serverPort := inbound.Port
	flow := ""
	switch settings.Security {
	case "reality":
		settings.RealitySettings, err = l.clientRealitySettings(
			settings.RealitySettings,
			stream.RealitySettings.ServerNames,
			client.ShortId,
		)
		if err != nil {
			return nil, err
		}
		serverAddr = ""
		serverPort = 443
		if stream.Network != "xhttp" {
			flow = "xtls-rprx-vision"
		}
	case "none":
		settings.RealitySettings = nil
	default:
		return nil, fmt.Errorf("unsupported inbound stream security %q", settings.Security)
	}

	if serverAddr == "" || serverAddr == "0.0.0.0" || serverAddr == "::" {
		serverAddr, err = l.GetServerAddr(ctx)
		if err != nil {
			return nil, fmt.Errorf("get server address: %w", err)
		}
	}

	first.Settings.Vnext = []servercfg.ClientVnext{{
		Address: serverAddr,
		Port:    serverPort,
		Users: []servercfg.ClientUser{
			{
				Id:         client.Id,
				Flow:       flow,
				Encryption: "none",
				Comment:    client.Comment,
			},
		},
	}}

	return &clientConfig, nil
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
