package main

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrEmptyRoman      = errors.New("римское число не указано")
	ErrInvalidSymbol   = errors.New("римское число содержит недопустимый символ")
	ErrInvalidRoman    = errors.New("некорректная римская запись")
	ErrRomanOutOfRange = errors.New("римское число вне допустимого диапазона")
)

var romanValues = map[byte]int{
	'I': 1,
	'V': 5,
	'X': 10,
	'L': 50,
	'C': 100,
	'D': 500,
	'M': 1000,
}

func RomanToArabic(roman string) (int, error) {
	roman = strings.ToUpper(strings.TrimSpace(roman))
	if roman == "" {
		return 0, ErrEmptyRoman
	}

	total := 0
	repeatCount := 1

	for i := 0; i < len(roman); i++ {
		currentSymbol := roman[i]

		current, ok := romanValues[currentSymbol]
		if !ok {
			return 0, ErrInvalidSymbol
		}

		// Проверка повторений
		if i > 0 && roman[i] == roman[i-1] {
			repeatCount++

			if currentSymbol == 'V' || currentSymbol == 'L' || currentSymbol == 'D' {
				return 0, ErrInvalidRoman
			}

			if repeatCount > 3 {
				return 0, ErrInvalidRoman
			}
		} else {
			repeatCount = 1
		}

		if i+1 < len(roman) {
			nextSymbol := roman[i+1]
			next, ok := romanValues[nextSymbol]
			if !ok {
				return 0, ErrInvalidSymbol
			}
			if current < next {
				if repeatCount > 1 {
					return 0, ErrInvalidRoman
				}
				if !isValidSubtraction(currentSymbol, nextSymbol) {
					return 0, ErrInvalidRoman
				}
				total -= current
				continue
			}
		}
		total += current
	}

	if total < 1 || total > 3999 {
		return 0, ErrRomanOutOfRange
	}

	return total, nil
}

func isValidSubtraction(current byte, next byte) bool {
	switch current {
	case 'I':
		return next == 'V' || next == 'X'
	case 'X':
		return next == 'L' || next == 'C'
	case 'C':
		return next == 'D' || next == 'M'
	default:
		return false
	}
}

func main() {
	examples := []string{"III", "IV", "IX", "LVIII", "MCMXCIV", "XIвIA", "MMMM", "IC"}

	for _, roman := range examples {
		arabic, err := RomanToArabic(roman)
		if err != nil {
			fmt.Println(roman, "error:", err)
			continue
		}

		fmt.Println(roman, "=", arabic)
	}
}
