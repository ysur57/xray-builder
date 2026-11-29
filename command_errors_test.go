package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIErrorProcess(t *testing.T) {
	t.Parallel()

	if os.Getenv("XRAY_BUILDER_CLI_TEST") != "1" {
		return
	}
	for i, value := range os.Args {
		if value == "--" {
			os.Args = append([]string{"xray-builder"}, os.Args[i+1:]...)
			main()
			t.Fatal()
		}
	}
	t.Fatal("missing command arguments")
}

func TestCLIErrorExit(t *testing.T) {
	t.Parallel()

	configPath := filepath.Join(t.TempDir(), "server.json")
	const configFilename = "server.json"
	config := []byte(`{
	"inbounds": [
		{
			"settings": {
				"clients": [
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
}`)
	cases := []struct {
		name string
		text string
		args []string
		code int
	}{
		{
			name: "no command",
			text: "a subcommand is required",
			args: nil,
			code: 2,
		},
		{
			name: "missing user",
			text: "--user is required",
			args: []string{"add"},
			code: 2,
		},
		{
			name: "unknown flag",
			text: "unknown argument",
			args: []string{"--unknown"},
			code: 2,
		},
		{
			name: "invalid format",
			text: "--format must be link, json, or qr",
			args: []string{"--user", "alice", "share", "--format", "yaml"},
			code: 2,
		},
		{
			name: "preview read command",
			text: "require a modifying command",
			args: []string{"--dry-run", "users"},
			code: 2,
		},
		{
			name: "no restart share",
			text: "require a modifying command",
			args: []string{"--no-restart", "--user", "alice", "share"},
			code: 2,
		},
		{
			name: "missing config",
			text: ".missing",
			args: []string{"--config", configFilename + ".missing", "users"},
			code: 1,
		},
		{
			name: "missing remove user",
			text: "user not found",
			args: []string{"--config", configFilename, "--user", "missing", "remove"},
			code: 1,
		},
		{
			name: "missing enable user",
			text: "user not found",
			args: []string{"--config", configFilename, "--user", "missing", "enable"},
			code: 1,
		},
		{
			name: "missing disable user",
			text: "user not found",
			args: []string{"--config", configFilename, "--user", "missing", "disable"},
			code: 1,
		},
		{
			name: "duplicate user",
			text: "user already exists",
			args: []string{"--config", configFilename, "--user", "alice", "add"},
			code: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			arguments := append([]string{"-test.run=^TestCLIErrorProcess$", "--"}, tc.args...)
			cmd := exec.CommandContext(t.Context(), os.Args[0], arguments...)
			cmd.Env = append(os.Environ(), "XRAY_BUILDER_CLI_TEST=1")
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d; stderr: %s", err, tc.code, stderr.String())
			}
			if !strings.Contains(stderr.String(), tc.text) {
				t.Errorf("stderr = %q, want %q", stderr.String(), tc.text)
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %q", stdout.String())
			}
			if strings.Contains(stderr.String(), "panic:") {
				t.Errorf("unexpected panic: %s", stderr.String())
			}
			got, err := os.ReadFile(configPath)
			if err != nil || !bytes.Equal(got, config) {
				t.Fatalf("config changed after failed command: %v", err)
			}
		})
	}
}
