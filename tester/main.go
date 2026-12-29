package main

import (
	"doproject/storage"
	"fmt"
)

func main() {
	fmt.Println("начало программы") // вывожу начало и конец программы чтобы ориентироваться в консоли

	task := Task{
		Title:       "Покупки",
		Description: "Купить продукты",
		Status:      false,
	}

	success, description := storage.AddTask(task) // вызов функции Add
	if success == true {
		fmt.Println("задача добавлена")
	} else {
		success = false
		fmt.Println(description)

	}
	storage.AddEvent("проверка 1", true, "")
	fmt.Println(storage.Events[0].CreatedAt)
	//fmt.Println(task.CreatedAt)
	//fmt.Println(storage.Tasks["Покупки"].CreatedAt)
	//storage.DoneTask("Покупки")
	//fmt.Println(storage.Tasks["Покупки"])
	//fmt.Println(storage.Tasks["Покупки"].CompletedAt)
	fmt.Println("конец программы")
	//task2 := Task{
	//	Title:       "учеба",
	//	Description: "учить все",
	//	Status:      false,
	//}

	/*success, description = storage.DeleteTask("Покупки") // вызов функции Delete
	if success {
		fmt.Println("Задача удалена")
	} else {
		fmt.Println(description)
	}*/

	/*storage.ListTasks()

	storage.AddEvent("проверка 1", true, "")
	storage.AddEvent("проверка 2", false, "ошибка 1")
	storage.AddEvent("проверка 3", true, "")
	storage.AddEvent("проверка 4", true, "")
	storage.AddEvent("проверка 5", true, "")

	pp.Println(storage.Events)

	storage.DeleteEvent(2)
	storage.DeleteEvent(3)

	fmt.Println(storage.Events)

	storage.ListEvents()*/
}
