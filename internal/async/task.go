package async

import "time"

// Callback represents a background task to run.
type Callback func()

// Task orchestrates a recurring callback execution within an independent
// goroutine.
type Task struct {
	interval time.Duration
	stop     chan struct{}
}

// NewTask returns a new Task configured to execute periodically at the
// specified interval.
func NewTask(interval time.Duration) *Task {
	return &Task{
		interval: interval,
		stop:     make(chan struct{}),
	}
}

// Run initiates a goroutine to execute the provided callback at
// the specified interval.
func (t *Task) Run(callback Callback) {
	go func() {
		ticker := time.NewTicker(t.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				callback()
			case <-t.stop:
				return
			}
		}
	}()
}

// Stop signals the termination of the worker goroutine by closing the
// stop channel.
func (t *Task) Stop() {
	close(t.stop)
}
