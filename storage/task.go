package storage

import (
	//"doproject/models"
	"fmt"
	"time"
)

type Task struct {
	Title       string
	Description string
	Status      bool
	CreatedAt   time.Time
	CompletedAt time.Time
}

func NewTask(title string, description string) Task {
	return Task{
		Title:       title,
		Description: description,
		Status:      false,
	}
}

type TaskManager struct {
	Tasks map[string]Task
}

// var Tasks = make(map[string]Task) // содержит все задачи
func NewTaskManager() *TaskManager {
	return &TaskManager{
		Tasks: make(map[string]Task),
	}
}

func (tm *TaskManager) AddTask(task Task) (bool, string) { // добавление задачи
	success := false
	description := ""
	if _, ok := tm.Tasks[task.Title]; ok {
		success = false
		description = "такой заголовок уже существует"
	} else {
		task.CreatedAt = time.Now()
		tm.Tasks[task.Title] = task
		success = true
	}
	return success, description

}
func (tm *TaskManager) DeleteTask(title string) (bool, string) { // удаление задачи

	success := false
	description := ""

	if _, ok := tm.Tasks[title]; ok {
		delete(tm.Tasks, title)
		success = true
	} else {
		description = "Нет задачи с таким заголовком"
	}
	return success, description

}
func (tm *TaskManager) DoneTask(title string) (bool, string) { // изменить статус на выполненна

	success := false
	description := ""

	if _, ok := tm.Tasks[title]; ok {
		//delete(Tasks, title) // заменить удаление на изменение статуса
		task := tm.Tasks[title]
		task.Status = true
		task.CompletedAt = time.Now()
		tm.Tasks[title] = task
		success = true
	} else {
		description = "Нет задачи с таким заголовком"
	}
	return success, description
}

func (tm *TaskManager) ListTasks() { // вывод списка дел

	for title, task := range tm.Tasks {
		if task.Status {
			fmt.Println(title, "|", task.Description, "| ", "выполнена", "|", task.CreatedAt, "|", task.CompletedAt)
		} else {
			fmt.Println(title, "|", task.Description, "| ", "не выполнена", "|", task.CreatedAt, "|")
		}
	}
}
