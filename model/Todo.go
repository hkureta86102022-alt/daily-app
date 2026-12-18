package model

import (
	"time"
)

type UserInfo struct {
}

type Todo struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	Completed  bool      `json:"completed"`
	Created_at time.Time `json:"created_at"`
}

type TodoResponse struct {
	StatusCode   int
	Message      string
	ResponseJSON any
}
