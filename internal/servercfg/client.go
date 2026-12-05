//revive:disable:max-public-structs
package servercfg

import (
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/samber/lo"
)

type Client struct {
	Id   string `json:"id"`
	Flow string `json:"flow,omitempty"`

	// Used to identify client in the `realitySettings.shortIds`.
	ShortId string `json:"shortId"`

	// Comment for the user.
	// Field name `email` is for compatibility with 3x-ui.
	Comment string `json:"email"`
}

type ClientConfig struct {
	Log       Log              `json:"log"`
	Routing   Routing          `json:"routing"`
	Inbounds  []ClientInbound  `json:"inbounds"`
	Outbounds []ClientOutbound `json:"outbounds"`
}

type Log struct {
	Loglevel string `json:"loglevel"`
}

type Routing struct {
	DomainStrategy string `json:"domainStrategy"`
	Rules          []struct {
		Type        string   `json:"type"`
		Domain      []string `json:"domain,omitempty"`
		OutboundTag string   `json:"outboundTag"`
		IP          []string `json:"ip,omitempty"`
	} `json:"rules"`
}

type ClientInbound struct {
	Settings *struct {
		UDP bool `json:"udp"`
	} `json:"settings,omitempty"`
	Listen   string `json:"listen"`
	Protocol string `json:"protocol"`
	Sniffing struct {
		DestOverride []string `json:"destOverride"`
		Enabled      bool     `json:"enabled"`
	} `json:"sniffing"`
	Port int `json:"port"`
}

type ClientOutbound struct {
	Protocol string `json:"protocol"`
	Settings *struct {
		Vnext []ClientVnext `json:"vnext"`
	} `json:"settings,omitempty"`
	StreamSettings *struct {
		XhttpSettings   *ClientXhttpSettings   `json:"xhttpSettings,omitempty"`
		RealitySettings *ClientRealitySettings `json:"realitySettings,omitempty"`
		TLSSettings     *ClientTLSSettings     `json:"tlsSettings,omitempty"`
		Network         string                 `json:"network"`
		Security        string                 `json:"security"`
	} `json:"streamSettings,omitempty"`
	Tag string `json:"tag"`
}

type ClientRealitySettings struct {
	Fingerprint string `json:"fingerprint"`
	ServerName  string `json:"serverName"`
	PublicKey   string `json:"publicKey"`
	ShortID     string `json:"shortId"`
	SpiderX     string `json:"spiderX"`
	Show        bool   `json:"show"`
}

type ClientTLSSettings struct {
	ServerName  string   `json:"serverName"`
	Fingerprint string   `json:"fingerprint"`
	ALPN        []string `json:"alpn,omitempty"`
}

type ClientXhttpSettings struct {
	Path string `json:"path"`
	Host string `json:"host,omitempty"`
	Mode string `json:"mode,omitempty"`
}

type ClientVnext struct {
	Address string       `json:"address"`
	Users   []ClientUser `json:"users"`
	Port    int          `json:"port"`
}

type ClientUser struct {
	Id         string `json:"id"`
	Flow       string `json:"flow"`
	Encryption string `json:"encryption"`
	Comment    string `json:"comment"`
}

// https://github.com/XTLS/libXray/blob/ebd5526e3ad531ab184fffdaf281512084e8de26/nodep/generate_share.go#L40
// https://github.com/2dust/v2rayNG/blob/b8939763d4f67d5c28950d18da3ced9da88bbb6d/V2rayNG/app/src/main/kotlin/com/v2ray/ang/util/fmt/VlessFmt.kt#L22

func (outbound *ClientOutbound) ShareLink(shortId string) url.URL {
	if outbound.Protocol != "vless" {
		panic("only vless is supported")
	}

	shareUrl := outbound.vlessLink()
	outbound.addStreamSettingsQueryParamsTo(&shareUrl, shortId)

	if streamSettings := outbound.StreamSettings; streamSettings != nil {
		shareUrl.Fragment = streamSettings.Network
		if streamSettings.Security == "reality" {
			shareUrl.Fragment = "reality-" + shareUrl.Fragment
		}
	}

	return shareUrl
}

func (outbound *ClientOutbound) vlessLink() url.URL {
	var link url.URL
	link.Scheme = "vless"
	query := link.Query()

	network := ""
	if outbound.StreamSettings != nil {
		network = outbound.StreamSettings.Network
	}

	for _, vnext := range outbound.Settings.Vnext {
		link.Host = net.JoinHostPort(vnext.Address, strconv.Itoa(vnext.Port))
		for _, user := range vnext.Users {
			link.User = url.User(user.Id)
			addQueryIfNonEmpty(&query, "encryption", user.Encryption)
			if network != "xhttp" {
				addQueryIfNonEmpty(&query, "flow", user.Flow)
			}
		}
	}

	link.RawQuery = query.Encode()

	return link
}

func (outbound *ClientOutbound) addStreamSettingsQueryParamsTo(link *url.URL, shortId string) {
	streamSettings := outbound.StreamSettings
	if streamSettings == nil {
		return
	}

	if lo.IsEmpty(streamSettings.Network) {
		streamSettings.Network = "tcp"
	}

	query := link.Query()

	addQueryIfNonEmpty(&query, "security", streamSettings.Security)
	addQueryIfNonEmpty(&query, "type", streamSettings.Network)

	realitySettings := streamSettings.RealitySettings
	usesReality := streamSettings.Security == "reality" && realitySettings != nil
	if usesReality {
		addQueryIfNonEmpty(&query, "sni", realitySettings.ServerName)
		addQueryIfNonEmpty(&query, "fp", realitySettings.Fingerprint)
		addQueryIfNonEmpty(&query, "pbk", realitySettings.PublicKey)
		addQueryIfNonEmpty(&query, "sid", shortId)
	}

	addTLSSettingsQueryParamsTo(&query, streamSettings.Security, streamSettings.TLSSettings)

	if streamSettings.Network == "xhttp" && streamSettings.XhttpSettings != nil {
		addQueryIfNonEmpty(&query, "path", streamSettings.XhttpSettings.Path)
		addQueryIfNonEmpty(&query, "host", streamSettings.XhttpSettings.Host)
		addQueryIfNonEmpty(&query, "mode", streamSettings.XhttpSettings.Mode)
	} else if usesReality {
		addQueryIfNonEmpty(&query, "spx", realitySettings.SpiderX)
	}

	link.RawQuery = query.Encode()
}

func addTLSSettingsQueryParamsTo(query *url.Values, security string, settings *ClientTLSSettings) {
	if security != "tls" || settings == nil {
		return
	}

	addQueryIfNonEmpty(query, "sni", settings.ServerName)
	addQueryIfNonEmpty(query, "fp", settings.Fingerprint)
	addQueryIfNonEmpty(query, "alpn", strings.Join(settings.ALPN, ","))
}

func addQueryIfNonEmpty(query *url.Values, key, value string) {
	if lo.IsEmpty(value) {
		return
	}

	query.Add(key, value)
}

func (c *ClientConfig) FirstOutbound() *ClientOutbound {
	return &c.Outbounds[0]
}
