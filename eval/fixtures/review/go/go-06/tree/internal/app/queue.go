// Package app holds the queue and the use cases that work through it.
package app

import (
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"example.com/switchyard/internal/domain"
)

// Queue keeps the jobs of one state file. It is safe for concurrent use.
type Queue struct {
	now func() time.Time

	mu     sync.Mutex
	nextID int
	jobs   map[int]domain.Job
}

// NewQueue rebuilds a queue from a snapshot. The zero snapshot is an empty queue.
func NewQueue(now func() time.Time, snap domain.Snapshot) (*Queue, error) {
	q := &Queue{now: now, nextID: max(snap.NextID, 1), jobs: make(map[int]domain.Job, len(snap.Jobs))}
	for _, job := range snap.Jobs {
		if !job.State.Known() {
			return nil, fmt.Errorf("job %d has the unknown state %q", job.ID, job.State)
		}
		if _, dup := q.jobs[job.ID]; dup {
			return nil, fmt.Errorf("job %d is in the snapshot twice", job.ID)
		}
		q.jobs[job.ID] = job
		q.nextID = max(q.nextID, job.ID+1)
	}
	return q, nil
}

func (q *Queue) Add(source, target string) (domain.Job, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	job, err := domain.NewJob(q.nextID, source, target, q.now())
	if err != nil {
		return domain.Job{}, err
	}
	q.jobs[job.ID] = job
	q.nextID++
	return job, nil
}

// Record stores the outcome of trying a waiting job. A nil cause means that the
// conversion worked; otherwise the job stays waiting and keeps the reason.
func (q *Queue) Record(id int, cause error) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	job, ok := q.jobs[id]
	if !ok {
		return fmt.Errorf("%w: %d", domain.ErrUnknownJob, id)
	}
	if job.State != domain.Waiting {
		return fmt.Errorf("%w: %d is %s", domain.ErrNotWaiting, id, job.State)
	}
	if cause != nil {
		job.LastError = cause.Error()
	} else {
		job.State = domain.Done
		job.LastError = ""
		job.FinishedAt = q.now()
	}
	q.jobs[id] = job
	return nil
}

// Counts returns the number of jobs in each state.
func (q *Queue) Counts() map[domain.State]int {
	q.mu.Lock()
	defer q.mu.Unlock()

	counts := make(map[domain.State]int)
	for _, job := range q.jobs {
		counts[job.State]++
	}
	return counts
}

// Snapshot returns a copy of the queue, oldest job first.
func (q *Queue) Snapshot() domain.Snapshot {
	q.mu.Lock()
	defer q.mu.Unlock()

	return domain.Snapshot{
		NextID: q.nextID,
		Jobs:   slices.SortedFunc(maps.Values(q.jobs), domain.CompareAge),
	}
}
