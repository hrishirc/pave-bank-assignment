package temporal

import (
	"log"

	"pave-bank-assignment/workflow/core"
	"pave-bank-assignment/workflow/pave_activity"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

const (
	// TaskQueue is the name of the task queue that workers will poll
	TaskQueue = "billing"
)

// StartWorker starts a Temporal worker in the background using the provided client.
// It registers workflows and activities and runs until the process exits.
func StartWorker(temporalClient client.Client) {
	if temporalClient == nil {
		log.Printf("Temporal worker not started: temporal client is nil")
		return
	}

	go func() {
		log.Printf("Starting embedded Temporal worker on task queue: %s", TaskQueue)

		w := worker.New(temporalClient, TaskQueue, worker.Options{})

		// Register workflows
		w.RegisterWorkflow(core.MonthlyBillingWorkflow)

		// Register activities
		w.RegisterActivity(pave_activity.SyncBillToDatabaseActivity)
		w.RegisterActivity(pave_activity.SyncLineItemToDatabaseActivity)

		if err := w.Run(worker.InterruptCh()); err != nil {
			log.Fatalf("Embedded Temporal worker failed: %v", err)
		}
	}()
}
