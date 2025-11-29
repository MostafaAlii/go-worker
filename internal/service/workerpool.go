package service

import (
    "go-worker/internal/domain"
    "sync"
)

type Job struct {
    Type   string
    Path   string
    Params map[string]string
    Result chan domain.ProcessResult
    Err    chan error
}

type WorkerPool struct {
    jobs chan Job
    wg   sync.WaitGroup
}

func NewWorkerPool(concurrency int, factory *ProcessorFactoryImpl) *WorkerPool {
    wp := &WorkerPool{
        jobs: make(chan Job, 100),
    }
    for i := 0; i < concurrency; i++ {
        wp.wg.Add(1)
        go wp.worker(factory)
    }
    return wp
}

func (wp *WorkerPool) worker(factory *ProcessorFactoryImpl) {
    defer wp.wg.Done()
    for job := range wp.jobs {
        proc := factory.GetProcessor(job.Type)
        if proc == nil {
            job.Err <- ErrNoProcessor{Type: job.Type}
            continue
        }
        res, err := proc.Process(job.Path, job.Params)
        if err != nil {
            job.Err <- err
        } else {
            job.Result <- res
        }
    }
}

func (wp *WorkerPool) Submit(job Job) {
    wp.jobs <- job
}

func (wp *WorkerPool) Shutdown() {
    close(wp.jobs)
    wp.wg.Wait()
}

type ErrNoProcessor struct{ Type string }
func (e ErrNoProcessor) Error() string { return "no processor: " + e.Type }
