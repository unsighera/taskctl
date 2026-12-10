package main

import (
	"fmt"

	"github.com/unsighera/taskctl/internal/tasks"
)

func main() {

	newTask := tasks.Task{ID: 1, Title: "First", Done: false}

	fmt.Printf("Created task with ID: %v", newTask.ID)

}
