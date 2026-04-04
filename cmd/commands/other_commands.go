package commands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/AbiXnash/go-task-tracker/cmd/models"
	"github.com/AbiXnash/go-task-tracker/cmd/repository"
)

func parseID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid id: %s", s)
	}
	return id, nil
}

type ListCommand struct{}

func (c *ListCommand) Name() string  { return "list" }
func (c *ListCommand) Usage() string { return "task-cli list [status]" }

func (c *ListCommand) Execute(args []string, repo repository.TaskRepository) error {
	tasks := repo.GetAll()

	status := ""
	if len(args) > 0 {
		status = args[0]
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return nil
	}

	fmt.Println("ID | Description | Status | Created")
	fmt.Println("-- | ------------ | ------ | -------")

	for _, task := range tasks {
		if status != "" && string(task.Status) != status {
			continue
		}
		printTask(task)
	}

	if status != "" {
		filtered := filterByStatus(tasks, status)
		if len(filtered) == 0 {
			fmt.Printf("No tasks with status: %s\n", status)
		}
	}

	return nil
}

func printTask(task models.Task) {
	fmt.Printf("%d | %s | %s | %s\n", task.ID, task.Description, task.Status, task.CreatedAt.Format("2006-01-02 15:04"))
}

func filterByStatus(tasks []models.Task, status string) []models.Task {
	var result []models.Task
	for _, task := range tasks {
		if string(task.Status) == status {
			result = append(result, task)
		}
	}
	return result
}

type UpdateCommand struct{}

func (c *UpdateCommand) Name() string  { return "update" }
func (c *UpdateCommand) Usage() string { return "task-cli update <id> <description>" }
func (c *UpdateCommand) Execute(args []string, repo repository.TaskRepository) error {
	if len(args) < 2 {
		return fmt.Errorf("id and description required")
	}

	id, err := parseID(args[0])
	if err != nil {
		return err
	}

	task, err := repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("task not found: %d", id)
	}

	task = task.UpdateDescription(strings.Join(args[1:], " "))
	if err := repo.Update(task); err != nil {
		return err
	}

	fmt.Printf("Task %d updated successfully\n", id)
	return nil
}

type DeleteCommand struct{}

func (c *DeleteCommand) Name() string  { return "delete" }
func (c *DeleteCommand) Usage() string { return "task-cli delete <id>" }
func (c *DeleteCommand) Execute(args []string, repo repository.TaskRepository) error {
	if len(args) == 0 {
		return fmt.Errorf("id required")
	}

	id, err := parseID(args[0])
	if err != nil {
		return err
	}

	if err := repo.Delete(id); err != nil {
		return fmt.Errorf("task not found: %d", id)
	}

	fmt.Printf("Task %d deleted successfully\n", id)
	return nil
}

type MarkDoneCommand struct{}

func (c *MarkDoneCommand) Name() string  { return "mark-done" }
func (c *MarkDoneCommand) Usage() string { return "task-cli mark-done <id>" }
func (c *MarkDoneCommand) Execute(args []string, repo repository.TaskRepository) error {
	if len(args) == 0 {
		return fmt.Errorf("id required")
	}

	id, err := parseID(args[0])
	if err != nil {
		return err
	}

	task, err := repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("task not found: %d", id)
	}

	task = task.MarkDone()
	if err := repo.Update(task); err != nil {
		return err
	}

	fmt.Printf("Task %d marked as done\n", id)
	return nil
}

type MarkInProgressCommand struct{}

func (c *MarkInProgressCommand) Name() string  { return "mark-in-progress" }
func (c *MarkInProgressCommand) Usage() string { return "task-cli mark-in-progress <id>" }
func (c *MarkInProgressCommand) Execute(args []string, repo repository.TaskRepository) error {
	if len(args) == 0 {
		return fmt.Errorf("id required")
	}

	id, err := parseID(args[0])
	if err != nil {
		return err
	}

	task, err := repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("task not found: %d", id)
	}

	task = task.MarkInProgress()
	if err := repo.Update(task); err != nil {
		return err
	}

	fmt.Printf("Task %d marked as in-progress\n", id)
	return nil
}
