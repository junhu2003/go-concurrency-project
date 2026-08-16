package manager

import (
	"context"
	"fmt"
	"sync"

	"go-concurrency-project/models"
	"go-concurrency-project/worker"
)

type TaskManager struct {
	WorkerCount int
	stats       *models.Statistics
}

func NewTaskManager(workCount int, stats *models.Statistics) *TaskManager {
	return &TaskManager{
		WorkerCount: workCount,
		stats:       stats,
	}
}

func (m *TaskManager) Run(ctx context.Context, tasks []models.Task) {
	taskChannel := make(chan models.Task)

	var wg sync.WaitGroup
	wg.Add(m.WorkerCount)

	for i := 1; i <= m.WorkerCount; i++ {
		go worker.Worker(i, taskChannel, &wg, m.stats, ctx)
	}

	for _, task := range tasks {
		select {
		case <-ctx.Done():
			fmt.Println("Task Manager is cancelled.")
			close(taskChannel)
			wg.Wait()
			return
		case taskChannel <- task:
			fmt.Printf("Task %d is sent to channel\n", task.ID)
		}
	}

	close(taskChannel)
	wg.Wait()

	fmt.Println("All tasks are finished.")
}