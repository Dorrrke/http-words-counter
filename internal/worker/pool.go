package worker

import (
	"context"
	"log"
	"sync"
)

type Job func()

type Pool struct {
	workers int
	jobs    chan Job
	wg      sync.WaitGroup
}

func NewPool(workers int) *Pool {
	return &Pool{
		workers: workers,
		jobs:    make(chan Job),
	}
}

func (p *Pool) Start(ctx context.Context) {
	for range p.workers {
		go func() {
			for {
				select {
				case <-ctx.Done():
					log.Println("Worker pool stopped")
					return
				case job, ok := <-p.jobs:
					if !ok {
						return
					}
					job()
					p.wg.Done()
				}
			}
		}()
	}
}

func (p *Pool) Submit(job Job) {
	p.wg.Add(1)
	p.jobs <- job
}

func (p *Pool) Wait() {
	p.wg.Wait()
	close(p.jobs)
}
