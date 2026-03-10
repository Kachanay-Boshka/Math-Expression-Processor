package pipeline

import (
	"fmt"
	"regexp"
	"sync"
)

// FilterExpressions фильтрует строки, оставляя только математические выражения.
// Параметры:
// - wg: указатель на WaitGroup для синхронизации
// - in: канал входных строк
// Возвращает:
// - канал строк, содержащих только валидные выражения вида "5+4=?"
// Особенности:
// - поддерживаются целые и дробные числа
// - поддерживаются операции +, -, *, /
func FilterExpressions(wg *sync.WaitGroup, in <-chan string) <-chan string {
	out := make(chan string)

	reg, err := regexp.Compile(`[0-9]+(?:\.[0-9]+)?[+/*-][0-9]+(?:\.[0-9]+)?=[?]`)
	if err != nil {
		panic(fmt.Sprintf("Ошибка в регулярном выражении: %v", err))
	}

	wg.Add(1)
	go func() {
		defer func() {
			close(out)
			wg.Done()
		}()

		for line := range in {
			matches := reg.FindAllString(line, -1)
			for _, match := range matches {
				out <- match
			}
		}
	}()

	return out
}
