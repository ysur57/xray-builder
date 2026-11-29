//revive:disable:max-public-structs
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"xray-builder/internal"

	"github.com/google/uuid"
	"github.com/samber/lo"
)

var (
	ErrEmptyPath    = errors.New("empty path")
	ErrUserNotFound = errors.New("user not found")
)

type LogObject struct {
	LogLevel string `json:"loglevel"`
}

type InboundSettings struct {
	Decryption string   `json:"decryption"`
	Clients    []Client `json:"clients"`
}

type Client struct {
	Id   string `json:"id"`
	Flow string `json:"flow,omitempty"`

	// Used to identify client in the `realitySettings.shortIds`.
	ShortId string `json:"shortId"`

	// Comment for the user.
	// Field name `email` is for compatibility with 3x-ui.
	Comment string `json:"email"`
}

type RealitySettingsObject struct {
	Dest         string   `json:"dest"`
	PrivateKey   string   `json:"privateKey"`
	MinClientVer string   `json:"minClientVer"`
	MaxClientVer string   `json:"maxClientVer"`
	ServerNames  []string `json:"serverNames"`
	ShortIds     []string `json:"shortIds"`
	Xver         int      `json:"xver"`
	MaxTimeDiff  int      `json:"maxTimeDiff"`
	Show         bool     `json:"show"`
}

type XhttpSettingsObject struct {
	Path string `json:"path"`
}

type StreamSettingsObject struct {
	XhttpSettings   *XhttpSettingsObject  `json:"xhttpSettings,omitempty"`
	Network         string                `json:"network"`
	Security        string                `json:"security"`
	RealitySettings RealitySettingsObject `json:"realitySettings"`
}

type SniffingObject struct {
	DestOverride []string `json:"destOverride"`
	Enabled      bool     `json:"enabled"`
}

type Inbound struct {
	Listen         string               `json:"listen"`
	Protocol       string               `json:"protocol"`
	Settings       InboundSettings      `json:"settings"`
	Sniffing       SniffingObject       `json:"sniffing"`
	StreamSettings StreamSettingsObject `json:"streamSettings"`
	Port           int                  `json:"port"`
}

type RoutingObject struct {
	DomainStrategy string `json:"domainStrategy"`
	// Kept as raw JSON so rule fields we don't model (protocol, port,
	// network, inboundTag, ...) aren't dropped when the config is rewritten.
	Rules []json.RawMessage `json:"rules"`
}

type Outbound struct {
	Protocol string `json:"protocol"`
	Tag      string `json:"tag"`
}

type PolicyObject struct {
	System struct {
		StatsInboundUplink    bool `json:"statsInboundUplink,omitempty"`
		StatsInboundDownlink  bool `json:"statsInboundDownlink,omitempty"`
		StatsOutboundUplink   bool `json:"statsOutboundUplink,omitempty"`
		StatsOutboundDownlink bool `json:"statsOutboundDownlink,omitempty"`
	} `json:"system"`
	Levels struct {
		Num0 struct {
			StatsUserUplink   bool `json:"statsUserUplink,omitempty"`
			StatsUserDownlink bool `json:"statsUserDownlink,omitempty"`
			Handshake         int  `json:"handshake"`
			ConnIdle          int  `json:"connIdle"`
		} `json:"0"`
	} `json:"levels"`
}

type ServerConfig struct {
	Stats            struct{}  `json:"stats"`
	Log              LogObject `json:"log"`
	configsDirectory string
	Api              ApiConfig     `json:"api"`
	Routing          RoutingObject `json:"routing"`
	Outbounds        []Outbound    `json:"outbounds"`
	Inbounds         []Inbound     `json:"inbounds"`
	Policy           PolicyObject  `json:"policy"`
}

type ApiConfig struct {
	Tag      string   `json:"tag,omitempty"`
	Listen   string   `json:"listen,omitempty"`
	Services []string `json:"services,omitempty"`
}

func NewClient(shortId, comment, network string) *Client {
	flow := "xtls-rprx-vision"
	if network == "xhttp" {
		flow = ""
	}

	return &Client{
		Comment: comment,
		ShortId: shortId,
		Id:      uuid.New().String(),
		Flow:    flow,
	}
}

func NewServerConfig(configsDirectory string) *ServerConfig {
	return &ServerConfig{
		configsDirectory: configsDirectory,
	}
}

func NewEmptyConfig(configDir string) (*ServerConfig, error) {
	config := ServerConfig{}
	err := internal.ReadJson(configDir+"/server.template.json", &config)
	if err != nil {
		return nil, fmt.Errorf("internal.ReadJson: %w", err)
	}

	return &config, nil
}

func ReadConfig(path string) (*ServerConfig, error) {
	if path == "" {
		return nil, ErrEmptyPath
	}
	config := ServerConfig{}
	err := internal.ReadJson(path, &config)
	if err != nil {
		return nil, fmt.Errorf("internal.ReadJson: %w", err)
	}

	return &config, nil
}

func (s *ServerConfig) FirstInbound() *Inbound {
	return &s.Inbounds[0]
}

func (s *ServerConfig) ServerName() string {
	return s.FirstInbound().StreamSettings.RealitySettings.ServerNames[0]
}

func (s *ServerConfig) ReadName() (string, error) {
	name, err := os.ReadFile(filepath.Join(s.configsDirectory, "name"))
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("os.ReadFile: %w", err)
	}

	return strings.TrimSpace(string(name)), nil
}

func (s *ServerConfig) AppendClient(
	client *Client,
) {
	inbound := s.FirstInbound()
	inbound.Settings.Clients = append(inbound.Settings.Clients, *client)
	inbound.StreamSettings.RealitySettings.ShortIds = append(
		inbound.StreamSettings.RealitySettings.ShortIds,
		client.ShortId,
	)
}

func (s *ServerConfig) SetPrivateKey(
	keyPair *KeyPair,
) {
	s.FirstInbound().StreamSettings.RealitySettings.PrivateKey = keyPair.Private
}

func (s *ServerConfig) SetDestinationAddress(addr string) {
	inbound := s.FirstInbound()
	inbound.StreamSettings.RealitySettings.Dest = addr + ":443"
	inbound.StreamSettings.RealitySettings.ServerNames = []string{addr}
}

func (s *ServerConfig) SetupServer(
	keyPair *KeyPair,
	destination string,
) {
	// NOTE: perhaps we dont need this SetPrivateKey func at all
	s.SetPrivateKey(keyPair)
	s.SetDestinationAddress(destination)
}

func (s *ServerConfig) GetUsers() []Client {
	return s.FirstInbound().Settings.Clients
}

func (s *ServerConfig) GetUser(userIdOrComment string) (*Client, error) {
	inbound := s.FirstInbound()

	client, isFound := lo.Find(inbound.Settings.Clients, func(user Client) bool {
		return user.Comment == userIdOrComment || user.Id == userIdOrComment
	})

	if !isFound {
		return nil, ErrUserNotFound
	}

	return &client, nil
}

func (s *ServerConfig) RemoveUser(userIdOrComment string) (*Client, error) {
	inbound := s.FirstInbound()
	user, err := s.GetUser(userIdOrComment)
	if err != nil {
		return nil, fmt.Errorf("GetUser: %w", err)
	}

	_, _ = s.ToggleUserEnabled(user.Id, false) //nolint:errcheck

	inbound.Settings.Clients = lo.Filter(inbound.Settings.Clients, func(c Client, _ int) bool {
		return c.Id != user.Id
	})

	return user, nil
}

func (s *ServerConfig) ToggleUserEnabled(userComment string, isEnabled bool) (*Client, error) { //nolint: revive
	inbound := s.FirstInbound()

	shortIds := inbound.StreamSettings.RealitySettings.ShortIds
	user, err := s.GetUser(userComment)
	if err != nil {
		return nil, fmt.Errorf("GetUser: %w", err)
	}

	if isEnabled {
		if lo.Contains(shortIds, user.ShortId) {
			return user, nil
		}
		shortIds = append(shortIds, user.ShortId)
		inbound.StreamSettings.RealitySettings.ShortIds = shortIds
	} else {
		inbound.StreamSettings.RealitySettings.ShortIds = lo.Filter(shortIds, func(item string, _ int) bool {
			return item == user.ShortId
		})
	}

	return user, nil
}

// ReadKeyPair TODO: move.
func ReadKeyPair(path string) (*KeyPair, error) {
	var result KeyPair
	err := internal.ReadJson(path, &result)
	if err != nil {
		return nil, fmt.Errorf("internal.ReadJson: %w", err)
	}

	return &result, nil
}
