package execution

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type Task struct {
	ID       string
	Attempt  int
	Version  int
	Source   []byte
	Inputs   [][]byte
	Labels   map[string]string
	Identity string
}

type Verdict struct {
	TaskID  string
	Version int
	Status  string
	Outputs [][]byte
	Message string
}

type Operation func(context.Context) error
type CaseRunner func(context.Context, []byte) ([]byte, error)
type Classifier func(error) bool

type Resource interface {
	Close() error
}

type Transaction interface {
	Commit() error
	Rollback() error
}

type TemporaryError struct {
	Kind       string
	RetryAfter int
	Err        error
}

func (e *TemporaryError) Error() string {
	if e == nil || e.Err == nil {
		return "temporary execution failure"
	}
	return e.Err.Error()
}

func (e *TemporaryError) Unwrap() error { return e.Err }

func IsTemporary(err error) bool {
	var target *TemporaryError
	return errors.As(err, &target)
}

func CloneBytes(src []byte) []byte {
	return append([]byte(nil), src...)
}

func CloneMatrix(src [][]byte) [][]byte {
	out := make([][]byte, len(src))
	for i := range src {
		out[i] = CloneBytes(src[i])
	}
	return out
}

func CloneTask(task Task) Task {
	task.Source = CloneBytes(task.Source)
	task.Inputs = CloneMatrix(task.Inputs)
	labels := make(map[string]string, len(task.Labels))
	for key, value := range task.Labels {
		labels[key] = value
	}
	task.Labels = labels
	return task
}

func CloneVerdict(verdict Verdict) Verdict {
	verdict.Outputs = CloneMatrix(verdict.Outputs)
	return verdict
}

type VerdictCache struct {
	mu      sync.RWMutex
	entries map[string]Verdict
}

func NewVerdictCache() *VerdictCache {
	return &VerdictCache{entries: make(map[string]Verdict)}
}

func (c *VerdictCache) Store(verdict Verdict) {
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.entries[verdict.TaskID]
	if ok && current.Version > verdict.Version {
		return
	}
	c.entries[verdict.TaskID] = CloneVerdict(verdict)
}

func (c *VerdictCache) Load(taskID string) (Verdict, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	verdict, ok := c.entries[taskID]
	return CloneVerdict(verdict), ok
}

type TaskRegistry struct {
	mu      sync.RWMutex
	entries map[string]Task
}

func NewTaskRegistry() *TaskRegistry {
	return &TaskRegistry{entries: make(map[string]Task)}
}

func (r *TaskRegistry) Put(task Task) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries[task.ID] = CloneTask(task)
}

func (r *TaskRegistry) Get(taskID string) (Task, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	task, ok := r.entries[taskID]
	return CloneTask(task), ok
}

func (r *TaskRegistry) Snapshot() map[string]Task {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]Task, len(r.entries))
	for key, task := range r.entries {
		out[key] = CloneTask(task)
	}
	return out
}

func JoinPrimary(primary, cleanup error) error {
	switch {
	case primary == nil:
		return cleanup
	case cleanup == nil:
		return primary
	default:
		return fmt.Errorf("%w; cleanup: %v", primary, cleanup)
	}
}
