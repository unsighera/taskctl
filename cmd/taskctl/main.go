package main

import (
	"github.com/unsighera/taskctl/internal/jsonstore"
	"github.com/unsighera/taskctl/internal/tasks"
)

func main() {
	store := jsonstore.New("tasks.json")
	service := tasks.NewService(store)

	_ = service // Удали после подключения команд.

	// TODO: разобрать аргументы, вызвать service и вывести результат.
}
