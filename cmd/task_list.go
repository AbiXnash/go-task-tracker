package main

type TaskLister interface {
	listAll() []Task
	listTodo() []Task
	listInProgress() []Task
	listDone() []Task
}
