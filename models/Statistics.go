package models

import (
	"sync"
)

type Statistics struct {
	mu        sync.Mutex
	Completed int
	Failed    int
}

func (s *Statistics) AddCompleted() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Completed++
}

func (s *Statistics) AddFailed() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Failed++
}

func (s *Statistics) IncrementCompleted() {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.Completed++
}

func (s *Statistics) IncrementFailed() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Failed++
}