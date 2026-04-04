package commands

import (
	"fmt"

	"github.com/AbiXnash/go-task-tracker/cmd/models"
	"github.com/AbiXnash/go-task-tracker/cmd/repository"
)

type AddCommand struct{}

func (c *AddCommand) Name() string  { return "add" }
func (c *AddCommand) Usage() string { return "task-cli add <description>" }
func (c *AddCommand) Execute(args []string, repo repository.TaskRepository) error {
	if len(args) == 0 {
		return fmt.Errorf("description required")
	}

	desc := args[0]
	id := repo.NextID()
	task := models.NewTask(id, desc)

	if err := repo.Save(task); err != nil {
		return err
	}

	fmt.Printf("Task added successfully (ID: %d)\n", id)
	return nil
}
