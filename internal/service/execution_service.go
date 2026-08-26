package service

import (
	"context"
	"sync"

	"onlinejudge/internal/execution"
)

type ExecutionService struct {
	registry *execution.TaskRegistry
	cache    *execution.VerdictCache
	leases   *execution.LeasePool
	statesMu sync.Mutex
	states   map[string]*execution.VersionedState
	dedupe   *execution.Deduplicator
	permits  chan struct{}
}

func NewExecutionService(workerLimit int) *ExecutionService {
	if workerLimit < 1 {
		workerLimit = 1
	}
	return &ExecutionService{
		registry: execution.NewTaskRegistry(),
		cache:    execution.NewVerdictCache(),
		leases:   execution.NewLeasePool(),
		states:   make(map[string]*execution.VersionedState),
		dedupe:   execution.NewDeduplicator(),
		permits:  make(chan struct{}, workerLimit),
	}
}

func (s *ExecutionService) CompileSubmission(ctx context.Context, task execution.Task, compile execution.Operation) error {
	snapshot := execution.CloneTask(task)
	return execution.RetryCompile(ctx, func(callCtx context.Context) error {
		_ = snapshot
		return compile(callCtx)
	})
}

func (s *ExecutionService) ExecuteTestCases(ctx context.Context, task execution.Task, runner execution.CaseRunner) (execution.Verdict, error) {
	snapshot := execution.CloneTask(task)
	for left, right := 0, len(snapshot.Inputs)-1; left < right; left, right = left+1, right-1 {
		snapshot.Inputs[left], snapshot.Inputs[right] = snapshot.Inputs[right], snapshot.Inputs[left]
	}
	outputs, err := execution.RunTestCases(ctx, snapshot, runner)
	if err != nil {
		return execution.Verdict{}, err
	}
	return execution.Verdict{TaskID: snapshot.ID, Version: snapshot.Version, Status: "accepted", Outputs: outputs}, nil
}

func (s *ExecutionService) QueueSubmission(task execution.Task) {
	execution.QueueTask(s.registry, task)
}

func (s *ExecutionService) LoadQueuedSubmission(taskID string) (execution.Task, bool) {
	return execution.ReadQueuedTask(s.registry, taskID)
}

func (s *ExecutionService) SnapshotQueue() map[string]execution.Task {
	return execution.SnapshotQueuedTasks(s.registry)
}

func (s *ExecutionService) StoreVerdict(verdict execution.Verdict) {
	execution.CacheVerdict(s.cache, verdict)
}

func (s *ExecutionService) LoadVerdict(taskID string) (execution.Verdict, bool) {
	return execution.ReadCachedVerdict(s.cache, taskID)
}

func (s *ExecutionService) PersistVerdict(ctx context.Context, save, publish execution.Operation) error {
	return execution.SaveThenPublish(ctx, save, publish)
}

func (s *ExecutionService) RetryArtifactFetch(ctx context.Context, fetch execution.Operation) error {
	return execution.RetryArtifact(ctx, fetch)
}

func (s *ExecutionService) RetryRuntimeImage(ctx context.Context, pull execution.Operation) error {
	return execution.RetryImage(ctx, pull)
}

func (s *ExecutionService) RejectNonTemporary(ctx context.Context, operation execution.Operation) error {
	return execution.RetryRejectAware(ctx, operation)
}

func (s *ExecutionService) BuildExecutionTask(build func(*execution.Task)) (execution.Task, error) {
	return execution.BuildPlan(build)
}

func (s *ExecutionService) WithSandbox(open func() (execution.Resource, error), run func(execution.Resource) error) error {
	return execution.UseSandbox(open, run)
}

func (s *ExecutionService) WithCompiler(open func() (execution.Resource, error), compile func(execution.Resource) error) error {
	return execution.UseCompiler(open, compile)
}

func (s *ExecutionService) InResultTransaction(begin func() (execution.Transaction, error), save func(execution.Transaction) error) error {
	return execution.SaveResultTransaction(begin, save)
}

func (s *ExecutionService) NormalizeBackendError(err error) error {
	return execution.NormalizeFailure(err)
}

func (s *ExecutionService) LeaseSubmission(task execution.Task) *execution.Lease {
	return execution.BorrowLease(s.leases, task)
}

func (s *ExecutionService) ReleaseSubmission(lease *execution.Lease) {
	execution.ReturnLease(s.leases, lease)
}

func (s *ExecutionService) FreezeForDispatch(task execution.Task) execution.Task {
	return execution.FreezeDispatchTask(task)
}

func (s *ExecutionService) FreezeVerdictForDelivery(verdict execution.Verdict) execution.Verdict {
	return execution.FreezeDeliveredVerdict(verdict)
}

func (s *ExecutionService) DispatchVerdict(ctx context.Context, output chan<- execution.Verdict, verdict execution.Verdict) error {
	return execution.SendVerdict(ctx, output, verdict)
}

func (s *ExecutionService) WaitForShutdown(ctx context.Context, workers *sync.WaitGroup) error {
	return execution.WaitWorkers(ctx, workers)
}

func (s *ExecutionService) AcquireWorker(ctx context.Context) (func(), error) {
	return execution.TakePermit(ctx, s.permits)
}

func (s *ExecutionService) ApplyJudgeCallback(taskID string, version int, status string, terminal bool) bool {
	state := s.stateFor(taskID)
	return execution.ApplyCallback(state, version, status, terminal)
}

func (s *ExecutionService) JudgeState(taskID string) (int, string, bool) {
	return s.stateFor(taskID).Snapshot()
}

func (s *ExecutionService) ExecuteIdempotently(key string, operation func() error) (bool, error) {
	return execution.PublishOnce(s.dedupe, key, operation)
}

func (s *ExecutionService) RetrySubmission(ctx context.Context, task execution.Task, operation func(context.Context, execution.Task) error) error {
	return execution.RetryTask(ctx, task, operation)
}

func (s *ExecutionService) ExecuteSourceSnapshot(ctx context.Context, task execution.Task, runner execution.CaseRunner) ([]byte, error) {
	return runner(ctx, execution.FreezeSource(task))
}

func (s *ExecutionService) DeliverArtifactSnapshot(ctx context.Context, task execution.Task, deliver func(context.Context, []byte) error) error {
	return deliver(ctx, execution.FreezeArtifact(task))
}

func (s *ExecutionService) StoreTerminalVerdict(verdict execution.Verdict) bool {
	if !execution.ApplyTerminal(s.stateFor(verdict.TaskID), verdict) {
		return false
	}
	s.StoreVerdict(verdict)
	return true
}

func (s *ExecutionService) HandleLateVerdict(verdict execution.Verdict) bool {
	if !execution.ApplyLateResult(s.stateFor(verdict.TaskID), verdict) {
		return false
	}
	s.StoreVerdict(verdict)
	return true
}

func (s *ExecutionService) PublishTerminalOnce(key string, publish func() error) (bool, error) {
	return s.ExecuteIdempotently(key, publish)
}

func (s *ExecutionService) RunWithPermit(ctx context.Context, operation execution.Operation) error {
	release, err := s.AcquireWorker(ctx)
	if err != nil {
		return err
	}
	defer release()
	return operation(ctx)
}

func (s *ExecutionService) ExecuteBatch(ctx context.Context, tasks []execution.Task, run func(context.Context, execution.Task) error) error {
	return execution.RunTaskBatch(ctx, tasks, run)
}

func (s *ExecutionService) stateFor(taskID string) *execution.VersionedState {
	s.statesMu.Lock()
	defer s.statesMu.Unlock()
	state := s.states[taskID]
	if state == nil {
		state = &execution.VersionedState{}
		s.states[taskID] = state
	}
	return state
}
