package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	var err error

	switch command {
	case "add":
		requireArgs(3, "description required")
		err = addTask(os.Args[2])

	case "update":
		requireArgs(4, "id and description required")
		id := parseID(os.Args[2])
		err = updateTask(id, os.Args[3])

	case "delete":
		requireArgs(3, "id required")
		id := parseID(os.Args[2])
		err = deleteTask(id)

	case "mark-in-progress":
		requireArgs(3, "id required")
		id := parseID(os.Args[2])
		err = markTaskStatus(id, StatusInProgress)

	case "mark-done":
		requireArgs(3, "id required")
		id := parseID(os.Args[2])
		err = markTaskStatus(id, StatusDone)

	case "list":
		statusFilter := ""
		if len(os.Args) >= 3 {
			statusFilter = os.Args[2]
			if !isValidStatus(statusFilter) {
				exitWithError(fmt.Sprintf("invalid status filter. Use: %s, %s, or %s", StatusTodo, StatusInProgress, StatusDone))
			}
		}
		err = listTasks(statusFilter)

	default:
		exitWithError(fmt.Sprintf("unknown command: %s", command))
	}

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
