package workflows

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

func ProduceWorkflow(ctx workflow.Context, payload string) error {
	opts := workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, opts)

	return workflow.ExecuteActivity(
		ctx,
		"ProduceEvent",
		payload,
	).Get(ctx, nil)
}
