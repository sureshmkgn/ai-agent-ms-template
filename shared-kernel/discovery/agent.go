package discovery

import (
	"context"
	"template/shared-kernel/model"
)

type AgentDiscovery interface {
	Register(ctx context.Context, agent model.AgentRecord) error
	FindByCapability(ctx context.Context, capability string) ([]model.AgentRecord, error)
}

//Agent startup

// agent := model.AgentRecord{
// 	ID:           "payment-agent",
// 	InstanceID:   "payment-agent@pod-1",
// 	Protocol:     "a2a/v1",
// 	Endpoint:     "grpc://payment-agent:9000",
// 	Capabilities: []string{"payment.refund"},
// 	Version:      "v1",
// 	TTL:          30,
// }

// _ = agentDiscovery.Register(context.Background(), agent)

//Agent discovery

// agents, err := agentDiscovery.FindByCapability(ctx, "payment.refund")
// if err != nil || len(agents) == 0 {
// 	// fallback / retry
// }

// target := agents[0]
// // establish A2A session


