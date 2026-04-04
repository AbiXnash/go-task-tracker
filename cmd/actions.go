package main

type Commander interface {
	private()
	String() string
}

type Command struct {
	action string
}

func (t Command) private() {}

func (t Command) String() string {
	return t.action
}

var (
	Add            = Command{"add"}
	Update         = Command{"update"}
	Delete         = Command{"delete"}
	MarkDone       = Command{"mark-done"}
	MarkInProgress = Command{"mark-in-progress"}
	List           = Command{"list"}
	UnKnown        = Command{""}
)
