// main.go
package main

import "fmt"

type Task struct {
	ID       int    `json:"id операции"`
	Text     string `json:"Задача"`
	Done     bool   `json:"Выполнено или нет"`
	Priority string `json:"Приоретет"`
}

var tasks []Task
var nextID = 1

func main() {
	for {
		choice := showMenu()
		switch choice {
		case 1:
			newTask()
			fmt.Print(tasks)
		case 2:
			allTask()
		case 3:
			readyTask()
		case 4:
			deleteTask()
		case 5:
			saveExit()
		default:
			fmt.Println("Введена не корректная операция!")
		}
	}
}

func showMenu() int {
	fmt.Println("=== МОЙ СПИСОК ЗАДАЧ ===")
	fmt.Println("1. Добавить задачу")
	fmt.Println("2. Показать все задачи")
	fmt.Println("3. Отметить задачу выполненной")
	fmt.Println("4. Удалить задачу")
	fmt.Println("5. Сохранить и выйти")

	var choice int

	fmt.Println("Ваш выбор: ")
	fmt.Scan(&choice)
	return choice
}
