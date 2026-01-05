package model

type AgentRecord struct {
	ID           string   `json:"id"`
	Protocol     string   `json:"protocol"` // a2a/v1
	Endpoint     string   `json:"endpoint"` // grpc://...
	Capabilities []string `json:"capabilities"`

	Version string `json:"version"`

	InstanceID string `json:"instance_id"`
	TTL        int64  `json:"ttl"`
}
