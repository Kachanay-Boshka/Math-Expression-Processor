package pipeline

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

// ReadData читает данные из файла построчно и отправляет их в канал.
// Параметры:
// - wg: указатель на WaitGroup для синхронизации горутин
// - filename: имя файла для чтения
// Возвращает:
// - канал строк (<-chan string), из которого можно читать строки файла
// Особенности:
// - пробелы и символы перевода строки обрезаются
// - пустые строки игнорируются
func ReadData(wg *sync.WaitGroup, filename string) <-chan string {

	ch := make(chan string)

	file, err := os.Open(filename)
	if err != nil {
		panic(fmt.Sprintf("Не удалось открыть файл %s: %v", filename, err))
	}

	wg.Add(1)

	go func() {
		defer func() {
			close(ch)
			file.Close()
			wg.Done()
		}()

		reader := bufio.NewReader(file)

		for {
			line, err := reader.ReadString('\n')
			line = strings.TrimSpace(line)

			if line != "" {
				ch <- line
			}

			if err != nil {
				if err == io.EOF {
					break
				}
				panic(fmt.Sprintf("Ошибка при чтении файла: %v", err))
			}
		}
	}()
	return ch
}
