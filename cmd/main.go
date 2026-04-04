package main

import (
	"fmt"
	"os"

	"github.com/AbiXnash/go-task-tracker/cmd/commands"
	"github.com/AbiXnash/go-task-tracker/cmd/repository"
)

func main() {
	fmt.Println("Welcome to Task Tracker CLI")

	var repo repository.TaskRepository
	repo, err := repository.NewFileTaskRepository("tasks.json")
	if err != nil {
		repo = repository.NewInMemoryTaskRepository()
	}
	defer repo.Flush()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmdName := os.Args[1]
	args := os.Args[2:]

	var cmd commands.Command

	switch cmdName {
	case "add":
		cmd = &commands.AddCommand{}
	case "list":
		cmd = &commands.ListCommand{}
	case "update":
		cmd = &commands.UpdateCommand{}
	case "delete":
		cmd = &commands.DeleteCommand{}
	case "mark-done":
		cmd = &commands.MarkDoneCommand{}
	case "mark-in-progress":
		cmd = &commands.MarkInProgressCommand{}
	default:
		fmt.Printf("Unknown command: %s\n\n", cmdName)
		printUsage()
		os.Exit(1)
	}

	if err := cmd.Execute(args, repo); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		commands.PrintUsage(cmd)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: task-cli <command> [arguments]")
	fmt.Println("")
	fmt.Println("Commands:")
	fmt.Println("  add <description>              Add a new task")
	fmt.Println("  list [status]                  List all tasks (optional: todo, in-progress, done)")
	fmt.Println("  update <id> <description>      Update a task")
	fmt.Println("  delete <id>                    Delete a task")
	fmt.Println("  mark-done <id>                 Mark task as done")
	fmt.Println("  mark-in-progress <id>          Mark task as in-progress")
}
