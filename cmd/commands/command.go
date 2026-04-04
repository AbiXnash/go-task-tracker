package commands

import (
	"fmt"
	"os"

	"github.com/AbiXnash/go-task-tracker/cmd/repository"
)

type Command interface {
	Name() string
	Usage() string
	Execute(args []string, repo repository.TaskRepository) error
}

func ExecuteCommand(cmd Command, args []string, repo repository.TaskRepository) error {
	return cmd.Execute(args, repo)
}

func PrintUsage(cmd Command) {
	fmt.Fprintf(os.Stderr, "Usage: %s\n", cmd.Usage())
}
