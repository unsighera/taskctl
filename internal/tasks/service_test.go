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

func TestServiceDelete(t *testing.T) {

	var err error

	service := tasks.NewService()

	_, err = service.Add("Task 1")
	if err != nil {
		t.Fatalf("Add() returned error: %v", err)
		return
	}

	_, err = service.Add("Task 2")
	if err != nil {
		t.Fatalf("Add() returned error: %v", err)
		return
	}

	_, err = service.Add("Task 3")
	if err != nil {
		t.Fatalf("Add() returned error: %v", err)
		return
	}

	countOfTasks := len(service.List())
	nonexistentTaskID := countOfTasks + 1

	err = service.Delete(nonexistentTaskID)
	if !errors.Is(err, tasks.ErrTaskNotFound) {
		t.Fatalf("Delete() error = %v, want ErrTaskNotFound", err)
	}

	if currentCount := len(service.List()); currentCount != countOfTasks {
		t.Fatalf(
			"failed Delete() changed task count: got %d, want %d",
			currentCount,
			countOfTasks,
		)
	}

	deletingTask := 2

	err = service.Delete(deletingTask)
	if err != nil {
		t.Fatalf("Delete() returned error: %v", err)
		return
	}

	idChanged := false

	items := service.List()

	if len(items) != 2 {
		t.Fatalf("Delete() left %d tasks, want 2", len(items))
	}

	if items[0].ID != 1 || items[1].ID != 3 {
		t.Fatalf(
			"Delete() left IDs [%d, %d], want [1, 3]",
			items[0].ID,
			items[1].ID,
		)
	}

	if idChanged {
		t.Error("Delete() has changed id by deleting")
	}

	err = service.Delete(deletingTask)
	if !errors.Is(err, tasks.ErrTaskNotFound) {
		t.Fatalf("Delete() allowed to delete non-existent task")
		return
	}
}
