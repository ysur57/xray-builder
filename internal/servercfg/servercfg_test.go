package servercfg_test

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"strings"
	"testing"

	"xray-builder/internal/linux"
	"xray-builder/internal/servercfg"

	"github.com/stretchr/testify/require"
)

//go:embed fixtures/client-outbound.json
var clientTest []byte

//go:embed fixtures/client-outbound-xhttp.json
var clientXhttpTest []byte

const (
	ExpectedLink      = "vless://4bdb184f-263d-47ce-8a68-c3267278a078@127.0.0.1:443?encryption=none&flow=xtls-rprx-vision&fp=firefox&pbk=some-publicKey&security=reality&sid=server-short-id-for-this-user&sni=www.gggg.com&spx=%2F&type=tcp#reality-tcp" //revive:disable-line:line-length-limit
	ExpectedXhttpLink = "vless://4bdb184f-263d-47ce-8a68-c3267278a078@127.0.0.1:443?encryption=none&fp=firefox&path=%2Fxh&pbk=some-publicKey&security=reality&sid=some-short-id&sni=www.microsoft.com&type=xhttp#reality-xhttp"                           //revive:disable-line:line-length-limit
)

func TestShareLink(t *testing.T) {
	t.Parallel()

	var outbound servercfg.ClientOutbound
	err := json.Unmarshal(clientTest, &outbound)
	require.NoError(t, err)

	link := outbound.ShareLink("server-short-id-for-this-user")
	t.Log(link.String())

	if link.String() != ExpectedLink {
		t.Fatalf("\nExpected %s \ngot %s", ExpectedLink, link.String())
	}
}

func TestShareLinkXhttp(t *testing.T) {
	t.Parallel()

	var outbound servercfg.ClientOutbound
	err := json.Unmarshal(clientXhttpTest, &outbound)
	require.NoError(t, err)

	link := outbound.ShareLink("some-short-id")
	t.Log(link.String())

	if link.String() != ExpectedXhttpLink {
		t.Fatalf("\nExpected %s \ngot %s", ExpectedXhttpLink, link.String())
	}
}

func TestClientTemplateUsesFirefoxFingerprint(t *testing.T) {
	t.Parallel()

	var config servercfg.ClientConfig
	err := linux.ReadJson("../../configs/client.template.json", &config)
	if err != nil {
		t.Fatalf("read client template: %v", err)
	}

	outbound := config.FirstOutbound()
	if fp := outbound.StreamSettings.RealitySettings.Fingerprint; fp != "firefox" {
		t.Fatalf("expected fingerprint firefox, got %q", fp)
	}

	marshalled, err := json.Marshal(outbound)
	if err != nil {
		t.Fatalf("marshal outbound: %v", err)
	}
	if !strings.Contains(string(marshalled), `"fingerprint":"firefox"`) {
		t.Fatalf("expected client JSON to contain firefox fingerprint, got %s", marshalled)
	}

	link := outbound.ShareLink("some-short-id")
	if fp := link.Query().Get("fp"); fp != "firefox" {
		t.Fatalf("expected fp=firefox in share link, got %q (%s)", fp, link.String())
	}
}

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
	input := `{"routing":{"domainStrategy":"IPIfNonMatch","rules":[` + rules[0] + `,` + rules[1] + `,` + rules[2] + `]}}` //revive:disable-line:line-length-limit

	cfg := servercfg.ServerConfig{}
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
