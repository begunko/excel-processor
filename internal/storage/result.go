package storage

import (
	"bytes"
	"sync"
	"time"

	"github.com/google/uuid"
)

type StoredResult struct {
	Data      *bytes.Buffer
	Filename  string
	CreatedAt time.Time
}

type ResultStorage struct {
	mu      sync.RWMutex
	results map[string]*StoredResult
	maxAge  time.Duration
}

func NewResultStorage() *ResultStorage {
	s := &ResultStorage{
		results: make(map[string]*StoredResult),
		maxAge:  30 * time.Minute,
	}

	// Запускаем горутину для очистки старых результатов
	go s.cleanup()

	return s
}

func (s *ResultStorage) Save(data *bytes.Buffer, filename string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	taskID := uuid.New().String()
	s.results[taskID] = &StoredResult{
		Data:      data,
		Filename:  filename,
		CreatedAt: time.Now(),
	}

	return taskID
}

func (s *ResultStorage) Get(taskID string) (*StoredResult, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result, ok := s.results[taskID]
	return result, ok
}

func (s *ResultStorage) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		s.mu.Lock()
		for id, result := range s.results {
			if time.Since(result.CreatedAt) > s.maxAge {
				delete(s.results, id)
			}
		}
		s.mu.Unlock()
	}
}
