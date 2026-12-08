package models

type Task struct {
	Title       string
	Description string
	Status      bool
}

type Event struct {
	ID               int
	Input            string
	Success          bool
	ErrorDescription string
}
