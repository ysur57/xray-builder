package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"xray-builder/domain/services/osservice"
	"xray-builder/internal"
	"xray-builder/models"
)

type configServiceStub struct {
	osservice.OsService

	writeErr   error
	restartErr error
	writes     int
	restarts   int
}

func (s *configServiceStub) WriteServerConfig(*models.ServerConfig) error {
	s.writes++

	return s.writeErr
}

func (s *configServiceStub) RestartXray(ctx context.Context) error {
	_ = ctx
	s.restarts++

	return s.restartErr
}

func TestApplyServerConfig(t *testing.T) {
	t.Parallel()

	failure := errors.New("operation failed")
	cases := []struct {
		writeErr   error
		restartErr error
		wantErr    error
		name       string
		writes     int
		restarts   int
		options    models.MutationArgs
	}{
		{name: "default", writes: 1, restarts: 1},
		{name: "dry run", options: models.MutationArgs{DryRun: true}},
		{name: "no restart", options: models.MutationArgs{NoRestart: true}, writes: 1},
		{name: "both flags", options: models.MutationArgs{DryRun: true, NoRestart: true}},
		{name: "write failure", writeErr: failure, writes: 1, wantErr: failure},
		{name: "restart failure", restartErr: failure, writes: 1, restarts: 1, wantErr: failure},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			service := &configServiceStub{writeErr: tc.writeErr, restartErr: tc.restartErr}
			err := applyServerConfig(t.Context(), service, &models.ServerConfig{}, &tc.options)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}

			if service.writes != tc.writes || service.restarts != tc.restarts {
				t.Fatalf(
					"writes/restarts = %d/%d, want %d/%d",
					service.writes, service.restarts, tc.writes, tc.restarts,
				)
			}
		})
	}
}

func TestMutationPreview(t *testing.T) {
	t.Parallel()

	configPath := filepath.Join(t.TempDir(), "server.json")
	config := []byte(`
		{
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
		}
	`)
	err := os.WriteFile(configPath, config, internal.FileModeRead)
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"add", "remove", "enable", "disable"} {
		t.Run(action, func(t *testing.T) {
			t.Parallel()

			user := "alice"
			if action == "add" {
				user = "bob"
			}
			cmd := exec.CommandContext(
				t.Context(),
				os.Args[0],
				"-test.run=^TestCLIErrorProcess$",
				"--",
				"--config",
				configPath,
				"--user",
				user,
				"--dry-run",
				action,
			)
			cmd.Env = append(os.Environ(), "XRAY_BUILDER_CLI_TEST=1")

			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			if err != nil {
				t.Fatalf("preview failed: %v; stderr: %s", err, stderr.String())
			}

			if !strings.Contains(stdout.String(), "would "+action+" user") || stderr.Len() != 0 {
				t.Fatalf("unexpected output: stdout=%q stderr=%q", stdout.String(), stderr.String())
			}

			got, err := os.ReadFile(configPath)
			if err != nil || !bytes.Equal(got, config) {
				t.Fatalf("preview changed config: %v", err)
			}
		})
	}
}
