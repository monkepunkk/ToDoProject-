package main

import (
	"doproject/models"
	"doproject/storage"
	"fmt"
)

func main() {

	task := models.Task{
		Title:       "Покупки",
		Description: "Купить продукты",
		Status:      false,
	}
	task2 := models.Task{
		Title:       "учеба",
		Description: "учить все",
		Status:      false,
	}

	success, description := storage.AddTask(task) // вызов функции Add
	if success == true {
		fmt.Println("задача добавлена")
	} else {
		success = false
		fmt.Println(description)

	}

	storage.AddTask(task2)
	storage.DoneTask("учеба")
	/*success2, description2 := storage.AddTask(task)
	if success2 == true {
		fmt.Println("задача добавлена")
	} else {
		success = false
		fmt.Println(description2)

	}*/

	/*success, description = storage.DeleteTask("Покупки") // вызов функции Delete

	if success {
		fmt.Println("Задача удалена")
	} else {
		fmt.Println(description)
	}

	success, description = storage.DeleteTask("Покупки") // второй вызов Delete

	if success {
		fmt.Println("Задача удалена")
	} else {
		fmt.Println(description)
	} */
	success, description = storage.DoneTask("Покупки") // второй вызов Delete

	if success {
		fmt.Println("Задача выполнена")
	} else {
		fmt.Println(description)
	}

	storage.ListTasks()

	storage.AddEvent("проверка", true, "")
	storage.AddEvent("проверка 2", false, "ошибка 1")
	storage.AddEvent("проверка 3", true, "")
	storage.AddEvent("проверка 10", true, "")
	storage.AddEvent("проверка 3", true, "")
	fmt.Println(storage.Events)

	storage.DeleteEvent(1)
	storage.DeleteEvent(2)
	fmt.Println(storage.Events)

}
