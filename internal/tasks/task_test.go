package tasks_test

import (
	"errors"
	"testing"

	"github.com/unsighera/taskctl/internal/tasks"
)

func TestTaskComplete(t *testing.T) {

	newTask := tasks.Task{ID: 1, Title: "Test", Done: false}

	err := newTask.Complete()

	if err != nil || !newTask.Done {
		t.Error("unable to complete the task")
		return
	}

	err = newTask.Complete()

	if !errors.Is(err, tasks.ErrAlreadyDone) {
		t.Error("a task must not be capable of being completed more than once.")
		return
	}
}
