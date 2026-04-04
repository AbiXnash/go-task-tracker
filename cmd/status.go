package main

type StatusUpdater interface {
	markInProgress(id int)
	markDone(id int)
}
