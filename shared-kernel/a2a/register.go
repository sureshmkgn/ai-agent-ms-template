package a2a

import (
	"context"
	"time"
    "fmt"
	"template/shared-kernel/registry"
)

type Registrar struct {
	store registry.Store
}

func NewRegistrar(store registry.Store) *Registrar {
	return &Registrar{store: store}
}

func (r *Registrar) Register(ctx context.Context, rec registry.AgentRecord) error {
	rec.RegisteredAt = time.Now().Unix()
	
	// 1️⃣ Deregister the agent first (safe even if it doesn't exist)
	if err := r.store.Deregister(ctx, rec.AgentID, rec.Version); err != nil {
		// You can log this instead of returning if you want to ignore "not found" errors
		fmt.Println("Deregister warning:", err)
	}

	// 2️⃣ Register the new record
	if err := r.store.Register(ctx, rec); err != nil {
		return fmt.Errorf("failed to register agent: %w", err)
	}

	return nil
	
	//return r.store.Register(ctx, rec)
}
