package main

import (
	"context"
	"log"

	"platform/shared-kernel/kafka"
	"platform/shared-kernel/temporal"

	"agent-2/activities"
	"agent-2/workflows"
)

func main() {
	// Start Kafka consumer
	go kafka.Consume(
		context.Background(),
		[]string{"localhost:9092"},
		"agent-events",
		func(ctx context.Context, msg []byte) error {
			// Start Temporal workflow
			return temporal.StartWorkflow(
				"agent-2-queue",
				workflows.ConsumeWorkflow,
				string(msg),
			)
		},
	)

	err := temporal.StartWorker(
		temporal.WorkerConfig{
			Address: "localhost:7233",
			Queue:   "agent-2-queue",
		},
		func(w worker.Worker) {
			w.RegisterWorkflow(workflows.ConsumeWorkflow)
			w.RegisterActivity(activities.ProcessMessage)
		},
	)

	if err != nil {
		log.Fatal(err)
	}
}
