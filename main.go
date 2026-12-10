package main

import (
	"strings"
	"time"
)

// Defines Status as distinct string type
type Status string

type TaskError string

func (e TaskError) Error() string {
	return string(e)
}

// Using typed constants to define values
const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in-progress"
	StatusDone       Status = "done"

	ErrEmptyDesc = TaskError("cannot accept empty string as a task description")
)

// Structure to store all the tasks in a slice
type TaskStore struct {
	Tasks  []Task
	NextID int
}

// Structure of a single task
type Task struct {
	ID          int
	Description string
	Status      Status
	CreatedAt   string
	UpdatedAt   string
}

// Add method add the creates a new Task instance with the provided desc and appends it to storage
func (s *TaskStore) Add(desc string) error {

	if strings.TrimSpace(desc) == "" {
		return ErrEmptyDesc
	}

	if s.NextID == 0 {
		s.NextID = 1
	}

	now := time.Now().Format(time.DateTime)
	s.Tasks = append(s.Tasks,
		Task{
			ID:          s.NextID,
			Description: desc,
			Status:      StatusTodo,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	s.NextID++

	return nil
}
