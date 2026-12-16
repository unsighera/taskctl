package main

import (
	"fmt"
	"os"

	"github.com/unsighera/taskctl/internal/tasks"
)

func main() {

	if !checkArgs() {
		return
	}

	service := tasks.NewService()

	switch os.Args[1] {
	case "--help":
		fmt.Println(help())
	case "add":
		if len(os.Args) != 3 {
			fmt.Println("Incorrect count of arguments")
			return
		}

		taskName := os.Args[2]
		task, err := service.Add(taskName)

		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Printf(
			"Created task: ID=%d, title=%q\n",
			task.ID,
			task.Title,
		)

	case "list":

		if len(os.Args) != 2 {
			fmt.Println("Usage: taskctl list")
			return
		}

		items := service.List()

		if len(items) == 0 {
			fmt.Println("There are no tasks")
			return
		}

		for _, value := range items {
			fmt.Printf(
				"%d. %s (выполнена: %t)\n",
				value.ID,
				value.Title,
				value.Done,
			)
		}

	default:
		fmt.Println("Unknown command. Use --help for help")
	}

}

func checkArgs() bool {

	result := true

	if len(os.Args) == 1 {

		fmt.Println("Unknown command. Use --help for help")
		result = false

	}

	return result

}

func help() string {

	result :=
		`add <TASK_NAME> - add a new task
list - show all tasks`

	return result

}
