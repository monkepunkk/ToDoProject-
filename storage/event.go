package storage

import (
	"fmt"
	"time"
)

type Event struct {
	ID               int
	Input            string
	Success          bool
	ErrorDescription string
	CreatedAt        time.Time
}

var Events = make([]Event, 0) // содержит все ивенты
var NextEventID = 1           // для генерации след id чтобы при удалении номер не занимался

func AddEvent(input string, status bool, errorDescription string) {

	var event Event
	Events = append(Events, event)
	last := len(Events) - 1
	Events[last].ID = NextEventID // генерация айди
	NextEventID++
	Events[last].CreatedAt = time.Now()
	Events[last].Input = input
	Events[last].Success = status
	Events[last].ErrorDescription = errorDescription
}
func DeleteEvent(id int) (bool, string) {

	success := false
	description := ""
	for index, event := range Events {

		if event.ID == id {
			Events = append(Events[:index], Events[index+1:]...)
			success = true
			break
		}
	}
	if !success { // если success false
		description = "нет такого id"
	}
	return success, description
}
func ListEvents() {
	for _, event := range Events {
		if event.Success {
			fmt.Println(event.ID, "|", event.Input, "| ", "успешно", "|", event.ErrorDescription, "|", event.CreatedAt.Format("02.01.2006 15:04:05"))

		} else {
			fmt.Println(event.ID, "|", event.Input, "| ", "ошибка", "|", event.ErrorDescription, "|", event.CreatedAt.Format("02.01.2006 15:04:05"))

		}

		//fmt.Println(event.ID, "|", event.Input, "| ", event.Success, "|", event.ErrorDescription, "|", event.CreatedAt)
	}
}
