package tasks

import (
	"errors"
)

var ErrAlreadyDone = errors.New("task have already completed")

type Task struct {
	ID    int
	Title string
	Done  bool
}

func (task *Task) Complete() error {
	if task.Done {
		return ErrAlreadyDone
	}
	task.Done = true
	return nil
}
