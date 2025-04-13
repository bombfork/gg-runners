package jobs

import (
	"log"
	"sync"

	"github.com/bombfork/gg-runners/internal/metrics"
)

type jobQueue struct {
	jobs []Job
	mu   sync.Mutex
}

var instance *jobQueue

var once sync.Once

func Len() int {
	q := getInstance()
	return q.len()
}

func Enqueue(j Job) {
	q := getInstance()
	q.enqueue(j)
	log.Printf("Enqueued job : %v", j)
}

func Dequeue() (Job, bool) {
	q := getInstance()
	j, ok := q.dequeue()
	if ok {
		log.Printf("Dequeued job : %v %v", ok, j)
	}
	return j, ok
}

func getInstance() *jobQueue {
	once.Do(func() {
		instance = &jobQueue{
			jobs: make([]Job, 0),
		}
	})
	return instance
}

func (q *jobQueue) enqueue(j Job) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs = append(q.jobs, j)
	metrics.JobsQueuedGauge.Inc()
}

func (q *jobQueue) dequeue() (Job, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.jobs) == 0 {
		return Job{}, false
	}
	j := q.jobs[0]
	q.jobs = q.jobs[1:]
	metrics.JobsQueuedGauge.Dec()
	return j, true
}

func (q *jobQueue) len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.jobs)
}
