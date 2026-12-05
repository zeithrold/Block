package engine

import (
	"cmp"
	"context"
	"io"
	"slices"
)

type TaskEventKind string

const (
	TaskAdded   TaskEventKind = "task-added"
	TaskChanged TaskEventKind = "task-changed"
)

// TaskEvent signals that the latest snapshot is ready to read. Slow consumers
// may see several changes to the same task coalesced into a single event.
type TaskEvent struct {
	Kind     TaskEventKind
	ID       TaskID
	Revision uint64
}

type Subscription struct {
	scheduler *scheduler
	wake      chan struct{}
	pending   map[TaskID]TaskEvent
	closed    bool
}

// Next waits for the next batch of notifications. A closed subscription
// returns its remaining notifications, then io.EOF.
func (sub *Subscription) Next(ctx context.Context) ([]TaskEvent, error) {
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-sub.wake:
		}
		s := sub.scheduler
		s.mu.Lock()
		events := make([]TaskEvent, 0, len(sub.pending))
		for _, event := range sub.pending {
			events = append(events, event)
		}
		clear(sub.pending)
		closed := sub.closed
		s.mu.Unlock()
		if len(events) != 0 {
			slices.SortFunc(events, func(a, b TaskEvent) int { return cmp.Compare(a.ID, b.ID) })
			return events, nil
		}
		if closed {
			return nil, io.EOF
		}
	}
}

func (sub *Subscription) Close() {
	s := sub.scheduler
	s.mu.Lock()
	defer s.mu.Unlock()
	sub.close()
}

func (sub *Subscription) close() {
	if !sub.closed {
		sub.closed = true
		delete(sub.scheduler.subscriptions, sub)
		close(sub.wake)
	}
}

func (sub *Subscription) enqueue(event TaskEvent) {
	if sub.pending[event.ID].Kind == TaskAdded {
		event.Kind = TaskAdded
	}
	sub.pending[event.ID] = event
	select {
	case sub.wake <- struct{}{}:
	default:
	}
}

func (s *scheduler) publish(t *task, kind TaskEventKind) {
	t.Revision++
	event := TaskEvent{Kind: kind, ID: t.ID, Revision: t.Revision}
	for sub := range s.subscriptions {
		sub.enqueue(event)
	}
}

func (s *scheduler) subscribe() *Subscription {
	s.mu.Lock()
	defer s.mu.Unlock()
	sub := &Subscription{s, make(chan struct{}, 1), make(map[TaskID]TaskEvent), false}
	for _, t := range s.tasks {
		sub.enqueue(TaskEvent{Kind: TaskAdded, ID: t.ID, Revision: t.Revision})
	}
	if s.closed {
		sub.close()
		return sub
	}
	if s.subscriptions == nil {
		s.subscriptions = make(map[*Subscription]struct{})
	}
	s.subscriptions[sub] = struct{}{}
	return sub
}

func (s *scheduler) snapshot(id TaskID) (TaskSnapshot, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == 0 || id > TaskID(len(s.tasks)) {
		return TaskSnapshot{}, false
	}
	return s.tasks[id-1].snapshot(), true
}
