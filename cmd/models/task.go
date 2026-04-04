package models

import "time"

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func NewTask(id int, description string) Task {
	now := time.Now()
	return Task{
		ID:          id,
		Description: description,
		Status:      "todo",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (t Task) UpdateDescription(desc string) Task {
	t.Description = desc
	t.UpdatedAt = time.Now()
	return t
}

func (t Task) MarkInProgress() Task {
	t.Status = "in-progress"
	t.UpdatedAt = time.Now()
	return t
}

func (t Task) MarkDone() Task {
	t.Status = "done"
	t.UpdatedAt = time.Now()
	return t
}
