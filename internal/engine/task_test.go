package engine

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func startTask(t *testing.T, s *scheduler, ctx context.Context, work func(taskRun) error) TaskHandle {
	t.Helper()
	h, err := s.start(ctx, taskSpec{name: "root", work: func(r taskRun) (any, error) { return nil, work(r) }})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestExpiredInputRequestStopsAcceptingReplies(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s scheduler
		defer s.close()
		root := startTask(t, &s, t.Context(), func(r taskRun) error {
			ctx, cancel := context.WithTimeout(r.ctx, time.Second)
			defer cancel()
			_, err := r.awaitInputUntil(ctx, "authorization")
			return err
		})
		synctest.Wait()
		id := root.Snapshot().InputID
		if id == 0 || root.Snapshot().State != TaskWaitingForInput {
			t.Fatal("the task did not publish its authorization request")
		}
		if err := root.Wait(t.Context()); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected the authorization deadline, got %v", err)
		}
		if root.Snapshot().InputID != 0 || !errors.Is(root.submitInput(id, struct{}{}), ErrInputNotPending) {
			t.Fatal("an expired authorization request still accepts replies")
		}
	})
}

func TestSharedDependencySurvivesOneCallerCancelling(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s scheduler
		defer s.close()
		sub := s.subscribe()
		defer sub.Close()
		gate := make(chan struct{})
		var runs atomic.Int32
		work := func(r taskRun) error {
			_, err := require(r, "base", "base/verified-digest", func(child taskRun) (string, error) {
				runs.Add(1)
				select {
				case <-gate:
					return "base.jar", nil
				case <-child.ctx.Done():
					return "", child.ctx.Err()
				}
			})
			return err
		}
		ctx, cancelCaller := context.WithCancel(t.Context())
		defer cancelCaller()
		first := startTask(t, &s, ctx, work)
		second := startTask(t, &s, t.Context(), work)
		synctest.Wait()
		a, b := first.Snapshot(), second.Snapshot()
		if a.WaitingOn == 0 || a.WaitingOn != b.WaitingOn || runs.Load() != 1 {
			t.Fatalf("expected one shared dependency: %+v, %+v, runs=%d", a, b, runs.Load())
		}
		a.Dependencies[0] = 0
		if got := first.Snapshot().Dependencies[0]; got != b.WaitingOn {
			t.Fatalf("snapshot changed the graph: %d", got)
		}
		events, err := sub.Next(t.Context())
		if err != nil || len(events) != 3 {
			t.Fatalf("expected root and dependency additions: %v, %v", events, err)
		}
		for _, event := range events {
			snapshot, ok := s.snapshot(event.ID)
			if !ok || event.Kind != TaskAdded || snapshot.Revision != event.Revision {
				t.Fatalf("event did not follow its snapshot write: %+v, %+v", event, snapshot)
			}
		}

		cancelCaller()
		if err := first.Wait(t.Context()); !errors.Is(err, context.Canceled) || first.Snapshot().State != TaskCancelled {
			t.Fatalf("first caller should cancel: %v, %+v", err, first.Snapshot())
		}
		child, _ := s.snapshot(b.WaitingOn)
		if child.State != TaskRunning || second.Snapshot().State != TaskWaitingForDependencies {
			t.Fatalf("remaining caller lost the shared task: %+v, %+v", child, second.Snapshot())
		}
		close(gate)
		if err := second.Wait(t.Context()); err != nil || second.Snapshot().State != TaskSucceeded {
			t.Fatalf("remaining caller should succeed: %v, %+v", err, second.Snapshot())
		}
		s.close()
		events, err = sub.Next(t.Context())
		if err != nil || len(events) != 3 {
			t.Fatalf("slow subscriber should receive final changes: %v, %v", events, err)
		}
		for _, event := range events {
			snapshot, _ := s.snapshot(event.ID)
			if event.Kind != TaskChanged || !snapshot.State.Done() || snapshot.Revision != event.Revision {
				t.Fatalf("event did not reflect final state: %+v, %+v", event, snapshot)
			}
		}
		if _, err := sub.Next(t.Context()); !errors.Is(err, io.EOF) {
			t.Fatalf("closed subscription should reach EOF: %v", err)
		}
	})
}

func TestCancellationWaitsForOrphanCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s scheduler
		defer s.close()
		cleanup := make(chan struct{})
		root := startTask(t, &s, t.Context(), func(r taskRun) error {
			_, err := require(r, "base", "base", func(child taskRun) (string, error) {
				<-child.ctx.Done()
				<-cleanup
				return "", child.ctx.Err()
			})
			return err
		})
		synctest.Wait()
		id := root.Snapshot().WaitingOn
		waitCtx, stopWait := context.WithCancel(t.Context())
		stopWait()
		if err := root.Wait(waitCtx); !errors.Is(err, context.Canceled) || root.Snapshot().State != TaskWaitingForDependencies {
			t.Errorf("cancelling a wait affected the task: %v, %+v", err, root.Snapshot())
		}
		if !root.Cancel() {
			t.Error("cancellation was rejected")
		}
		synctest.Wait()
		retry := startTask(t, &s, t.Context(), func(r taskRun) error {
			_, err := require(r, "base", "base", func(taskRun) (string, error) { return "retry", nil })
			return err
		})
		if err := retry.Wait(t.Context()); err != nil || retry.Snapshot().Dependencies[0] == id {
			t.Errorf("retry joined a cancelled dependency: %v, %+v", err, retry.Snapshot())
		}
		closed := make(chan struct{})
		go func() {
			s.close()
			close(closed)
		}()
		synctest.Wait()
		child, _ := s.snapshot(id)
		if child.State != TaskCancelling || root.Snapshot().State != TaskCancelling {
			t.Errorf("tasks should be cleaning up: %+v, %+v", child, root.Snapshot())
		}
		select {
		case <-closed:
			t.Error("scheduler closed before cleanup")
		default:
		}
		close(cleanup)
		<-closed
		if err := root.Wait(t.Context()); !errors.Is(err, context.Canceled) || root.Snapshot().State != TaskCancelled {
			t.Fatalf("expected terminal cancellation after cleanup: %v, %+v", err, root.Snapshot())
		}
		if _, err := s.start(t.Context(), taskSpec{}); !errors.Is(err, errEngineClosed) {
			t.Fatalf("closed scheduler accepted work: %v", err)
		}
	})
}

func TestDependencyFailure(t *testing.T) {
	var s scheduler
	defer s.close()
	ownFailure := errors.New("download failed")
	root := startTask(t, &s, t.Context(), func(r taskRun) error {
		_, err := require(r, "base", "base", func(taskRun) (string, error) { return "", ownFailure })
		return err
	})
	if err := root.Wait(t.Context()); !errors.Is(err, ownFailure) {
		t.Fatal(err)
	}
	blocked := root.Snapshot()
	if blocked.State != TaskBlocked || blocked.BlockedBy == 0 {
		t.Fatalf("expected blocked task: %+v", blocked)
	}
	failed, _ := s.snapshot(blocked.BlockedBy)
	if failed.State != TaskFailed || failed.Problem != ownFailure.Error() {
		t.Fatalf("expected failed dependency: %+v", failed)
	}
	retry := startTask(t, &s, t.Context(), func(r taskRun) error {
		_, err := require(r, "base", "base", func(taskRun) (string, error) { return "retry", nil })
		return err
	})
	if err := retry.Wait(t.Context()); err != nil || retry.Snapshot().Dependencies[0] == failed.ID {
		t.Fatalf("retry joined a failed dependency: %v, %+v", err, retry.Snapshot())
	}
}

func TestDependencyCycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s scheduler
		defer s.close()
		cyclic := startTask(t, &s, t.Context(), func(r taskRun) error {
			_, err := require(r, "A", "a", func(a taskRun) (string, error) {
				return require(a, "B", "b", func(b taskRun) (string, error) {
					return require(b, "A", "a", func(taskRun) (string, error) { return "", nil })
				})
			})
			return err
		})
		if err := cyclic.Wait(t.Context()); err == nil || !strings.Contains(err.Error(), "dependency cycle") || cyclic.Snapshot().State != TaskBlocked {
			t.Fatalf("expected dependency cycle: %v, %+v", err, cyclic.Snapshot())
		}
	})
}

func TestCancellationBeforeCommitPreventsPublish(t *testing.T) {
	var s scheduler
	defer s.close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	root := startTask(t, &s, ctx, func(r taskRun) error {
		cancel()
		return r.commit(func() error {
			t.Error("a cancelled task published a result")
			return nil
		})
	})
	if err := root.Wait(t.Context()); !errors.Is(err, context.Canceled) || root.Snapshot().State != TaskCancelled {
		t.Fatalf("expected cancellation before publication: %v, %+v", err, root.Snapshot())
	}
}

func TestCommitRejectsCancellationOnceStarted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s scheduler
		defer s.close()
		gate := make(chan struct{})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		root := startTask(t, &s, ctx, func(r taskRun) error {
			return r.commit(func() error {
				<-gate
				return r.ctx.Err()
			})
		})
		synctest.Wait()
		if root.Snapshot().State != TaskCommitting || root.Cancel() {
			t.Errorf("commit should reject cancellation: %+v", root.Snapshot())
		}
		cancel()
		close(gate)
		if err := root.Wait(t.Context()); err != nil || root.Snapshot().State != TaskSucceeded {
			t.Fatalf("commit did not succeed: %v, %+v", err, root.Snapshot())
		}
	})
}
