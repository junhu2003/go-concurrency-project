package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-concurrency-project/models"
)

func Worker(workerID int, tasks <-chan models.Task, wg *sync.WaitGroup, stats *models.Statistics, ctx context.Context) {
	defer wg.Done()

	for {
		select {

		case <-ctx.Done():
			fmt.Printf("Worker %d cancelled\n",	workerID)
			return

		case task, ok := <-tasks:

			if !ok {
				fmt.Printf("Worker %d stopped\n",	workerID)
				return
			}

			fmt.Printf("Worker %d started Task %d\n",	workerID,	task.ID)

			// Simulate task processing
			select {

				case <-ctx.Done():
					fmt.Printf("Worker %d Task %d cancelled\n",	workerID,	task.ID)
					return

				case <-time.After(6 * time.Second):
					fmt.Printf("Worker %d completed Task %d\n",	workerID,	task.ID)

					stats.IncrementCompleted()
			}
		}
	}
}