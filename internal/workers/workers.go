// Package workers runs periodic jobs and work that goes on after an answer.
package workers

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"
)

// taskTimeout limits work that goes on after an answer.
const taskTimeout = time.Minute

// Job is a task that repeats.
type Job struct {
	Name string
	// Delay is the pause before the first run.
	Delay    time.Duration
	Interval time.Duration
	Run      func(ctx context.Context) error
}

// Pool runs jobs until the context ends.
type Pool struct {
	logger *zap.Logger
	jobs   []Job
	group  sync.WaitGroup
	// background ends when the service stops.
	background context.Context
}

// New creates an empty pool.
func New(logger *zap.Logger) *Pool {
	return &Pool{logger: logger, background: context.Background()}
}

// Add registers a job. Call it before Start.
func (p *Pool) Add(job Job) {
	p.jobs = append(p.jobs, job)
}

// Start runs every job in its own goroutine. A failed or panicked run waits for the next turn.
func (p *Pool) Start(ctx context.Context) {
	p.background = ctx

	for _, job := range p.jobs {
		p.group.Go(func() {
			timer := time.NewTimer(job.Delay)
			defer timer.Stop()

			for {
				select {
				case <-ctx.Done():
					return
				case <-timer.C:
				}

				p.run(ctx, job)
				timer.Reset(job.Interval)
			}
		})
	}
}

// Do runs a task once in the background. The request that started it may end earlier. A failure goes to the log.
func (p *Pool) Do(ctx context.Context, name string, task func(ctx context.Context) error) {
	p.group.Go(func() {
		background, cancel := context.WithTimeout(context.WithoutCancel(ctx), taskTimeout)
		defer cancel()

		p.run(background, Job{Name: name, Run: task})
	})
}

// Hold makes the shutdown wait until the returned function is called. It is for a request that must come to its end,
// even when the server has closed its connection. Call it before the work starts.
func (p *Pool) Hold() func() {
	p.group.Add(1)

	return sync.OnceFunc(p.group.Done)
}

// Detach returns a context for work that must finish even when its request is gone. It ends when the service stops.
func (p *Pool) Detach(ctx context.Context) (context.Context, context.CancelFunc) {
	detached, cancel := context.WithCancel(context.WithoutCancel(ctx))
	release := context.AfterFunc(p.background, cancel)

	return detached, func() {
		release()
		cancel()
	}
}

// Wait returns when all jobs and tasks have stopped.
func (p *Pool) Wait() {
	p.group.Wait()
}

func (p *Pool) run(ctx context.Context, job Job) {
	defer func() {
		if reason := recover(); reason != nil {
			p.logger.Error("A job panicked", zap.String("job", job.Name), zap.Any("reason", reason))
		}
	}()

	if err := job.Run(ctx); err != nil && ctx.Err() == nil {
		p.logger.Warn("A job failed", zap.String("job", job.Name), zap.Error(err))
	}
}
