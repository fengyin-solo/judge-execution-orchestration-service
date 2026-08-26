package execution

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

func Retry(ctx context.Context, attempts int, classifier Classifier, operation Operation) error {
	if attempts < 1 {
		attempts = 1
	}
	var last error
	for attempt := 0; attempt < attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = operation(ctx)
		if last == nil || classifier == nil || !classifier(last) {
			return last
		}
	}
	return last
}

func RunCases(ctx context.Context, inputs [][]byte, runner CaseRunner) ([][]byte, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type outcome struct {
		index  int
		output []byte
		err    error
	}
	results := make(chan outcome, len(inputs))
	var wg sync.WaitGroup
	wg.Add(len(inputs))
	for index, input := range CloneMatrix(inputs) {
		index, input := index, input
		go func() {
			defer wg.Done()
			output, err := runner(ctx, input)
			select {
			case results <- outcome{index: index, output: CloneBytes(output), err: err}:
			case <-ctx.Done():
			}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	// Pre-size by input index so results land in their original positions
	// regardless of completion order. Goroutines finish out of order, but
	// each carries its index; writing to that slot preserves input order.
	outputs := make([][]byte, len(inputs))
	for result := range results {
		if result.err != nil {
			cancel()
			return nil, result.err
		}
		outputs[result.index] = result.output
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return outputs, nil
}

func WithResource(open func() (Resource, error), use func(Resource) error) (err error) {
	resource, err := open()
	if err != nil {
		return err
	}
	defer func() { err = JoinPrimary(err, resource.Close()) }()
	return use(resource)
}

func InTransaction(begin func() (Transaction, error), operation func(Transaction) error) (err error) {
	tx, err := begin()
	if err != nil {
		return err
	}
	if err = operation(tx); err != nil {
		return JoinPrimary(err, tx.Rollback())
	}
	return tx.Commit()
}

func CommitThenPublish(save Operation, publish Operation) error {
	if err := save(context.Background()); err != nil {
		return err
	}
	return publish(context.Background())
}

func CommitThenPublishContext(ctx context.Context, save Operation, publish Operation) error {
	if err := save(ctx); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return publish(ctx)
}

func RecoverBuild(build func(*Task)) (task Task, err error) {
	working := Task{}
	defer func() {
		if recovered := recover(); recovered != nil {
			task = Task{}
			err = fmt.Errorf("build execution task: %v", recovered)
		}
	}()
	build(&working)
	return CloneTask(working), nil
}

type Lease struct {
	TaskID   string
	Identity string
	Payload  []byte
	Labels   map[string]string
}

type LeasePool struct {
	pool sync.Pool
}

func NewLeasePool() *LeasePool {
	return &LeasePool{pool: sync.Pool{New: func() any { return &Lease{} }}}
}

func (p *LeasePool) Acquire(task Task) *Lease {
	lease := p.pool.Get().(*Lease)
	lease.TaskID = task.ID
	lease.Identity = task.Identity
	lease.Payload = CloneBytes(task.Source)
	lease.Labels = make(map[string]string, len(task.Labels))
	for key, value := range task.Labels {
		lease.Labels[key] = value
	}
	return lease
}

func (p *LeasePool) Release(lease *Lease) {
	lease.TaskID = ""
	lease.Identity = ""
	lease.Payload = nil
	clear(lease.Labels)
	lease.Labels = nil
	p.pool.Put(lease)
}

type VersionedState struct {
	mu       sync.Mutex
	version  int
	terminal bool
	status   string
}

func (s *VersionedState) Apply(version int, status string, terminal bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if version < s.version || s.terminal {
		return false
	}
	s.version = version
	s.status = status
	s.terminal = terminal
	return true
}

func (s *VersionedState) Snapshot() (int, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.version, s.status, s.terminal
}

type Deduplicator struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewDeduplicator() *Deduplicator {
	return &Deduplicator{seen: make(map[string]struct{})}
}

func (d *Deduplicator) Do(key string, operation func() error) (bool, error) {
	d.mu.Lock()
	if _, exists := d.seen[key]; exists {
		d.mu.Unlock()
		return false, nil
	}
	d.seen[key] = struct{}{}
	d.mu.Unlock()
	if err := operation(); err != nil {
		d.mu.Lock()
		delete(d.seen, key)
		d.mu.Unlock()
		return false, err
	}
	return true, nil
}

func Acquire(ctx context.Context, permits chan struct{}) (func(), error) {
	select {
	case permits <- struct{}{}:
		var once sync.Once
		return func() { once.Do(func() { <-permits }) }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func Send(ctx context.Context, output chan<- Verdict, verdict Verdict) error {
	select {
	case output <- CloneVerdict(verdict):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func Await(ctx context.Context, workers *sync.WaitGroup) error {
	done := make(chan struct{})
	go func() {
		workers.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func PreserveType(err error) error {
	if err == nil {
		return nil
	}
	var temporary *TemporaryError
	if errors.As(err, &temporary) {
		return &TemporaryError{Kind: temporary.Kind, RetryAfter: temporary.RetryAfter, Err: err}
	}
	return err
}
