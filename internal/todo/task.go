package todo

import "time"

// Task is the core domain model.
type Task struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Done        bool       `json:"done"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

func (t *Task) MarkDone() {
	if !t.Done {
		t.Done = true
		now := time.Now().UTC()
		t.CompletedAt = &now
	}
}
