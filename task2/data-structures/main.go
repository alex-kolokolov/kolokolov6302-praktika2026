package main

import (
	"fmt"

	"kolokolov6302-praktika2026/task2/data-structures/queue"
	"kolokolov6302-praktika2026/task2/data-structures/singly"
	"kolokolov6302-praktika2026/task2/data-structures/stack"
)

func main() {
	fmt.Println("Проверка стека:")
	st := stack.NewStack(3)
	stack.Push(st, 10)
	stack.Push(st, 20)
	stack.Push(st, 30)

	value, _ := stack.Pop(st)
	fmt.Println("Из стека извлечено:", value)

	value, _ = stack.Peek(st)
	fmt.Println("Верхний элемент стека:", value)

	fmt.Println()

	fmt.Println("Проверка очереди:")
	q := queue.NewQueue(3)
	queue.Push(q, "первый")
	queue.Push(q, "второй")
	queue.Push(q, "третий")

	value, _ = queue.Pop(q)
	fmt.Println("Из очереди извлечено:", value)

	value, _ = queue.Pop(q)
	fmt.Println("Из очереди извлечено:", value)

	fmt.Println()

	fmt.Println("Проверка односвязного списка:")
	list := singly.NewSinglyLinkedList()
	singly.Add(list, "Алексей")
	singly.Add(list, "Иван")
	singly.Add(list, "Мария")

	fmt.Println("Все элементы списка:", singly.Values(list))

	value, _ = singly.Get(list, 1)
	fmt.Println("Элемент с индексом 1:", value)

	singly.Remove(list, 1)
	fmt.Println("После удаления:", singly.Values(list))
}
