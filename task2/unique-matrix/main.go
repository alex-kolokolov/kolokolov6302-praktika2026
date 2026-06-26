package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func FillUniqueMatrix(rows, cols, min, max int) ([][]int, error) {
	if rows <= 0 || cols <= 0 {
		return nil, errors.New("число строк и столбцов должно быть положительным")
	}

	if max < min {
		return nil, errors.New("максимальное значение должно быть больше или равно минимального")
	}

	need := rows * cols
	available := max - min + 1

	if available < need {
		return nil, errors.New("диапазон слишком мал для заполнения уникальными числами")
	}

	numbers := make([]int, 0, available)

	for value := min; value <= max; value++ {
		numbers = append(numbers, value)
	}

	rand.Shuffle(len(numbers), func(i, j int) {
		numbers[i], numbers[j] = numbers[j], numbers[i]
	})

	matrix := make([][]int, rows)
	for i := range matrix {
		matrix[i] = numbers[i*cols : (i+1)*cols]
	}

	return matrix, nil
}

func main() {
	matrix, err := FillUniqueMatrix(3, 4, 1, 100)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	for _, row := range matrix {
		fmt.Println(row)
	}
}
