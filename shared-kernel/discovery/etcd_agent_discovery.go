package discovery

import (
	"context"
	"encoding/json"
	"strings"

	"template/shared-kernel/model"
	"template/shared-kernel/registry"
)

type EtcdAgentDiscovery struct {
	store registry.Store
}

func NewEtcdAgentDiscovery(store registry.Store) *EtcdAgentDiscovery {
	return &EtcdAgentDiscovery{store: store}
}

func (d *EtcdAgentDiscovery) Register(ctx context.Context, agent model.AgentRecord) error {
	key := "/registry/agents/" + agent.ID + "/" + agent.InstanceID

	data, err := json.Marshal(agent)
	if err != nil {
		return err
	}

	return d.store.Put(ctx, key, data, agent.TTL)
}

func (d *EtcdAgentDiscovery) FindByCapability(
	ctx context.Context,
	capability string,
) ([]model.AgentRecord, error) {

	records, err := d.store.GetPrefix(ctx, "/registry/agents/")
	if err != nil {
		return nil, err
	}

	var result []model.AgentRecord
	for _, v := range records {
		var agent model.AgentRecord
		if err := json.Unmarshal(v, &agent); err != nil {
			continue
		}

		for _, cap := range agent.Capabilities {
			if strings.EqualFold(cap, capability) {
				result = append(result, agent)
				break
			}
		}
	}

	return result, nil
}
