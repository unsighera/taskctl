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

func TestTaskRename(t *testing.T) {

	task := tasks.Task{
		ID:    1,
		Title: "Test",
		Done:  false,
	}

	err := task.Rename("  TEST  ")
	if err != nil {
		t.Fatalf("Rename() returned unexpected error: %v", err)
	}

	if task.Title != "TEST" {
		t.Fatalf("Rename() title = %q, want %q", task.Title, "TEST")
	}

	oldTitle := task.Title

	for _, title := range []string{"", "   "} {
		err = task.Rename(title)

		if !errors.Is(err, tasks.ErrEmptyTitle) {
			t.Fatalf(
				"Rename(%q) error = %v, want ErrEmptyTitle",
				title,
				err,
			)
		}

		if task.Title != oldTitle {
			t.Fatalf(
				"Rename(%q) changed title to %q, want original title %q",
				title,
				task.Title,
				oldTitle,
			)
		}
	}

	// После TrimSpace название совпадает со старым.
	err = task.Rename("  TEST  ")
	if !errors.Is(err, tasks.ErrEqualNames) {
		t.Fatalf("Rename() error = %v, want ErrEqualNames", err)
	}

	if task.Title != oldTitle {
		t.Fatalf(
			"Rename() changed title to %q on ErrEqualNames, want %q",
			task.Title,
			oldTitle,
		)
	}
}
