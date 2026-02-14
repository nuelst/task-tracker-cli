package main

import "time"

const (
	StatusTodo       = "todo"
	StatusInProgress = "in-progress"
	StatusDone       = "done"
)

var validStatuses = []string{StatusTodo, StatusInProgress, StatusDone}

type Task struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Tasks struct {
	Tasks []Task `json:"tasks"`
}

func isValidStatus(status string) bool {
	for _, valid := range validStatuses {
		if status == valid {
			return true
		}
	}
	return false
}
