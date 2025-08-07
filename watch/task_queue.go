package watch

import (
	"container/heap"
	"context"
	"errors"
	"sync"
	"time"
)

// TaskProcessor defines the function signature for processing conversion tasks
type TaskProcessor func(task ConversionTask) error

// TaskQueue manages a priority queue of conversion tasks with worker pool processing
type TaskQueue struct {
	tasks       *priorityQueue
	maxWorkers  int
	processor   TaskProcessor
	workers     []worker
	taskChan    chan ConversionTask
	stopChan    chan struct{}
	wg          sync.WaitGroup
	mu          sync.RWMutex
	stopped     bool
}

// worker represents a single worker goroutine
type worker struct {
	id       int
	taskChan <-chan ConversionTask
	stopChan <-chan struct{}
	wg       *sync.WaitGroup
}

// priorityQueue implements a priority queue for ConversionTask
type priorityQueue []*ConversionTask

func (pq priorityQueue) Len() int { return len(pq) }

func (pq priorityQueue) Less(i, j int) bool {
	// Higher priority value means higher priority
	if pq[i].Priority != pq[j].Priority {
		return pq[i].Priority > pq[j].Priority
	}
	// If priorities are equal, earlier created tasks have priority
	return pq[i].CreatedAt.Before(pq[j].CreatedAt)
}

func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *priorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*ConversionTask))
}

func (pq *priorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

// NewTaskQueue creates a new task queue with the specified number of workers
func NewTaskQueue(maxWorkers int) (*TaskQueue, error) {
	if maxWorkers < 0 {
		return nil, errors.New("maxWorkers cannot be negative")
	}
	
	if maxWorkers == 0 {
		maxWorkers = 1
	}

	pq := make(priorityQueue, 0)
	heap.Init(&pq)

	return &TaskQueue{
		tasks:      &pq,
		maxWorkers: maxWorkers,
		taskChan:   make(chan ConversionTask, maxWorkers*2), // Buffer for smooth operation
		stopChan:   make(chan struct{}),
	}, nil
}

// SetProcessor sets the function that will process each task
func (tq *TaskQueue) SetProcessor(processor TaskProcessor) {
	tq.mu.Lock()
	defer tq.mu.Unlock()
	tq.processor = processor
}

// AddTask adds a new conversion task to the queue
func (tq *TaskQueue) AddTask(task ConversionTask) error {
	tq.mu.Lock()
	defer tq.mu.Unlock()

	if tq.stopped {
		return errors.New("task queue is stopped")
	}

	// Set creation time if not set
	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now()
	}

	heap.Push(tq.tasks, &task)
	return nil
}

// PendingTasks returns the number of tasks waiting to be processed
func (tq *TaskQueue) PendingTasks() int {
	tq.mu.RLock()
	defer tq.mu.RUnlock()
	return tq.tasks.Len()
}

// Start begins processing tasks with the configured number of workers
func (tq *TaskQueue) Start(ctx context.Context) error {
	tq.mu.Lock()
	defer tq.mu.Unlock()

	if tq.stopped {
		return errors.New("task queue is stopped")
	}

	if tq.processor == nil {
		return errors.New("no processor function set")
	}

	// Start workers
	tq.workers = make([]worker, tq.maxWorkers)
	for i := 0; i < tq.maxWorkers; i++ {
		tq.workers[i] = worker{
			id:       i,
			taskChan: tq.taskChan,
			stopChan: tq.stopChan,
			wg:       &tq.wg,
		}
		tq.wg.Add(1)
		go tq.runWorker(tq.workers[i])
	}

	// Start task dispatcher
	go tq.dispatchTasks(ctx)

	return nil
}

// Stop gracefully shuts down the task queue
func (tq *TaskQueue) Stop() {
	tq.mu.Lock()
	defer tq.mu.Unlock()

	if tq.stopped {
		return
	}

	tq.stopped = true
	close(tq.stopChan)
	
	// Wait for all workers to finish
	tq.wg.Wait()
	
	// Close task channel
	close(tq.taskChan)
}

// dispatchTasks continuously dispatches tasks from the priority queue to workers
func (tq *TaskQueue) dispatchTasks(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Millisecond) // Check for new tasks frequently
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-tq.stopChan:
			return
		case <-ticker.C:
			tq.dispatchNextTask()
		}
	}
}

// dispatchNextTask dispatches the next highest priority task to a worker
func (tq *TaskQueue) dispatchNextTask() {
	tq.mu.Lock()
	defer tq.mu.Unlock()

	if tq.tasks.Len() == 0 {
		return
	}

	// Try to send task to worker (non-blocking)
	task := heap.Pop(tq.tasks).(*ConversionTask)
	
	select {
	case tq.taskChan <- *task:
		// Task dispatched successfully
	default:
		// All workers busy, put task back
		heap.Push(tq.tasks, task)
	}
}

// runWorker runs a single worker goroutine
func (tq *TaskQueue) runWorker(w worker) {
	defer w.wg.Done()

	for {
		select {
		case task := <-w.taskChan:
			// Process the task
			if err := tq.processor(task); err != nil {
				// In a production system, we might want to retry or log this error
				// For now, we'll just continue processing other tasks
				continue
			}
		case <-w.stopChan:
			return
		}
	}
}