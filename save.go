package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

func saveExit() {
	var num int
	fmt.Println("В каком формате хотите сохранить файл?")
	fmt.Println("1.JSON")
	fmt.Println("2.CSV")
	fmt.Scan(&num)
	for {
		if num == 1 {
			saveJSON(tasks)
			break
		} else if num == 2 {
			saveCSV(tasks)
			break
		} else {
			fmt.Println("Введено не корректное значение", num)
			continue
		}
	}
}

func saveJSON(tasks []Task) { //создается функция принимающая переменную с типом значения срез контактов структуры
	file, err := os.Create("task.json") //создаем новый файл
	if err != nil {
		fmt.Println("Ошибка сохранения:", err)
	}
	defer file.Close() //отложенное закрытие

	encoder := json.NewEncoder(file)       //создаем новый объект для записи в джейсон
	encoder.SetIndent("", "  ")            //красивый вывод с отступами
	encoder.Encode(tasks)                  //записывает структуру в файл
	fmt.Println("✅ Сохранено в task.json") //выводит строку (...) успешно
}

func saveCSV(tasks []Task) {
	file, err := os.Create("task.csv") //создает новый файл ссв
	if err != nil {
		fmt.Println("Операция закончилась ошибкой: ", err)
		return
	}

	defer file.Close() //отложенное закрытие файла

	file.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(file) //создаёт объект для записи таблицы в файл
	writer.Comma = ';'

	defer writer.Flush() // гарантированный сброс буфера Писатель хранит данные в памяти для скорости. Flush() записывает их в файл. defer гарантирует, что это произойдёт даже при ошибке.

	writer.Write([]string{"ID", "Задача", "Выполнена или нет", "Степень важности"}) // Заголовки
	for _, t := range tasks {                                                       //пройди по всем аргументам
		writer.Write([]string{
			strconv.Itoa(t.ID),
			t.Text,
			strconv.FormatBool(t.Done),
			t.Priority,
		}) //разложи каждый в соответствущую строку
	}
	fmt.Println("✅ Сохранено в task.csv") //вывод текста ()успешно
}
