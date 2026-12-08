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

	success, description := storage.AddTask(task) // вызов функции Add
	if success == true {
		fmt.Println("задача добавлена")
	} else {
		success = false
		fmt.Println(description)

	}

	/*success2, description2 := storage.AddTask(task)
	if success2 == true {
		fmt.Println("задача добавлена")
	} else {
		success = false
		fmt.Println(description2)

	}*/

	success, description = storage.DeleteTask("Покупки") // вызов функции Delete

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
	}

}
