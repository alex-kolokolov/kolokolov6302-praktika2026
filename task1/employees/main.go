package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Employee struct {
	Name     string
	Age      int
	Position string
	Salary   int
}

var commands = `
1 - Добавить нового сотрудника
2 - Удалить сотрудника
3 - Вывести список сотрудников
4 - Выйти из программы
`

func main() {
	const size = 512
	empls := [size]*Employee{}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print(commands)

		cmd := readInt(scanner, "Введите команду: ")

		switch cmd {
		case 1:
			empl := new(Employee)

			empl.Name = readText(scanner, "Имя: ")
			empl.Age = readInt(scanner, "Возраст: ")
			empl.Position = readText(scanner, "Позиция: ")
			empl.Salary = readInt(scanner, "Зарплата: ")

			added := false

			for i := 0; i < size; i++ {
				if empls[i] == nil {
					empls[i] = empl
					added = true
					fmt.Println("Сотрудник добавлен")
					break
				}
			}

			if !added {
				fmt.Println("Нельзя добавить сотрудника: массив заполнен")
			}

		case 2:
			printEmployees(empls)

			index := readInt(scanner, "Введите номер сотрудника для удаления: ")

			if index < 0 || index >= size {
				fmt.Println("Некорректный номер")
				break
			}

			if empls[index] == nil {
				fmt.Println("Сотрудника с таким номером нет")
				break
			}

			empls[index] = nil
			fmt.Println("Сотрудник удалён")

		case 3:
			printEmployees(empls)

		case 4:
			fmt.Println("Выход из программы")
			return

		default:
			fmt.Println("Неизвестная команда")
		}
	}
}

func readText(scanner *bufio.Scanner, message string) string {
	for {
		fmt.Print(message)

		if scanner.Scan() {
			text := strings.TrimSpace(scanner.Text())

			if text != "" {
				return text
			}
		}

		fmt.Println("Строка не должна быть пустой")
	}
}

func readInt(scanner *bufio.Scanner, message string) int {
	for {
		fmt.Print(message)

		if scanner.Scan() {
			text := strings.TrimSpace(scanner.Text())

			number, err := strconv.Atoi(text)

			if err == nil {
				return number
			}
		}

		fmt.Println("Введите число")
	}
}

func printEmployees(empls [512]*Employee) {
	hasEmployees := false

	fmt.Println("Список сотрудников:")

	for i := 0; i < len(empls); i++ {
		if empls[i] != nil {
			fmt.Printf(
				"%d - Имя: %s, возраст: %d, позиция: %s, зарплата: %d\n",
				i,
				empls[i].Name,
				empls[i].Age,
				empls[i].Position,
				empls[i].Salary,
			)

			hasEmployees = true
		}
	}

	if !hasEmployees {
		fmt.Println("Список сотрудников пуст")
	}
}
