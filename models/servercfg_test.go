package models_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"xray-builder/models"

	"github.com/stretchr/testify/require"
)

// Rule fields the builder doesn't model (e.g. `protocol`) must survive a
// read/write cycle. Dropping them leaves a rule with no match fields,
// which newer Xray versions refuse to start with.
func TestRoutingRulesRoundTrip(t *testing.T) {
	t.Parallel()

	rules := []string{
		`{"type":"field","protocol":["bittorrent"],"outboundTag":"block"}`,
		`{"type":"field","network":"udp","port":"443","outboundTag":"block"}`,
		`{"type":"field","domain":["geosite:category-ads-all"],"outboundTag":"block"}`,
	}
	input := `{"routing":{"domainStrategy":"IPIfNonMatch","rules":[` + rules[0] + `,` + rules[1] + `,` + rules[2] + `]}}` //nolint: revive

	cfg := models.ServerConfig{}
	err := json.Unmarshal([]byte(input), &cfg)
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}

	var got struct {
		Routing struct {
			Rules []map[string]any `json:"rules"`
		} `json:"routing"`
	}
	err = json.Unmarshal(out, &got)
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Routing.Rules) != len(rules) {
		t.Fatalf("expected %d rules, got %d", len(rules), len(got.Routing.Rules))
	}
	for i, raw := range rules {
		var want map[string]any
		err := json.Unmarshal([]byte(raw), &want)
		if err != nil {
			t.Fatal(err)
		}
		wantJson, err := json.Marshal(want)
		require.NoError(t, err)
		gotJson, err := json.Marshal(got.Routing.Rules[i])
		require.NoError(t, err)
		if !bytes.Equal(wantJson, gotJson) {
			t.Errorf("rule %d changed:\nwant %s\ngot  %s", i, wantJson, gotJson)
		}
	}
}
