package main

import (
	"context"
	"fmt"
	"go-concurrency-project/manager"
	"go-concurrency-project/models"
	"time"
)

func main() {

	taskList := []models.Task {
		{ID: 1, Name: "Task 1"},
		{ID: 2, Name: "Task 2"},
		{ID: 3, Name: "Task 3"},
		{ID: 4, Name: "Task 4"},
		{ID: 5, Name: "Task 5"},
	}

	stats := &models.Statistics{}
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5 * time.Second,
	)
	defer cancel()

	taskManager := manager.NewTaskManager(3, stats)
	taskManager.Run(ctx, taskList)

	fmt.Printf("Completed: %d", stats.Completed)	
}
