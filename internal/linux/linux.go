package linux

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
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
	XrayKeypairPath string
	verbose         bool
}

type CmdOutput struct {
	stdOut string
	stdErr string
}

func NewLinuxHost(xrayConfigPath, xrayKeypairPath string, verbose bool) *LinuxHost {
	return &LinuxHost{
		XrayConfigPath:  xrayConfigPath,
		XrayKeypairPath: xrayKeypairPath,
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
		return "nil", err
	}
	result, _, ok := strings.Cut(out.stdOut, " ")
	if !ok {
		return "", fmt.Errorf("malformed output: %s", out.stdOut)
	}

	return result, nil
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
	err := WriteToFile(l.XrayKeypairPath, &pair)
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
	serverName string,
	client *servercfg.Client,
	keyPair *models.KeyPair,
	serverStreamSettings *servercfg.StreamSettingsObject,
) (*servercfg.ClientConfig, error) {
	clientConfig := servercfg.ClientConfig{}
	err := ReadJson(l.XrayConfigPath+"/client.template.json", &clientConfig)
	if err != nil {
		return nil, fmt.Errorf("internal.ReadJson: %w", err)
	}
	serverAddr, _ := l.GetServerAddr(ctx)
	first := clientConfig.FirstOutbound()

	flow := "xtls-rprx-vision"
	if serverStreamSettings.Network == "xhttp" {
		flow = ""
	}

	vnext := make([]servercfg.ClientVnext, 1)
	vnext[0] = servercfg.ClientVnext{
		Address: serverAddr,
		Port:    443, //nolint:mnd
		Users: []servercfg.ClientUser{
			{
				Id:         client.Id,
				Flow:       flow,
				Encryption: "none",
				Comment:    client.Comment,
			},
		},
	}
	first.Settings.Vnext = vnext
	first.StreamSettings.Network = serverStreamSettings.Network
	first.StreamSettings.RealitySettings.ShortID = client.ShortId
	first.StreamSettings.RealitySettings.ServerName = serverName
	first.StreamSettings.RealitySettings.PublicKey = keyPair.Public

	if serverStreamSettings.XhttpSettings != nil {
		first.StreamSettings.XhttpSettings = &servercfg.XhttpSettingsObject{
			Path: serverStreamSettings.XhttpSettings.Path,
		}
	}

	return &clientConfig, nil
}

func (l *LinuxHost) CreateClient(ctx context.Context, comment, network string) (*servercfg.Client, error) {
	shortId, err := l.GenerateShortId(ctx)
	if err != nil {
		return nil, fmt.Errorf("b.svc.GenerateShortId: %w", err)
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
	config := servercfg.ServerConfig{}
	err := ReadJson(l.XrayConfigPath, &config)
	if err != nil {
		return nil, fmt.Errorf("ReadJson: %w", err)
	}

	return &config, nil
}

func (l *LinuxHost) ReadKeyPair() (*models.KeyPair, error) {
	var result models.KeyPair
	err := ReadJson(l.XrayKeypairPath, &result)
	if err != nil {
		return nil, fmt.Errorf("ReadJson: %w", err)
	}

	return &result, nil
}
