// Package worker runs submitted jobs in order on one goroutine.
//
// Worker.tla beside this file models New, Submit, Stop, take and loop, and
// checks that the Worker refines the interface in WorkerApi.tla. Change the
// spec in the same commit as any change to the lifecycle below.
package worker

import "sync"

// Job is one unit of work.
type Job func()

// phase is the Worker's lifecycle. It only moves forward: running, then
// draining once Stop is called, then stopped once the queue is empty.
type phase int

const (
	running phase = iota
	draining
	stopped
)

// Worker runs submitted jobs in order on one goroutine.
type Worker struct {
	mu    sync.Mutex
	phase phase
	queue []Job
	// wake has capacity one: one pending wake-up covers any number of
	// signals, because take drains the whole queue before waiting again.
	wake chan struct{}
	// done is closed when phase becomes stopped.
	done chan struct{}
}

// New starts a Worker.
func New() *Worker {
	w := &Worker{wake: make(chan struct{}, 1), done: make(chan struct{})}
	go w.loop()
	return w
}

// Submit queues j and reports whether it was accepted. An accepted job runs
// before Stop returns; Submit rejects once Stop has been called.
func (w *Worker) Submit(j Job) bool {
	w.mu.Lock()
	if w.phase != running {
		w.mu.Unlock()
		return false
	}
	w.queue = append(w.queue, j)
	w.mu.Unlock()
	w.signal()
	return true
}

// Stop rejects further jobs, waits until every accepted job has run, and
// returns. It may be called more than once.
func (w *Worker) Stop() {
	w.mu.Lock()
	if w.phase == running {
		w.phase = draining
	}
	w.mu.Unlock()
	w.signal()
	<-w.done
}

// signal wakes the loop if it is waiting, without blocking.
func (w *Worker) signal() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// take pops the next job, or moves draining to stopped when the queue is
// empty, and returns the phase it saw. Both decisions share one lock section:
// were they split, a Submit between the empty check and the stop would be
// accepted and never run.
func (w *Worker) take() (Job, phase) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.queue) != 0 {
		j := w.queue[0]
		w.queue = w.queue[1:]
		return j, w.phase
	}
	if w.phase == draining {
		w.phase = stopped
	}
	return nil, w.phase
}

// loop runs jobs until Stop has drained the queue.
func (w *Worker) loop() {
	for {
		j, p := w.take()
		switch {
		case j != nil:
			j()
		case p == stopped:
			close(w.done)
			return
		default:
			<-w.wake
		}
	}
}
