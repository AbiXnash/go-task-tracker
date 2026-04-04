package main

type TaskEditor interface {
	update(id int)
	delete(id int)
}
