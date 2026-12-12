package tasks

import (
	"errors"
	"slices"
	"sort"
)

var ErrTaskNotFound = errors.New("task not found")

type Service struct {
	items []Task
}

func NewService() *Service {
	return &Service{}
}

func (service *Service) List() []Task {

	currentItems := slices.Clone(service.items)

	sort.Slice(currentItems, func(i, j int) bool {
		return currentItems[i].ID < currentItems[j].ID
	})

	return currentItems

}

func (service *Service) Complete(id int) error {
	for i := range service.items {
		if service.items[i].ID == id {
			return service.items[i].Complete()
		}
	}

	return ErrTaskNotFound
}

func (service *Service) Add(title string) (Task, error) {
	newID := 1

	for _, item := range service.items {
		if item.ID >= newID {
			newID = item.ID + 1
		}
	}

	newTask := Task{ID: newID}

	if err := newTask.Rename(title); err != nil {
		return Task{}, err
	}

	service.items = append(service.items, newTask)

	return newTask, nil
}
