package engine

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
)

type TaskID uint64

type TaskState string

const (
	TaskRunning                TaskState = "running"
	TaskWaitingForDependencies TaskState = "waiting-for-dependencies"
	TaskWaitingForInput        TaskState = "waiting-for-input"
	TaskCancelling             TaskState = "cancelling"
	TaskCommitting             TaskState = "committing"
	TaskSucceeded              TaskState = "succeeded"
	TaskFailed                 TaskState = "failed"
	TaskCancelled              TaskState = "cancelled"
	TaskBlocked                TaskState = "blocked"
)

func (s TaskState) Done() bool {
	switch s {
	case TaskSucceeded, TaskFailed, TaskCancelled, TaskBlocked:
		return true
	default:
		return false
	}
}

// TaskSnapshot is a copy of the task's latest state. Dependencies records the
// work this task required, including dependencies that have already finished.
type TaskSnapshot struct {
	ID           TaskID
	Name         string
	State        TaskState
	Stage        string
	Revision     uint64
	Dependencies []TaskID
	WaitingOn    TaskID
	InputID      InputRequestID
	BlockedBy    TaskID
	Problem      string
}

type TaskHandle struct {
	scheduler *scheduler
	task      *task
}

func (h TaskHandle) Snapshot() TaskSnapshot {
	h.scheduler.mu.Lock()
	defer h.scheduler.mu.Unlock()
	return h.task.snapshot()
}

// Wait waits for the task and its cleanup. The context only cancels the wait.
func (h TaskHandle) Wait(ctx context.Context) error {
	select {
	case <-h.task.done:
		return h.task.err
	case <-ctx.Done():
		select {
		case <-h.task.done:
			return h.task.err
		default:
			return ctx.Err()
		}
	}
}

func taskResult[T any](h TaskHandle) (T, bool) {
	var zero T
	select {
	case <-h.task.done:
		if h.task.err == nil {
			result, ok := h.task.result.(T)
			return result, ok
		}
	default:
	}
	return zero, false
}

// Cancel requests cooperative cancellation and reports whether it was accepted.
func (h TaskHandle) Cancel() bool {
	h.scheduler.mu.Lock()
	defer h.scheduler.mu.Unlock()
	if h.task.caller != nil && h.task.caller.Err() != nil {
		return h.scheduler.cancel(h.task, h.task.caller.Err())
	}
	return h.scheduler.cancel(h.task, context.Canceled)
}

type taskSpec struct {
	name string
	key  string
	work func(taskRun) (any, error)
}

type task struct {
	TaskSnapshot
	key        string
	ctx        context.Context
	cancel     context.CancelCauseFunc
	caller     context.Context
	done       chan struct{}
	result     any
	err        error
	waiting    *task
	dependents int
	input      *pendingInput
}

func (t *task) snapshot() TaskSnapshot {
	snapshot := t.TaskSnapshot
	snapshot.Dependencies = slices.Clone(snapshot.Dependencies)
	return snapshot
}

type scheduler struct {
	mu            sync.Mutex
	workers       sync.WaitGroup
	closed        bool
	tasks         []*task
	shared        map[string]*task
	subscriptions map[*Subscription]struct{}
}

var errEngineClosed = errors.New("engine is closed")

func (s *scheduler) start(ctx context.Context, spec taskSpec) (TaskHandle, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return TaskHandle{}, errEngineClosed
	}
	if err := ctx.Err(); err != nil {
		return TaskHandle{}, err
	}
	return TaskHandle{s, s.add(ctx, ctx, spec)}, nil
}

// add runs with the scheduler locked. A dependency has its own lifetime, even
// when the context of the caller that first requested it is cancelled.
func (s *scheduler) add(values, caller context.Context, spec taskSpec) *task {
	ctx, cancel := context.WithCancelCause(context.WithoutCancel(values))
	t := &task{
		TaskSnapshot: TaskSnapshot{ID: TaskID(len(s.tasks) + 1), Name: spec.name, State: TaskRunning},
		key:          spec.key,
		ctx:          ctx,
		cancel:       cancel,
		caller:       caller,
		done:         make(chan struct{}),
	}
	s.tasks = append(s.tasks, t)
	if spec.key != "" {
		if s.shared == nil {
			s.shared = make(map[string]*task)
		}
		s.shared[spec.key] = t
	}
	s.publish(t, TaskAdded)
	var stop func() bool
	if caller != nil {
		stop = context.AfterFunc(caller, func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.cancel(t, caller.Err())
		})
	}
	s.workers.Go(func() {
		if stop != nil {
			defer stop()
		}
		var result any
		err := context.Cause(ctx)
		if err == nil {
			result, err = spec.work(taskRun{s, t, ctx})
		}
		s.finish(t, result, err)
	})
	return t
}

func (s *scheduler) finish(t *task, result any, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t.caller != nil && t.caller.Err() != nil {
		s.cancel(t, t.caller.Err())
	}
	var failure *dependencyFailure
	switch {
	case t.State == TaskCancelling:
		t.State = TaskCancelled
		err = context.Cause(t.ctx)
		result = nil
	case errors.As(err, &failure):
		t.State, t.BlockedBy = TaskBlocked, failure.id
	case err != nil:
		t.State = TaskFailed
	default:
		t.State = TaskSucceeded
	}
	if err != nil {
		t.Problem = err.Error()
	}
	t.result, t.err = result, err
	t.cancel(nil)
	s.unshare(t)
	s.publish(t, TaskChanged)
	close(t.done)
}

func (s *scheduler) cancel(t *task, reason error) bool {
	if t.State.Done() || t.State == TaskCancelling || t.State == TaskCommitting {
		return false
	}
	t.State = TaskCancelling
	t.clearInput()
	t.cancel(reason)
	s.unshare(t)
	s.publish(t, TaskChanged)
	return true
}

func (s *scheduler) unshare(t *task) {
	if s.shared[t.key] == t {
		delete(s.shared, t.key)
	}
}

func (s *scheduler) close() {
	s.mu.Lock()
	s.closed = true
	for _, t := range s.tasks {
		s.cancel(t, context.Canceled)
	}
	s.mu.Unlock()
	s.workers.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	for subscription := range s.subscriptions {
		subscription.close()
	}
}

type taskRun struct {
	scheduler *scheduler
	task      *task
	ctx       context.Context
}

func (r taskRun) report(stage string) {
	s := r.scheduler
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.task.Stage != stage {
		r.task.Stage = stage
		s.publish(r.task, TaskChanged)
	}
}

func (r taskRun) commit(write func() error) error {
	s := r.scheduler
	s.mu.Lock()
	if err := r.cancellation(); err != nil {
		s.mu.Unlock()
		return err
	}
	r.task.State = TaskCommitting
	s.publish(r.task, TaskChanged)
	s.mu.Unlock()
	return write()
}

func (r taskRun) cancellation() error {
	if r.task.caller != nil && r.task.caller.Err() != nil {
		r.scheduler.cancel(r.task, r.task.caller.Err())
	}
	return context.Cause(r.ctx)
}

type dependencyFailure struct {
	id  TaskID
	err error
}

func (e *dependencyFailure) Error() string { return e.err.Error() }
func (e *dependencyFailure) Unwrap() error { return e.err }

func require[T any](r taskRun, name, key string, work func(taskRun) (T, error)) (T, error) {
	result, err := r.require(taskSpec{name, key, func(run taskRun) (any, error) { return work(run) }})
	if err != nil {
		var zero T
		return zero, err
	}
	value, ok := result.(T)
	if !ok {
		return value, fmt.Errorf("unexpected result for task %q", name)
	}
	return value, nil
}

func (r taskRun) require(spec taskSpec) (any, error) {
	s := r.scheduler
	dependency, err := r.attach(spec)
	if err != nil {
		return nil, err
	}
	select {
	case <-dependency.done:
	case <-r.ctx.Done():
	}

	s.mu.Lock()
	dependency.dependents--
	lastDependent := dependency.dependents == 0
	r.task.waiting, r.task.WaitingOn = nil, 0
	if err := r.cancellation(); err != nil {
		if lastDependent {
			s.cancel(dependency, context.Canceled)
			dependency.result = nil
		}
		s.publish(r.task, TaskChanged)
		s.mu.Unlock()
		if lastDependent {
			<-dependency.done
		}
		return nil, err
	}
	result, dependencyErr := dependency.result, dependency.err
	if lastDependent {
		dependency.result = nil
	}
	r.task.State = TaskRunning
	s.publish(r.task, TaskChanged)
	s.mu.Unlock()
	if dependencyErr != nil {
		return nil, &dependencyFailure{dependency.ID, dependencyErr}
	}
	return result, nil
}

func (r taskRun) attach(spec taskSpec) (*task, error) {
	s := r.scheduler
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := r.cancellation(); err != nil {
		return nil, err
	}
	if s.closed {
		return nil, errEngineClosed
	}
	dependency := s.shared[spec.key]
	for next := dependency; next != nil; next = next.waiting {
		if next == r.task {
			return nil, fmt.Errorf("dependency cycle between tasks %q and %q", r.task.Name, spec.name)
		}
	}
	if dependency == nil {
		dependency = s.add(r.ctx, nil, spec)
	}
	dependency.dependents++
	r.task.waiting, r.task.WaitingOn = dependency, dependency.ID
	r.task.Dependencies = append(r.task.Dependencies, dependency.ID)
	r.task.State = TaskWaitingForDependencies
	s.publish(r.task, TaskChanged)
	return dependency, nil
}
