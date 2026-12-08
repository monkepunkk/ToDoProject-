package storage

import "doproject/models"

var Tasks = make(map[string]models.Task) // содержит все задачи
var Events = make([]models.Event, 0)     // содержит все ивенты

func AddTask(task models.Task) (bool, string) {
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
func DeleteTask(title string) (bool, string) {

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
