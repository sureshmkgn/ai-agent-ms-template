package a2a

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"template/shared-kernel/registry"
	"template/registry-service/infra/etcd"
)

func TestRegistrar_Register_Etcd(t *testing.T) {
	ctx := context.Background()

	// 1. Create real etcd store
	store, err := etcd.NewStore(
		[]string{"localhost:2379"},
		30, // TTL seconds
	)
	require.NoError(t, err)

	registrar := NewRegistrar(store)

	// 2. Create agent record
	rec := registry.AgentRecord{
		AgentID:      "agent-1",
		Version:      "v1",
		Queue:        "queue-1",
		Workflows:    []string{"wf1"},
		Activities:   []string{"act1"},
		Capabilities: []string{"cap1"},
		Endpoint:     "localhost:1234",
	}

	// 3. Register (this writes to etcd)
	err = registrar.Register(ctx, rec)
	require.NoError(t, err)

	// // 4. Verify data exists in etcd
	// stored, err := store.Get(ctx, "agent-1", "v1")
	// require.NoError(t, err)

	// require.Equal(t, "agent-1", stored.AgentID)
	// require.Equal(t, "v1", stored.Version)
	// require.Equal(t, "queue-1", stored.Queue)
	// require.NotZero(t, stored.RegisteredAt)
}
