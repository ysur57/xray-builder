package commands

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"xray-builder/models"
)

const ShellPath = "/usr/bin/sh"

type BashCmdExecutor struct {
	verbose bool
}

type CmdOutput struct {
	stdOut string
	stdErr string
}

func (b *BashCmdExecutor) GenerateKeyPair(ctx context.Context) (*models.KeyPair, error) {
	out, err := b.Shell(ctx, "xray x25519")
	if err != nil {
		return nil, errors.New(out.stdErr)
	}
	keyPair, err := FromStdOut(out.stdOut)
	if err != nil {
		return nil, err
	}

	return keyPair, nil
}

func (b *BashCmdExecutor) GenerateShortId(ctx context.Context) (*string, error) {
	out, err := b.Shell(ctx, "openssl rand -hex 8")
	if err != nil {
		return nil, err
	}
	result := strings.TrimSuffix(out.stdOut, "\n")

	return &result, nil
}

func (b *BashCmdExecutor) GetServerAddr(ctx context.Context) (*string, error) {
	out, err := b.Shell(ctx, "hostname -I")
	if err != nil {
		return nil, err
	}
	result, _, _ := strings.Cut(out.stdOut, " ")

	return &result, nil
}

func (b *BashCmdExecutor) RestartXray(ctx context.Context) error {
	_, err := b.Shell(ctx, "systemctl restart xray")

	return err
}

func (b *BashCmdExecutor) Shell(ctx context.Context, command string) (CmdOutput, error) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, ShellPath, "-c", command)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	if b.verbose {
		fmt.Fprintf(os.Stderr, "command %q: %v\n", command, err)
	}

	if err != nil {
		return CmdOutput{stdOut: stdout.String(), stdErr: stderr.String()}, fmt.Errorf("cmd.Run: %w", err)
	}

	return CmdOutput{stdOut: stdout.String(), stdErr: stderr.String()}, nil
}

func New(verbose bool) *BashCmdExecutor {
	return &BashCmdExecutor{verbose}
}
