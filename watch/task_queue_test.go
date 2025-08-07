package watch

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestTaskQueue_NewTaskQueue(t *testing.T) {
	tests := []struct {
		name        string
		maxWorkers  int
		expectError bool
	}{
		{
			name:        "valid worker count",
			maxWorkers:  4,
			expectError: false,
		},
		{
			name:        "zero workers should default to 1",
			maxWorkers:  0,
			expectError: false,
		},
		{
			name:        "negative workers should error",
			maxWorkers:  -1,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queue, err := NewTaskQueue(tt.maxWorkers)
			
			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}
			
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			
			if queue == nil {
				t.Error("expected non-nil queue")
				return
			}
			
			expectedWorkers := tt.maxWorkers
			if expectedWorkers <= 0 {
				expectedWorkers = 1
			}
			
			if queue.maxWorkers != expectedWorkers {
				t.Errorf("expected %d workers, got %d", expectedWorkers, queue.maxWorkers)
			}
		})
	}
}

func TestTaskQueue_AddTask(t *testing.T) {
	queue, err := NewTaskQueue(2)
	if err != nil {
		t.Fatalf("failed to create queue: %v", err)
	}
	defer queue.Stop()

	task := ConversionTask{
		InputPath:  "test.json",
		OutputPath: "test.md",
		Priority:   1,
		CreatedAt:  time.Now(),
		Retries:    0,
	}

	err = queue.AddTask(task)
	if err != nil {
		t.Errorf("unexpected error adding task: %v", err)
	}

	// Verify task was added
	if queue.PendingTasks() != 1 {
		t.Errorf("expected 1 pending task, got %d", queue.PendingTasks())
	}
}

func TestTaskQueue_PriorityOrdering(t *testing.T) {
	queue, err := NewTaskQueue(1)
	if err != nil {
		t.Fatalf("failed to create queue: %v", err)
	}
	defer queue.Stop()

	// Add tasks with different priorities (higher number = higher priority)
	tasks := []ConversionTask{
		{InputPath: "low.json", Priority: 1, CreatedAt: time.Now()},
		{InputPath: "high.json", Priority: 3, CreatedAt: time.Now()},
		{InputPath: "medium.json", Priority: 2, CreatedAt: time.Now()},
	}

	for _, task := range tasks {
		err := queue.AddTask(task)
		if err != nil {
			t.Errorf("failed to add task: %v", err)
		}
	}

	// Start processing and collect results
	var processedTasks []ConversionTask
	var mu sync.Mutex

	queue.SetProcessor(func(task ConversionTask) error {
		mu.Lock()
		processedTasks = append(processedTasks, task)
		mu.Unlock()
		return nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = queue.Start(ctx)
	if err != nil {
		t.Errorf("failed to start queue: %v", err)
	}

	// Wait for processing to complete
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if len(processedTasks) != 3 {
		t.Errorf("expected 3 processed tasks, got %d", len(processedTasks))
		return
	}

	// Verify priority ordering (highest priority first)
	expectedOrder := []string{"high.json", "medium.json", "low.json"}
	for i, expected := range expectedOrder {
		if processedTasks[i].InputPath != expected {
			t.Errorf("task %d: expected %s, got %s", i, expected, processedTasks[i].InputPath)
		}
	}
}

func TestTaskQueue_ConcurrentProcessing(t *testing.T) {
	queue, err := NewTaskQueue(3)
	if err != nil {
		t.Fatalf("failed to create queue: %v", err)
	}
	defer queue.Stop()

	// Track concurrent executions
	var activeCount int32
	var maxConcurrent int32
	var mu sync.Mutex

	queue.SetProcessor(func(task ConversionTask) error {
		mu.Lock()
		activeCount++
		if activeCount > maxConcurrent {
			maxConcurrent = activeCount
		}
		mu.Unlock()

		// Simulate work
		time.Sleep(50 * time.Millisecond)

		mu.Lock()
		activeCount--
		mu.Unlock()

		return nil
	})

	// Add multiple tasks
	for i := 0; i < 5; i++ {
		task := ConversionTask{
			InputPath:  "test.json",
			OutputPath: "test.md",
			Priority:   1,
			CreatedAt:  time.Now(),
		}
		err := queue.AddTask(task)
		if err != nil {
			t.Errorf("failed to add task %d: %v", i, err)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = queue.Start(ctx)
	if err != nil {
		t.Errorf("failed to start queue: %v", err)
	}

	// Wait for all tasks to complete
	time.Sleep(200 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if maxConcurrent != 3 {
		t.Errorf("expected max concurrent of 3, got %d", maxConcurrent)
	}
}

func TestTaskQueue_Stop(t *testing.T) {
	queue, err := NewTaskQueue(2)
	if err != nil {
		t.Fatalf("failed to create queue: %v", err)
	}

	// Add a task that takes some time
	task := ConversionTask{
		InputPath:  "test.json",
		OutputPath: "test.md",
		Priority:   1,
		CreatedAt:  time.Now(),
	}

	var processed bool
	var mu sync.Mutex
	
	queue.SetProcessor(func(task ConversionTask) error {
		time.Sleep(50 * time.Millisecond)
		mu.Lock()
		processed = true
		mu.Unlock()
		return nil
	})

	err = queue.AddTask(task)
	if err != nil {
		t.Errorf("failed to add task: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = queue.Start(ctx)
	if err != nil {
		t.Errorf("failed to start queue: %v", err)
	}

	// Wait a bit for task to start processing
	time.Sleep(25 * time.Millisecond)
	
	// Stop the queue
	queue.Stop()

	// Verify graceful shutdown - task should have been processed
	mu.Lock()
	wasProcessed := processed
	mu.Unlock()
	
	if !wasProcessed {
		t.Error("task should have been processed before shutdown")
	}
}