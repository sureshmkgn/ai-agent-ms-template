package model

type ToolRecord struct {
	ID       string `json:"id"`
	Protocol string `json:"protocol"` // mcp/v1
	Endpoint string `json:"endpoint"`

	Functions []string `json:"functions"`
	Version   string   `json:"version"`

	TTL int64 `json:"ttl"`
}
