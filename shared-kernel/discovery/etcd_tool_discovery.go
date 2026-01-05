package discovery

import (
	"context"
	"encoding/json"
	"strings"

	"template/shared-kernel/model"
	"template/shared-kernel/registry"
)

type EtcdToolDiscovery struct {
	store registry.Store
}

func NewEtcdToolDiscovery(store registry.Store) *EtcdToolDiscovery {
	return &EtcdToolDiscovery{store: store}
}

func (d *EtcdToolDiscovery) Register(ctx context.Context, tool model.ToolRecord) error {
	key := "/registry/tools/" + tool.ID

	data, err := json.Marshal(tool)
	if err != nil {
		return err
	}

	return d.store.Put(ctx, key, data, tool.TTL)
}

func (d *EtcdToolDiscovery) FindByFunction(
	ctx context.Context,
	fn string,
) ([]model.ToolRecord, error) {

	records, err := d.store.GetPrefix(ctx, "/registry/tools/")
	if err != nil {
		return nil, err
	}

	var result []model.ToolRecord
	for _, v := range records {
		var tool model.ToolRecord
		if err := json.Unmarshal(v, &tool); err != nil {
			continue
		}

		for _, f := range tool.Functions {
			if strings.EqualFold(f, fn) {
				result = append(result, tool)
				break
			}
		}
	}

	return result, nil
}
