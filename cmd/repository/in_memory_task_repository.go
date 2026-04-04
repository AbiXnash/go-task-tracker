package repository

import (
	"encoding/json"
	"errors"
	"os"
	"sync"

	"github.com/AbiXnash/go-task-tracker/cmd/models"
)

var (
	ErrNotFound = errors.New("task not found")
)

type TaskRepository interface {
	GetAll() []models.Task
	GetByID(id int) (models.Task, error)
	Save(task models.Task) error
	Delete(id int) error
	Update(task models.Task) error
	NextID() int
	Flush() error
}

type InMemoryTaskRepository struct {
	tasks  map[int]models.Task
	nextID int
	mu     sync.Mutex
}

func NewInMemoryTaskRepository() *InMemoryTaskRepository {
	return &InMemoryTaskRepository{
		tasks:  make(map[int]models.Task),
		nextID: 1,
	}
}

func (r *InMemoryTaskRepository) GetAll() []models.Task {
	r.mu.Lock()
	defer r.mu.Unlock()

	tasks := make([]models.Task, 0, len(r.tasks))
	for _, task := range r.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

func (r *InMemoryTaskRepository) GetByID(id int) (models.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	task, ok := r.tasks[id]
	if !ok {
		return models.Task{}, ErrNotFound
	}
	return task, nil
}

func (r *InMemoryTaskRepository) Save(task models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.tasks[task.ID] = task
	return nil
}

func (r *InMemoryTaskRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(r.tasks, id)
	return nil
}

func (r *InMemoryTaskRepository) Update(task models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.tasks[task.ID]; !ok {
		return ErrNotFound
	}
	r.tasks[task.ID] = task
	return nil
}

func (r *InMemoryTaskRepository) NextID() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := r.nextID
	r.nextID++
	return id
}

func (r *InMemoryTaskRepository) Flush() error {
	return nil
}

type FileTaskRepository struct {
	filePath string
	tasks    map[int]models.Task
	nextID   int
	mu       sync.Mutex
}

func NewFileTaskRepository(path string) (*FileTaskRepository, error) {
	repo := &FileTaskRepository{
		filePath: path,
		tasks:    make(map[int]models.Task),
		nextID:   1,
	}

	if err := repo.load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
	}

	return repo, nil
}

func (r *FileTaskRepository) GetAll() []models.Task {
	r.mu.Lock()
	defer r.mu.Unlock()

	tasks := make([]models.Task, 0, len(r.tasks))
	for _, task := range r.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

func (r *FileTaskRepository) GetByID(id int) (models.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	task, ok := r.tasks[id]
	if !ok {
		return models.Task{}, ErrNotFound
	}
	return task, nil
}

func (r *FileTaskRepository) Save(task models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.tasks[task.ID] = task
	return r.Flush()
}

func (r *FileTaskRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(r.tasks, id)
	return r.Flush()
}

func (r *FileTaskRepository) Update(task models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.tasks[task.ID]; !ok {
		return ErrNotFound
	}
	r.tasks[task.ID] = task
	return r.Flush()
}

func (r *FileTaskRepository) NextID() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := r.nextID
	r.nextID++
	return id
}

func (r *FileTaskRepository) Flush() error {
	return r.flushToFile()
}

func (r *FileTaskRepository) flushToFile() error {
	data := struct {
		Tasks  map[int]models.Task `json:"tasks"`
		NextID int                 `json:"nextId"`
	}{
		Tasks:  r.tasks,
		NextID: r.nextID,
	}

	file, err := os.Create(r.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	return encoder.Encode(data)
}

func (r *FileTaskRepository) load() error {
	file, err := os.Open(r.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	data := struct {
		Tasks  map[int]models.Task `json:"tasks"`
		NextID int                 `json:"nextId"`
	}{}

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return err
	}

	r.tasks = data.Tasks
	r.nextID = data.NextID
	return nil
}
