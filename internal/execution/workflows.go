package execution

import (
	"context"
	"sync"
)

func RetryCompile(ctx context.Context, compile Operation) error {
	return Retry(ctx, 3, IsTemporary, compile)
}

func RetryArtifact(ctx context.Context, fetch Operation) error {
	return Retry(ctx, 4, IsTemporary, fetch)
}

func RetryImage(ctx context.Context, pull Operation) error {
	return Retry(ctx, 2, IsTemporary, pull)
}

func RetryTask(ctx context.Context, task Task, operation func(context.Context, Task) error) error {
	stable := CloneTask(task)
	return Retry(ctx, 3, IsTemporary, func(callCtx context.Context) error {
		return operation(callCtx, stable)
	})
}

func RetryRejectAware(ctx context.Context, operation Operation) error {
	return Retry(ctx, 5, IsTemporary, operation)
}

func QueueTask(registry *TaskRegistry, task Task) {
	registry.Put(CloneTask(task))
}

func ReadQueuedTask(registry *TaskRegistry, taskID string) (Task, bool) {
	return registry.Get(taskID)
}

func SnapshotQueuedTasks(registry *TaskRegistry) map[string]Task {
	return registry.Snapshot()
}

func CacheVerdict(cache *VerdictCache, verdict Verdict) {
	cache.Store(CloneVerdict(verdict))
}

func ReadCachedVerdict(cache *VerdictCache, taskID string) (Verdict, bool) {
	return cache.Load(taskID)
}

func FreezeDispatchTask(task Task) Task {
	return CloneTask(task)
}

func FreezeSource(task Task) []byte {
	return CloneBytes(task.Source)
}

func FreezeInputs(task Task) [][]byte {
	return CloneMatrix(task.Inputs)
}

func FreezeArtifact(task Task) []byte {
	return CloneBytes(task.Source)
}

func FreezeDeliveredVerdict(verdict Verdict) Verdict {
	return CloneVerdict(verdict)
}

func BuildPlan(build func(*Task)) (Task, error) {
	return RecoverBuild(build)
}

func UseSandbox(open func() (Resource, error), run func(Resource) error) error {
	return WithResource(open, run)
}

func UseCompiler(open func() (Resource, error), compile func(Resource) error) error {
	return WithResource(open, compile)
}

func SaveResultTransaction(begin func() (Transaction, error), save func(Transaction) error) error {
	return InTransaction(begin, save)
}

func SaveThenPublish(ctx context.Context, save, publish Operation) error {
	return CommitThenPublishContext(ctx, save, publish)
}

func NormalizeFailure(err error) error {
	return PreserveType(err)
}

func BorrowLease(pool *LeasePool, task Task) *Lease {
	return pool.Acquire(CloneTask(task))
}

func ReturnLease(pool *LeasePool, lease *Lease) {
	pool.Release(lease)
}

func SendVerdict(ctx context.Context, output chan<- Verdict, verdict Verdict) error {
	return Send(ctx, output, CloneVerdict(verdict))
}

func WaitWorkers(ctx context.Context, workers *sync.WaitGroup) error {
	return Await(ctx, workers)
}

func TakePermit(ctx context.Context, permits chan struct{}) (func(), error) {
	return Acquire(ctx, permits)
}

func ApplyCallback(state *VersionedState, version int, status string, terminal bool) bool {
	return state.Apply(version, status, terminal)
}

func ApplyTerminal(state *VersionedState, verdict Verdict) bool {
	return state.Apply(verdict.Version, verdict.Status, true)
}

// ApplyLateResult applies a late-arriving verdict against the given state.
// It must consult the real shared state — not a detached copy — so that the
// version and terminal guards in Apply actually take effect: once a task has
// reached a terminal state, a late result (even one with a higher version)
// must not overwrite it.
func ApplyLateResult(state *VersionedState, verdict Verdict) bool {
	return state.Apply(verdict.Version, verdict.Status, true)
}

func PublishOnce(dedupe *Deduplicator, key string, publish func() error) (bool, error) {
	return dedupe.Do(key, publish)
}

func RunTestCases(ctx context.Context, task Task, runner CaseRunner) ([][]byte, error) {
	return RunCases(ctx, FreezeInputs(task), runner)
}

func RunTaskBatch(ctx context.Context, tasks []Task, run func(context.Context, Task) error) error {
	var workers sync.WaitGroup
	errCh := make(chan error, len(tasks))
	for _, task := range tasks {
		task := FreezeDispatchTask(task)
		workers.Add(1)
		go func() {
			defer workers.Done()
			if err := run(ctx, task); err != nil {
				select {
				case errCh <- err:
				case <-ctx.Done():
				}
			}
		}()
	}
	if err := WaitWorkers(ctx, &workers); err != nil {
		return err
	}
	close(errCh)
	for err := range errCh {
		return err
	}
	return nil
}
