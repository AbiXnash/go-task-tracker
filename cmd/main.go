package main

import (
	"errors"
	"fmt"
	"os"
	"time"
)

type Task struct {
	id          int
	description string
	status      string
	createdAt   time.Time
	updatedAt   time.Time
}

type CommandArgs struct {
	action      Command
	id          int
	description string
}

func main() {
	fmt.Println("Welcome to Task tracker")

	args := os.Args[1:]
	commandArgs := parseArgs(args)

	fmt.Printf("Command: %s, ID: %d, Description: %s\n", commandArgs.action, commandArgs.id, commandArgs.description)
}

func validateCommand(action string) (Command, error) {
	switch action {
	case Add.action:
		return Add, nil
	case Update.action:
		return Update, nil
	case Delete.action:
		return Delete, nil
	case List.action:
		return List, nil
	case MarkDone.action:
		return MarkDone, nil
	case MarkInProgress.action:
		return MarkInProgress, nil
	default:
		return UnKnown, errors.New("Unknown Command: " + action)
	}
}

func parseArgs(args []string) CommandArgs {
	switch len(args) {
	case 0:
		fmt.Println("Usage: task-cli <command> [arguments]")
		return CommandArgs{action: UnKnown, id: -1, description: ""}

	case 1:
		switch args[0] {
		case List.action:
			return CommandArgs{action: List, id: -1, description: ""}
		default:
			fmt.Println("Invalid single argument")
			return CommandArgs{action: UnKnown, id: -1, description: ""}
		}

	case 2:
		switch args[0] {
		case Add.action:
			return CommandArgs{action: Add, id: -1, description: args[1]}
		case Delete.action:
			id := parseID(args[1])
			return CommandArgs{action: Delete, id: id, description: ""}
		case MarkDone.action:
			id := parseID(args[1])
			return CommandArgs{action: MarkDone, id: id, description: ""}
		case MarkInProgress.action:
			id := parseID(args[1])
			return CommandArgs{action: MarkInProgress, id: id, description: ""}
		case Update.action:
			id := parseID(args[1])
			return CommandArgs{action: Update, id: id, description: ""}
		default:
			fmt.Println("Invalid two-argument command")
			return CommandArgs{action: UnKnown, id: -1, description: ""}
		}

	case 3:
		switch args[0] {
		case Update.action:
			id := parseID(args[1])
			return CommandArgs{action: Update, id: id, description: args[2]}
		default:
			fmt.Println("Invalid three-argument command")
			return CommandArgs{action: UnKnown, id: -1, description: ""}
		}

	default:
		fmt.Println("Invalid number of arguments")
		return CommandArgs{action: UnKnown, id: -1, description: ""}
	}
}

func parseID(s string) int {
	var id int
	fmt.Sscanf(s, "%d", &id)
	return id
}
