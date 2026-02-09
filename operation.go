package main

import "fmt"

func newTask() {
	var text string
	fmt.Println("Введите заметку: ")
	fmt.Scan(&text)
	if text == "" {
		fmt.Println("Вы ничего не ввели")
		return
	}

	var ready string
	var done bool
	fmt.Println("Задача выполнена?\nВведите Да или Нет: ")
	for {
		fmt.Scan(&ready)
		if ready == "Да" || ready == "да" {
			done = true
			break
		} else if ready == "Нет" || ready == "нет" {
			done = false
			break
		} else {
			fmt.Println("Введено не корректное значение. \nВведите: Да или Нет")
		}
	}

	var priority string
	fmt.Println("Укажи приоретет задачи")
	fmt.Println("низкий/средний/высокий")
	for {
		fmt.Scan(&priority)
		if priority == "низкий" || priority == "средний" || priority == "высокий" {
			break
		} else {
			fmt.Println("Введено не корректное значение")
		}

	}
	task := Task{
		ID:       nextID,
		Text:     text,
		Done:     done,
		Priority: priority,
	}
	tasks = append(tasks, task)
	nextID++
	fmt.Println("Задача добавлена!")
}

func allTask() {
	for i := range tasks {
		fmt.Println(tasks[i])
	}
}

func readyTask() {
	var num string
	fmt.Println("Какая задача выполнена?\nУкажите название: ")
	fmt.Scan(&num)
	for i := range tasks {
		if num == tasks[i].Text {
			tasks[i].Done = true
			fmt.Println("Задача отмечена выполненной!")
			return
		}
	}

}

func deleteTask() {
	var num string
	fmt.Println("Какую задачу удалить?\nУкажите название: ")
	fmt.Scan(&num)
	for i := range tasks {
		if num == tasks[i].Text {
			tasks = append(tasks[:i], tasks[i+1:]...)
			fmt.Println("Задача удалена!")
			return
		}
		fmt.Println("Задача не найдена")
	}
}
