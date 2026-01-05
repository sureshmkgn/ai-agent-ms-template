package workflows

import (
	"go.temporal.io/sdk/workflow"
)

func ConsumeWorkflow(ctx workflow.Context, payload string) error {
	return workflow.ExecuteActivity(
		ctx,
		"ProcessMessage",
		payload,
	).Get(ctx, nil)
}
