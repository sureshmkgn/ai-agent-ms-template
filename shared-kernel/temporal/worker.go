package temporal

import (
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

type WorkerConfig struct {
	Address string
	Queue   string
}

func StartWorker(
	cfg WorkerConfig,
	register func(w worker.Worker),
) error {
	c, err := client.Dial(client.Options{
		HostPort: cfg.Address,
	})
	if err != nil {
		return err
	}

	w := worker.New(c, cfg.Queue, worker.Options{})

	// Agent injects its workflows & activities here
	register(w)

	return w.Run(worker.InterruptCh())
}
