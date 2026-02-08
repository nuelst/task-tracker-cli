package main

import (
	"fmt"
	"os"
	"strconv"
)

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  task-cli add \"description\"")
	fmt.Println("  task-cli update <id> \"description\"")
	fmt.Println("  task-cli delete <id>")
	fmt.Println("  task-cli mark-in-progress <id>")
	fmt.Println("  task-cli mark-done <id>")
	fmt.Println("  task-cli list [done|todo|in-progress]")
}

func exitWithError(message string) {
	fmt.Printf("Error: %s\n", message)
	printUsage()
	os.Exit(1)
}

func parseID(idStr string) int {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		exitWithError(fmt.Sprintf("invalid ID: %s", idStr))
	}
	return id
}

func requireArgs(minArgs int, message string) {
	if len(os.Args) < minArgs {
		exitWithError(message)
	}
}
