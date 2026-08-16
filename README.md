# Concurrency Project

This project demonstrates a small Go concurrency example using worker goroutines and a task manager.

## Overview

- `main.go` starts the program and runs a sample task list.
- `manager/manager.go` contains the `TaskManager` that distributes work to workers.
- `worker/worker.go` runs each worker goroutine.
- `models/Statistics.go` tracks completion statistics safely using a mutex.
- `models/task.go` defines the task structure.

## Run the project

```bash
go run .
```

## Notes

The task manager uses a context with timeout/cancel behavior so workers stop cleanly if the task processing is canceled.
