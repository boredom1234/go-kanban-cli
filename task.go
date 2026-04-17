package main

import (
	"fmt"
	"time"
)

type Column int

const (
	ColBacklog Column = iota
	ColTodo
	ColInProgress
	ColDone
	ColCount
)

var columnNames = [ColCount]string{"BACKLOG", "TODO", "IN PROGRESS", "DONE"}
var columnKeys = [ColCount]string{"backlog", "todo", "in_progress", "done"}

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Column      string    `json:"column"`
	CreatedAt   time.Time `json:"created_at"`
}

func newTask(title, description string, col Column) Task {
	return Task{
		ID:          fmt.Sprintf("%d", time.Now().UnixNano()),
		Title:       title,
		Description: description,
		Column:      columnKeys[col],
		CreatedAt:   time.Now(),
	}
}

func columnIndex(key string) Column {
	for i, k := range columnKeys {
		if k == key {
			return Column(i)
		}
	}
	return ColBacklog
}
