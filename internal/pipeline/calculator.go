package pipeline

import (
	"fmt"
	"strconv"
	"sync"
)

// CalculateResults вычисляет результат математических выражений.
// Параметры:
// - wg: указатель на WaitGroup
// - in: канал с выражениями вида "5+4=?"
// Возвращает:
// - канал строк с результатами вида "5+4=9\n"
// Особенности:
// - поддерживаются операции +, -, *, /
// - деление на 0 игнорируется
func CalculateResults(wg *sync.WaitGroup, in <-chan string) <-chan string {
	out := make(chan string)

	wg.Add(1)
	go func() {
		defer func() {
			close(out)
			wg.Done()
		}()

		for expr := range in {
			operatorPos := -1
			var operator byte

			for i := 0; i < len(expr); i++ {
				if expr[i] == '+' || expr[i] == '-' || expr[i] == '*' || expr[i] == '/' {
					operatorPos = i
					operator = expr[i]
					break
				}
			}

			if operatorPos == -1 {
				continue
			}

			num1, err1 := strconv.ParseFloat(expr[:operatorPos], 64)
			num2, err2 := strconv.ParseFloat(expr[operatorPos+1:len(expr)-2], 64) // -2 чтобы убрать "=?"

			if err1 != nil || err2 != nil {
				continue
			}

			var result float64
			switch operator {
			case '+':
				result = num1 + num2
			case '-':
				result = num1 - num2
			case '*':
				result = num1 * num2
			case '/':
				if num2 == 0 {
					continue
				}
				result = num1 / num2
			default:
				continue
			}

			out <- fmt.Sprintf("%v%v%v=%v\n", num1, string(operator), num2, result)
		}
	}()

	return out
}
