package servercfg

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
