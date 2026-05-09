package main

import (
	"fmt"
	"math/rand"
	"sync"
	//"sync/atomic"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		fmt.Println("Size must be greater than 0")
		return nil
	}
	
	numbers:= make([]int, size)
	for i := range numbers {
    numbers[i] = rand.Int()
}

	return numbers
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		fmt.Println("Data slice is empty")
		return 0
	}
	max := data[0]
	for _, v := range data {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		fmt.Println("Data slice is empty")
		return 0
	}

	var wg sync.WaitGroup
	sliceMaxNumbers := make([]int, CHUNKS)
	dataLen := len(data)
	chunkSize := dataLen / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = dataLen
		}
		
		go func(chunk []int) {
			defer wg.Done()
			sliceMaxNumbers[i] = maximum(chunk)
	}(data[start:end])
}
wg.Wait()
	
	return maximum(sliceMaxNumbers)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
