// registry-service/infra/etcd/store_test.go
package etcd_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
	"github.com/stretchr/testify/require"

	"template/shared-kernel/registry"
    "template/registry-service/infra/etcd"
)

func TestStore_RegisterOnly(t *testing.T) {
	ctx := context.Background()

	// --- create store ---
	store, err := etcd.NewStore(
		[]string{"localhost:2379"},
		0, // ttl not used
	)
	require.NoError(t, err)
	defer store.Close()

	// --- test record ---
	rec := registry.AgentRecord{
		AgentID:      "agent-test-1",
		Version:      "v1",
		Queue:        "agent-test-queue",
		Workflows:    []string{"OrderWorkflow"},
		Activities:   []string{"CreateOrder"},
		Capabilities: []string{"order:create"},
		Endpoint:     "grpc://agent-test:9000",
	}

	// --- register (WRITE TO ETCD) ---
	err = store.Register(ctx, rec)
	require.NoError(t, err)

	// --- verify in etcd ---
	raw := newRawClient(t)
	defer raw.Close()

	key := "/registry/agents/agent-test-1/v1"
	resp, err := raw.Get(ctx, key)
	require.NoError(t, err)
	require.Len(t, resp.Kvs, 1)

	var stored registry.AgentRecord
	err = json.Unmarshal(resp.Kvs[0].Value, &stored)
	require.NoError(t, err)

	require.Equal(t, rec.AgentID, stored.AgentID)
	require.Equal(t, rec.Version, stored.Version)
	require.Equal(t, rec.Queue, stored.Queue)
	require.Equal(t, rec.Endpoint, stored.Endpoint)

	// RegisteredAt is int64 (unix seconds)
	require.True(t, stored.RegisteredAt > 0)

	// ❗ NO DEREGISTER
	// Data will remain in etcd after test finishes
}


// helper: raw etcd client for assertions
func newRawClient(t *testing.T) *clientv3.Client {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	require.NoError(t, err)
	return cli
}
