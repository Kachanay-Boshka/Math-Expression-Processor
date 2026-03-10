package main

import (
	"math-expr-processor/internal/pipeline"
	"sync"
)

func main() {
	inputFile := "input.txt"
	outputFile := "output.txt"

	var wg = &sync.WaitGroup{}

	ch1 := pipeline.ReadData(wg, inputFile)
	ch2 := pipeline.FilterExpressions(wg, ch1)
	ch3 := pipeline.CalculateResults(wg, ch2)
	pipeline.WriteResults(wg, outputFile, ch3)

	wg.Wait()
}
