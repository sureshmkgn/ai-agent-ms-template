package main

import (
	"log"
    "context"
    "time"
	"template/registry-service/infra/etcd"
    "template/shared-kernel/a2a"
	"template/shared-kernel/registry"
	// "template/shared-kernel/kafka"
	// "template/shared-kernel/temporal"

	// "template/agent-1/activities"
	// "template/agent-1/workflows"
)

func main() {
	
	
// 1️⃣ Connect to etcd store
	store, err := etcd.NewStore([]string{"localhost:2379"}, 10) // TTL 10s
	if err != nil {
		log.Fatal("Failed to connect to etcd:", err)
	}

	// 2️⃣ Create registrar
	registrar := a2a.NewRegistrar(store)

	// 3️⃣ Prepare agent record
	agent := registry.AgentRecord{
		AgentID:      "agent-1",
		Version:      "v1",
		Queue:        "queue-1",
		Workflows:    []string{"wf1"},
		Activities:   []string{"act1"},
		Capabilities: []string{"cap1"},
		Endpoint:     "localhost:1234",
	}

	// 4️⃣ Register agent (with TTL refresh)
	ctx := context.Background()
	if err := registrar.Register(ctx, agent); err != nil {
		log.Fatal("A2A registration failed:", err)
	}
	log.Println("Agent-1 registered via A2A")

	// Optional: refresh registration periodically
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if err := registrar.Register(ctx, agent); err != nil {
				log.Println("Failed to refresh registration:", err)
			} else {
				log.Println("Registration refreshed")
			}
		}
	}()

// 	// 2️⃣ Start Kafka producer and Temporal worker

	
// 	producer := kafka.NewProducer(
// 		[]string{"localhost:9092"},
// 		"agent-events",
// 	)
// // Ensure producer is closed on exit

// 	err := temporal.StartWorker(
// 		temporal.WorkerConfig{
// 			Address: "localhost:7233",
// 			Queue:   "agent-1-queue",
// 		},
// 		func(w worker.Worker) {
// 			w.RegisterWorkflow(workflows.ProduceWorkflow)
// 			w.RegisterActivity(
// 				&activities.ProducerActivity{Producer: producer},
// 			)
// 		},
// 	)

// 	if err != nil {
// 		log.Fatal(err)
// 	}
}
