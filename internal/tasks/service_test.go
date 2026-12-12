package tasks_test

import (
	"errors"
	"testing"

	"github.com/unsighera/taskctl/internal/tasks"
)

func TestServiceAdd(t *testing.T) {

	service := tasks.NewService()

	newTask, err := service.Add(" First ")
	if err != nil {
		t.Fatalf("Add() returned unexpected error: %v", err)
	}

	if newTask.ID != 1 {
		t.Fatalf("Add() ID = %d, want 1", newTask.ID)
	}

	if newTask.Title != "First" {
		t.Fatalf("Add() title = %q, want First", newTask.Title)
	}

	_, err = service.Add(" ")

	if !errors.Is(err, tasks.ErrEmptyTitle) {
		t.Error("expected to get ErrEmptyTitle")
		return
	}

	newTask, err = service.Add(" Second")
	if err != nil {
		t.Fatalf("second Add() returned unexpected error: %v", err)
	}

	nextID := 2

	if newTask.ID != nextID {
		t.Errorf("expected ID: %v, current: %v", nextID, newTask.ID)
		return
	}

}

func TestServiceList(t *testing.T) {

	service := tasks.NewService()

	for _, title := range []string{"Task 1", "Task 2"} {
		if _, err := service.Add(title); err != nil {
			t.Fatalf("Add(%q) returned error: %v", title, err)
		}
	}

	itemsCopy := service.List()
	if len(itemsCopy) != 2 {
		t.Fatalf("List() returned %d items, want 2", len(itemsCopy))
	}

	if itemsCopy[0].ID != 1 || itemsCopy[1].ID != 2 {
		t.Fatalf("List() returned wrong order: %+v", itemsCopy)
	}

}

func TestServiceComplete(t *testing.T) {

	service := tasks.NewService()

	nonexistentTask := len(service.List()) + 1

	err := service.Complete(nonexistentTask)

	if !errors.Is(err, tasks.ErrTaskNotFound) {

		t.Errorf("Complete() executed on nonexistent task")

	}

	newTask, err := service.Add("Test")
	if err != nil {
		t.Fatalf("Add() returned error: %v", err)
		return
	}

	err = service.Complete(newTask.ID)
	if err != nil {
		t.Fatalf("Complete() returned unexpected error: %v", err)
	}

	currentTasks := service.List()
	if len(currentTasks) != 1 {
		t.Fatalf("List() returned %d tasks, want 1", len(currentTasks))
	}

	if !currentTasks[0].Done {
		t.Error("Complete() did not change task state")
	}

	err = service.Complete(newTask.ID)
	if !errors.Is(err, tasks.ErrAlreadyDone) {
		t.Fatalf("Complete() error = %v, want ErrAlreadyDone", err)
	}

}
