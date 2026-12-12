package tasks

import (
	"errors"
	"strings"
)

var ErrAlreadyDone = errors.New("task have already completed")
var ErrEmptyTitle = errors.New("task title is empty")
var ErrEqualNames = errors.New("current task title equals to new")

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

func (task *Task) Rename(title string) error {
	title = strings.TrimSpace(title)

	if title == "" {
		return ErrEmptyTitle
	}

	if title == task.Title {
		return ErrEqualNames
	}

	task.Title = title
	return nil
}
