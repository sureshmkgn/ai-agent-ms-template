package discovery

import (
	"context"
	"template/shared-kernel/model"
)

type ToolDiscovery interface {
	Register(ctx context.Context, tool model.ToolRecord) error
	FindByFunction(ctx context.Context, fn string) ([]model.ToolRecord, error)
}
