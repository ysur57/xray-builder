package servercfg_test

import (
	_ "embed"
	"encoding/json"
	"testing"

	"xray-builder/internal/linux"
	"xray-builder/internal/models"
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

func TestSetupServerPreservesTemplateDest(t *testing.T) {
	t.Parallel()

	config := &servercfg.ServerConfig{
		Inbounds: []servercfg.Inbound{{
			StreamSettings: servercfg.StreamSettingsObject{
				RealitySettings: servercfg.RealitySettingsObject{Dest: "127.0.0.1:8443"},
			},
		}},
	}

	config.SetupServer(&models.KeyPair{Private: "private-key"}, "example.com")

	reality := config.FirstInbound().StreamSettings.RealitySettings
	require.Equal(t, "127.0.0.1:8443", reality.Dest)
	require.Equal(t, []string{"example.com"}, reality.ServerNames)
	require.Equal(t, "private-key", reality.PrivateKey)
}

func TestSetupServerFillsEmptyDest(t *testing.T) {
	t.Parallel()

	config := &servercfg.ServerConfig{
		Inbounds: []servercfg.Inbound{{}},
	}

	config.SetupServer(&models.KeyPair{Private: "private-key"}, "example.com")

	reality := config.FirstInbound().StreamSettings.RealitySettings
	require.Equal(t, "example.com:443", reality.Dest)
	require.Equal(t, []string{"example.com"}, reality.ServerNames)
}

func TestSniffingRouteOnlyRoundTrip(t *testing.T) {
	t.Parallel()

	input := []byte(`{"inbounds":[{"sniffing":{"enabled":true,"destOverride":["http"],"routeOnly":true}}]}`)

	var config servercfg.ServerConfig
	require.NoError(t, json.Unmarshal(input, &config))

	output, err := json.Marshal(&config)
	require.NoError(t, err)
	require.Contains(t, string(output), `"routeOnly":true`)
}

func TestShareLink(t *testing.T) {
	t.Parallel()

	var outbound servercfg.ClientOutbound
	err := json.Unmarshal(clientTest, &outbound)
	require.NoError(t, err)

	link := outbound.ShareLink("server-short-id-for-this-user")
	t.Log(link.String())
	require.Equal(t, ExpectedLink, link.String())
}

func TestShareLinkXhttp(t *testing.T) {
	t.Parallel()

	var outbound servercfg.ClientOutbound
	err := json.Unmarshal(clientXhttpTest, &outbound)
	require.NoError(t, err)

	link := outbound.ShareLink("some-short-id")
	t.Log(link.String())
	require.Equal(t, ExpectedXhttpLink, link.String())
}

func TestClientTemplateUsesFirefoxFingerprint(t *testing.T) {
	t.Parallel()

	var config servercfg.ClientConfig
	err := linux.ReadJson("../../configs/client.template.json", &config)
	require.NoError(t, err, "read client template")

	outbound := config.FirstOutbound()
	require.Equal(t, "firefox", outbound.StreamSettings.RealitySettings.Fingerprint)

	marshalled, err := json.Marshal(outbound)
	require.NoError(t, err, "marshal outbound")
	require.Contains(t, string(marshalled), `"fingerprint":"firefox"`)

	link := outbound.ShareLink("some-short-id")
	require.Equal(t, "firefox", link.Query().Get("fp"), "share link: %s", link.String())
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
	require.NoError(t, err)

	out, err := json.Marshal(cfg)
	require.NoError(t, err)

	var got struct {
		Routing struct {
			Rules []map[string]any `json:"rules"`
		} `json:"routing"`
	}
	err = json.Unmarshal(out, &got)
	require.NoError(t, err)
	require.Len(t, got.Routing.Rules, len(rules))

	for i, raw := range rules {
		var want map[string]any
		err := json.Unmarshal([]byte(raw), &want)
		require.NoError(t, err, "decode rule %d", i)
		require.Equal(t, want, got.Routing.Rules[i], "rule %d changed", i)
	}
}
