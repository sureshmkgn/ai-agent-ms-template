package etcd

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
	"template/shared-kernel/registry"
)

// Store implements registry.Store using etcd as backend.
type Store struct {
	client *clientv3.Client
	ttl    int64
}

// NewStore creates a new etcd-backed registry store.
func NewStore(endpoints []string, ttlSeconds int64) (*Store, error) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, err
	}

	return &Store{
		client: cli,
		ttl:    ttlSeconds,
	}, nil
}

// Register stores an agent record in etcd.
func (s *Store) Register(ctx context.Context, rec registry.AgentRecord) error {
	if rec.AgentID == "" || rec.Queue == "" {
		return fmt.Errorf("invalid agent registration")
	}

	// Always update registration timestamp
	rec.RegisteredAt = time.Now().UTC().Unix()

	val, err := json.Marshal(rec)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("/registry/agents/%s/%s", rec.AgentID, rec.Version)

	// PERMANENT KEY - no lease, no TTL, lives FOREVER
	_, err = s.client.Put(ctx, key, string(val))
	return err
}

// Deregister removes a specific agent version from etcd.
func (s *Store) Deregister(ctx context.Context, agentID, version string) error {
	key := fmt.Sprintf("/registry/agents/%s/%s", agentID, version)

	_, err := s.client.Delete(ctx, key)
	if err != nil {
		return fmt.Errorf("failed to deregister %s/%s: %w", agentID, version, err)
	}
	return nil
}

// UnregisterAgent removes all versions of an agent.
func (s *Store) UnregisterAgent(ctx context.Context, agentID string) error {
	prefix := fmt.Sprintf("/registry/agents/%s/", agentID)

	_, err := s.client.Delete(ctx, prefix, clientv3.WithPrefix())
	if err != nil {
		return fmt.Errorf("failed to unregister agent %s: %w", agentID, err)
	}
	return nil
}

// Close closes the etcd client connection.
func (s *Store) Close() error {
	return s.client.Close()
}
