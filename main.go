package main

import (
	"fmt"
	"time"
	cmp "q/comparator"
	"q/queue"
)

// Job represents a unit of work with time and priority attributes.
type Job struct {
	cmp.TimeAware
	Id           string            `json:"id"`
	Type         string            `json:"type"`
	Payload      int               `json:"payload"`
	Priority     int               `json:"priority"`
	RetryCount   int               `json:"retry_count"`
	MaxRetries   int               `json:"max_retries"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	Status       string            `json:"status"`
	VisibilityAt time.Time         `json:"visibility_at"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	Index        int               `json:"-"` // internal use
}

// String provides a readable representation of a job.
func (j *Job) String() string {
	return fmt.Sprintf(
		"Job{Id:%s, Type:%s, Payload:%d, Priority:%d, RetryCount:%d, MaxRetries:%d, CreatedAt:%s, Status:%s}",
		j.Id, j.Type, j.Payload, j.Priority, j.RetryCount, j.MaxRetries,
		j.CreatedAt.Format(time.Kitchen), j.Status,
	)
}

// CreatedAtTime satisfies cmp.TimeAware
func (j *Job) CreatedAtTime() time.Time {
	return j.CreatedAt
}

// BasePriority satisfies cmp.TimeAware
func (j *Job) BasePriority() int {
	return j.Priority
}

func main() {
	now := time.Now()
	// Sample jobs
	jobs := []*Job{
		{
			Id:         "job1",
			Type:       "email",
			Payload:    100,
			Priority:   10,
			RetryCount: 0,
			MaxRetries: 3,
			CreatedAt:  now.Add(-10 * time.Minute),
			UpdatedAt:  now,
			Status:     "queued",
			Metadata:   map[string]string{"recipient": "user1@example.com"},
		},
		{
			Id:         "job2",
			Type:       "report",
			Payload:    200,
			Priority:   20,
			RetryCount: 1,
			MaxRetries: 5,
			CreatedAt:  now.Add(-20 * time.Minute),
			UpdatedAt:  now,
			Status:     "retrying",
			Metadata:   map[string]string{"report_id": "RPT123"},
		},
		{
			Id:         "job3",
			Type:       "sms",
			Payload:    50,
			Priority:   5,
			RetryCount: 0,
			MaxRetries: 2,
			CreatedAt:  now.Add(-5 * time.Minute),
			UpdatedAt:  now,
			Status:     "queued",
			Metadata:   map[string]string{"phone": "+1234567890"},
		},
	}

	fmt.Println("Total jobs:", len(jobs))

	// Create a min-priority queue using ZeroStrategy (no decay)
	jobQueue := queue.NewMinPriorityQueue(
		jobs,
		cmp.ZeroStrategy[*Job](),
	)

	fmt.Println("\n--- Queue Initialized ---")
	fmt.Println("Contains job1?", jobQueue.Contains(jobs[0]))
	fmt.Println("Initial Queue Length:", jobQueue.Len())

	fmt.Println("\n--- Queue Items (heap order) ---")
	jobQueue.ForEach(func(i int, j *Job) {
		fmt.Printf("[%d] %v\n", i, j)
	})

	// Demonstrate removal (in order of priority)
	fmt.Println("\n--- Removing Jobs in Priority Order ---")
	for !jobQueue.IsEmpty() {
		job, _ := jobQueue.Remove()
		fmt.Println("Removed:", job)
	}

	fmt.Println("\nQueue empty?", jobQueue.IsEmpty())
}
