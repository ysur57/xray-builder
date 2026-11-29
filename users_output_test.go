package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"xray-builder/models"
)

func TestWriteClients(t *testing.T) {
	t.Parallel()

	cfg := &models.ServerConfig{Inbounds: []models.Inbound{{
		Settings: models.InboundSettings{Clients: []models.Client{
			{Id: "alice-id", Comment: "alice", ShortId: "alice-short"},
			{Id: "bob-id", Comment: "bob", ShortId: "bob-short"},
		}},
		StreamSettings: models.StreamSettingsObject{
			RealitySettings: models.RealitySettingsObject{ShortIds: []string{"alice-short"}},
		},
	}}}
	var output bytes.Buffer
	err := renderClients(&output, cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "alice\nbob\n" {
		t.Fatalf("text output = %q", got)
	}
	output.Reset()
	err = renderClients(&output, cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	err = json.Unmarshal(output.Bytes(), &got)
	if err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{"id": "alice-id", "name": "alice", "enabled": true},
		{"id": "bob-id", "name": "bob", "enabled": false},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JSON output = %v, want %v", got, want)
	}

	output.Reset()

	cfg.FirstInbound().Settings.Clients = nil

	err = renderClients(&output, cfg, true)
	if err != nil {
		t.Fatal(err)
	}

	if got := output.String(); got != "[]\n" {
		t.Fatalf("empty JSON output = %q", got)
	}

	err = renderClients(&output, &models.ServerConfig{}, true)
	if err == nil {
		t.Fatal("expected an error for a config without inbounds")
	}
}
