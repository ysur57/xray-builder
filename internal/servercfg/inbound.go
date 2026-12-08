package servercfg

type SniffingObject struct {
	DestOverride []string `json:"destOverride"`
	Enabled      bool     `json:"enabled"`
	RouteOnly    bool     `json:"routeOnly,omitempty"`
}

type Inbound struct {
	Listen         string               `json:"listen"`
	Protocol       string               `json:"protocol"`
	Settings       InboundSettings      `json:"settings"`
	Sniffing       SniffingObject       `json:"sniffing"`
	StreamSettings StreamSettingsObject `json:"streamSettings"`
	Port           int                  `json:"port"`
}

type StreamSettingsObject struct {
	XhttpSettings   *XhttpSettingsObject  `json:"xhttpSettings,omitempty"`
	Network         string                `json:"network"`
	Security        string                `json:"security"`
	RealitySettings RealitySettingsObject `json:"realitySettings"`
}

type InboundSettings struct {
	Decryption string   `json:"decryption"`
	Clients    []Client `json:"clients"`
}
