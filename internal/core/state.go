package core

type Task struct {
	Origin string
	Current string
}

type State struct {
	Task Task
	Answer Answer
}