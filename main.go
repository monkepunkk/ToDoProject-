package main

import (
	"bufio"
	"doproject/storage"
	"fmt"
	"os"
	"strings"
)

func main() {
	taskManager := storage.NewTaskManager()
	for {
		if !inputHandler(taskManager) {
			break
		}

	}
}

func inputHandler(taskManager *storage.TaskManager) bool {

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("введите команду:")
	scanner.Scan()

	input := scanner.Text()

	fields := strings.Fields(input)

	if len(fields) == 0 {
		errorDiscription := "пустой ввод"
		storage.AddEvent(input, false, errorDiscription)
		return true
	}

	command := fields[0] // команда и первое слово

	switch command {
	case "add":
		if len(fields) < 2 {
			errorDiscription := "не указан заколовок и описание"
			fmt.Println(errorDiscription)
			storage.AddEvent(input, false, errorDiscription)
			return true
		}

		if len(fields) < 3 {
			errorDiscription := "не указано описание"
			fmt.Println(errorDiscription)
			storage.AddEvent(input, false, errorDiscription)
			return true
		}

		title := fields[1]
		description := strings.Join(fields[2:], " ")
		task := storage.NewTask(title, description)

		success, message := taskManager.AddTask(task)

		if success {
			//storage.ListTasks()
			fmt.Println("Задача добавлена")
		} else {
			fmt.Println(message)
		}
		storage.AddEvent(input, success, message)
		//storage.ListTasks() // это для проверки, потом надо убрать
		///////////////////////////////////////////////////////////////////////////////////////
	case "del":
		if len(fields) < 2 {
			errorDescription := "не указан заголовок задачи"
			fmt.Println(errorDescription)
			storage.AddEvent(input, false, errorDescription)
			return true
		}

		success, message := taskManager.DeleteTask(fields[1])
		if success {
			fmt.Println("Задача удалена")
		} else {
			fmt.Println(message)
		}
		storage.AddEvent(input, success, message)
		return true

	case "list":
		if len(taskManager.Tasks) == 0 {
			fmt.Println("пока нед задач")
			storage.AddEvent(input, true, "")
			return true
		}
		taskManager.ListTasks()
		storage.AddEvent(input, true, "")
		return true
	case "events":
		if len(storage.Events) == 0 {
			fmt.Println("не было ивентов")
			storage.AddEvent(input, true, "")
			return true
		}
		storage.ListEvents()
		storage.AddEvent(input, true, "")
		return true
	case "done":
		if len(fields) < 2 {
			errorDiscription := "не указан заколовок и описание"
			fmt.Println(errorDiscription)
			storage.AddEvent(input, false, errorDiscription)
			return true
		}
		title := fields[1]
		success, message := taskManager.DoneTask(title)

		if success {
			//fmt.Println("статус задачи выполнен") // проверка, потом надо будет убрать
			fmt.Println("задача выполнена")
		} else {
			fmt.Println(message)

		}

		storage.AddEvent(input, success, message)
	default:
		errorDescription := "неизвестная команда"
		fmt.Println(errorDescription)
		storage.AddEvent(input, false, errorDescription)
		return true

	case "help":
		fmt.Println(`Доступные команды:
			add <название> <описание> — добавить задачу
			list — показать задачи
			done <название> — отметить задачу выполненной
			del <название> — удалить задачу
			events — показать историю команд
			help — показать справку
			exit — выйти из программы`)

		storage.AddEvent(input, true, "")
		return true

	case "exit":
		storage.AddEvent(input, true, "")
		return false
	}
	return true
}
