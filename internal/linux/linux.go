package linux

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"

	"xray-builder/models"
)

const (
	FileModeRead os.FileMode = 0o644
	ShellPath                = "/usr/bin/sh"
)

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

func (l *LinuxHost) WriteServerConfig(serverConfig *models.ServerConfig) error {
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
	cfg *models.ServerConfig,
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

func WriteToFile[T any](path string, obj *T) error {
	result, err := json.MarshalIndent(obj, "", "    ")
	if err != nil {
		return fmt.Errorf("json.MarshalIndent: %w", err)
	}
	result = append(result, '\n')

	err = os.WriteFile(path, result, FileModeRead)
	if err != nil {
		return fmt.Errorf("os.WriteFile: %w", err)
	}

	return nil
}

func FromStdOut(value string) (*models.KeyPair, error) {
	values := strings.Split(strings.TrimSuffix(value, "\n"), "\n")
	if len(values) < 2 { //nolint:mnd
		return nil, &KeyPairServiceError{Type: InvalidResponse}
	}
	private, public := values[0], values[1]
	if private == "" || public == "" {
		return nil, &KeyPairServiceError{Type: InvalidResponse}
	}
	private = removePrefix(private)
	public = removePrefix(public)

	return models.NewKeyPair(public, private), nil
}

func removePrefix(target string) string {
	// PrivateKey: abcd
	parts := strings.Split(target, ":")

	return strings.TrimSpace(parts[1])
}
