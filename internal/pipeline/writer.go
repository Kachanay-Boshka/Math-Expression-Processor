package pipeline

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

// WriteResults записывает строки из канала в указанный файл.
// Параметры:
// - wg: указатель на WaitGroup
// - filename: имя файла для записи
// - in: канал строк для записи
// Особенности:
// - файл создаётся, если не существует
// - файл очищается перед записью
// - используется буферизированная запись
func WriteResults(wg *sync.WaitGroup, filename string, in <-chan string) {
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		panic(fmt.Sprintf("Не удалось открыть файл для записи %s: %v", filename, err))
	}

	writer := bufio.NewWriter(file)

	wg.Add(1)
	go func() {
		defer func() {
			writer.Flush()
			file.Close()
			wg.Done()
		}()

		for result := range in {
			if _, err := writer.WriteString(result); err != nil {
				fmt.Printf("Ошибка при записи: %v\n", err)
			}
		}
	}()
}
