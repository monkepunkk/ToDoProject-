package main

import (
	"doproject/models"
	"doproject/storage"
	"fmt"
)

func main() {
	fmt.Println("начало программы") // вывожу начало и конец программы чтобы ориентироваться в консоли

	task := models.Task{
		Title:       "Покупки",
		Description: "Купить продукты",
		Status:      false,
	}
	//task2 := models.Task{
	//	Title:       "учеба",
	//	Description: "учить все",
	//	Status:      false,
	//}

	success, description := storage.AddTask(task) // вызов функции Add
	if success == true {
		fmt.Println("задача добавлена")
	} else {
		success = false
		fmt.Println(description)

	}

	/*success, description = storage.DeleteTask("Покупки") // вызов функции Delete
	if success {
		fmt.Println("Задача удалена")
	} else {
		fmt.Println(description)
	}*/

	storage.ListTasks()

	storage.AddEvent("проверка 1", true, "")
	storage.AddEvent("проверка 2", false, "ошибка 1")
	storage.AddEvent("проверка 3", true, "")
	storage.AddEvent("проверка 4", true, "")
	storage.AddEvent("проверка 5", true, "")

	fmt.Println(storage.Events)

	storage.DeleteEvent(2)
	storage.DeleteEvent(3)

	fmt.Println(storage.Events)

	storage.ListEvents()

	fmt.Println("конец программы")
}
