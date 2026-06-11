package sync

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// State represents sync state
type State string

const (
	StatePending  State = "pending"
	StateRunning  State = "running"
	StatePaused   State = "paused"
	StateComplete State = "complete"
	StateError    State = "error"
)

// TaskType represents sync task type
type TaskType string

const (
	TaskIdentity      TaskType = "identity"
	TaskLoadProfile   TaskType = "load_profile"
	TaskDailyFreeze   TaskType = "daily_freeze"
	TaskMonthlyFreeze TaskType = "monthly_freeze"
	TaskDemand        TaskType = "demand"
	TaskEvents        TaskType = "events"
)

// Checkpoint represents a sync checkpoint for resumption
type Checkpoint struct {
	MeterAddress string
	TaskType     TaskType
	State        State
	LastSeq      int
	LastTime     time.Time
	RecordsRead  int
	ErrorMsg     string
	UpdatedAt    time.Time
}

// CheckpointStore defines the interface for checkpoint persistence
type CheckpointStore interface {
	Load(ctx context.Context, addr string, taskType string) (*Checkpoint, error)
	Save(ctx context.Context, cp *Checkpoint) error
	Delete(ctx context.Context, addr string, taskType string) error
}

// MemoryCheckpointStore implements CheckpointStore in memory
type MemoryCheckpointStore struct {
	mu          sync.Mutex
	checkpoints map[string]*Checkpoint
}

// NewMemoryCheckpointStore creates a new in-memory checkpoint store
func NewMemoryCheckpointStore() *MemoryCheckpointStore {
	return &MemoryCheckpointStore{
		checkpoints: make(map[string]*Checkpoint),
	}
}

func (s *MemoryCheckpointStore) key(addr string, taskType string) string {
	return fmt.Sprintf("%s:%s", addr, taskType)
}

// Load retrieves a checkpoint by address and task type
func (s *MemoryCheckpointStore) Load(ctx context.Context, addr string, taskType string) (*Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cp, ok := s.checkpoints[s.key(addr, taskType)]
	if !ok {
		return nil, nil
	}

	result := *cp
	return &result, nil
}

// Save stores a checkpoint
func (s *MemoryCheckpointStore) Save(ctx context.Context, cp *Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	saved := *cp
	saved.UpdatedAt = time.Now()
	s.checkpoints[s.key(cp.MeterAddress, string(cp.TaskType))] = &saved

	return nil
}

// Delete removes a checkpoint by address and task type
func (s *MemoryCheckpointStore) Delete(ctx context.Context, addr string, taskType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.checkpoints, s.key(addr, taskType))
	return nil
}
