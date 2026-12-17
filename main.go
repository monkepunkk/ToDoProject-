package main

import (
	"bufio"
	"doproject/models"
	"doproject/storage"
	"fmt"
	"os"
	"strings"
)

func main() {
	for {
		if !InputHandler() {
			break
		}

	}
}

func InputHandler() bool {

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("введите команду:")
	scanner.Scan()

	input := scanner.Text()

	fields := strings.Fields(input)

	if len(fields) == 0 {
		fmt.Println("пустой ввод")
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
		task := models.Task{
			Title:       title,
			Description: description,
			Status:      false,
		}
		success, message := storage.AddTask(task)

		if success {
			//storage.ListTasks()
		} else {
			fmt.Println(message)
		}
		storage.AddEvent(input, success, message)
		storage.ListTasks() // это для проверки, потом надо убрать
		///////////////////////////////////////////////////////////////////////////////////////
	case "del":
		if len(fields) < 2 {
			fmt.Println("не указан заголовок")
			return true
		}
	case "list":
		storage.ListTasks()
	case "events":
		storage.ListEvents()
	case "done":
	case "help":
	case "exit":
		return false
	}
	return true
}
