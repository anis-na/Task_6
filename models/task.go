package models

import "time"

type state string

const (
	Done    state = "Done"
	Pending state = "Pending"
)

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DueDate     time.Time `json:"due_date"`
	Status      state     `json:"status"`
}
