package registry

import "context"

type AgentRecord struct {
	AgentID      string
	Version      string
	Queue        string
	Workflows    []string
	Activities   []string
	Capabilities []string
	Endpoint     string
	RegisteredAt int64
}

type Store interface {
	Register(ctx context.Context, rec AgentRecord) error
	Deregister(ctx context.Context, agentID, version string) error
}

// type Store interface {
// 	Put(ctx context.Context, key string, value []byte, ttl int64) error
// 	GetPrefix(ctx context.Context, prefix string) (map[string][]byte, error)
// 	WatchPrefix(ctx context.Context, prefix string) Watcher
// }