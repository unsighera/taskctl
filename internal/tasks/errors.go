package tasks

import "errors"

var (
	ErrEmptyTitle   = errors.New("task title is empty")
	ErrTaskNotFound = errors.New("task not found")
	ErrAlreadyDone  = errors.New("task is already done")
)
