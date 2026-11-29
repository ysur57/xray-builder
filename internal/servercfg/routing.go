package servercfg

import "encoding/json"

type RoutingObject struct {
	DomainStrategy string `json:"domainStrategy"`
	// Kept as raw JSON so rule fields we don't model (protocol, port,
	// network, inboundTag, ...) aren't dropped when the config is rewritten.
	Rules []json.RawMessage `json:"rules"`
}
