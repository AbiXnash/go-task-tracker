# Task Tracker CLI

A command-line interface application to track and manage your tasks.

## Project

Based on: https://roadmap.sh/projects/task-tracker

## Features

- **Add tasks**: Create new tasks with descriptions
- **Update tasks**: Modify task descriptions
- **Delete tasks**: Remove tasks by ID
- **Mark tasks**: Mark tasks as in-progress or done
- **List tasks**: View all tasks or filter by status (todo, in-progress, done)
- **Persistent storage**: Tasks are saved to `tasks.json` in the current folder (if it can't be opened, tasks are kept in memory for that run)

## Installation

```bash
go build -o task-tracker ./cmd
```

## Usage

```bash
# Add a new task
./task-tracker add "Buy groceries"

# List all tasks
./task-tracker list

# List tasks by status
./task-tracker list done
./task-tracker list todo
./task-tracker list in-progress

# Update a task
./task-tracker update 1 "Buy groceries and cook dinner"

# Delete a task
./task-tracker delete 1

# Mark task as in progress
./task-tracker mark-in-progress 1

# Mark task as done
./task-tracker mark-done 1
```

## Commands

| Command | Description |
|---------|-------------|
| `add <description>` | Add a new task |
| `list [status]` | List all tasks (optional: todo, in-progress, done) |
| `update <id> <description>` | Update a task |
| `delete <id>` | Delete a task |
| `mark-in-progress <id>` | Mark task as in-progress |
| `mark-done <id>` | Mark task as done |

## Task Properties

- `id`: Unique identifier
- `description`: Task description
- `status`: todo, in-progress, or done
- `createdAt`: Creation timestamp
- `updatedAt`: Last update timestamp

## Architecture

Built with SOLID principles:
- `models/` - Data structures
- `repository/` - Data storage (file-based persistence)
- `commands/` - Command pattern implementation

