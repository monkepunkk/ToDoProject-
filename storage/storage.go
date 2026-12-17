package storage

import (
	"doproject/models"
	"fmt"
)

var Tasks = make(map[string]models.Task) // содержит все задачи
var Events = make([]models.Event, 0)     // содержит все ивенты
var NextEventID = 1                      // для генерации след id чтобы при удалении номер не занимался

func AddTask(task models.Task) (bool, string) { // добавление задачи
	success := false
	description := ""
	if _, ok := Tasks[task.Title]; ok {
		success = false
		description = "такой заголовок уже существует"
	} else {
		Tasks[task.Title] = task
		success = true
	}
	return success, description

}
func DeleteTask(title string) (bool, string) { // удаление задачи

	success := false
	description := ""

	if _, ok := Tasks[title]; ok {
		delete(Tasks, title)
		success = true
	} else {
		description = "Нет задачи с таким заголовком"
	}
	return success, description

}
func DoneTask(title string) (bool, string) { // изменить статус на выполненна

	success := false
	description := ""

	if _, ok := Tasks[title]; ok {
		//delete(Tasks, title) // заменить удаление на изменение статуса
		task := Tasks[title]
		task.Status = true
		Tasks[title] = task
		success = true
	} else {
		description = "Нет задачи с таким заголовком"
	}
	return success, description
}

func ListTasks() { // вывод списка дел

	for title, task := range Tasks {
		fmt.Println(title, "|", task.Description, "| ", task.Status)
	}

}
func AddEvent(input string, status bool, errorDescription string) {

	var event models.Event
	Events = append(Events, event)
	last := len(Events) - 1
	Events[last].ID = NextEventID // генерация айди
	NextEventID++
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
		fmt.Println(event.ID, "|", event.Input, "| ", event.Success, event.ErrorDescription)
	}
}
