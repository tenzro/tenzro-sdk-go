package tenzro

import "encoding/json"

// NodeStatus is the result of tenzro_getNodeStatus. Only fields observed on a
// live node are modelled; unknown fields are ignored. Nullable fields are pointers.
type NodeStatus struct {
	State        string   `json:"state"`
	Roles        []string `json:"roles"`
	HealthStatus string   `json:"health_status"`
	UptimeSecs   uint64   `json:"uptime_secs"`
	BlockHeight  uint64   `json:"block_height"`
	PeerCount    uint64   `json:"peer_count"`
	TEECapable   bool     `json:"tee_capable"`
	TEEVendor    *string  `json:"tee_vendor"`
	IrohEnabled  bool     `json:"iroh_enabled"`
	MachineDID   string   `json:"machine_did"`
	OperatorDID  string   `json:"operator_did"`
	Payee        string   `json:"payee"`
}

// DIDDocument is the result of tenzro_resolveDidDocument. The document shape
// is not modelled yet, so the raw JSON is kept alongside the top-level id when present.
type DIDDocument struct {
	ID  string          `json:"id"`
	Raw json.RawMessage `json:"-"`
}
