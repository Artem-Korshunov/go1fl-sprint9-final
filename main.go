package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random positive elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)

	for i := range data {
		data[i] = rand.Intn(1_000_000) + 1
	}

	return data
}

// maximum returns the maximum number in a slice.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]

	for _, value := range data[1:] {
		if value > maxValue {
			maxValue = value
		}
	}

	return maxValue
}

// maxChunks returns the maximum number using goroutines.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValues := make([]int, CHUNKS)

	var wg sync.WaitGroup

	chunkSize := len(data) / CHUNKS
	remainder := len(data) % CHUNKS

	start := 0

	for i := 0; i < CHUNKS; i++ {
		currentChunkSize := chunkSize

		// Распределяем остаток между первыми срезами.
		if i < remainder {
			currentChunkSize++
		}

		end := start + currentChunkSize
		chunk := data[start:end]

		wg.Add(1)

		go func(index int, part []int) {
			defer wg.Done()

			// Если срез пустой, записываем любое
			// существующее значение исходного слайса.
			if len(part) == 0 {
				maxValues[index] = data[0]
				return
			}

			maxValues[index] = maximum(part)
		}(i, chunk)

		start = end
	}

	// Ожидаем завершения всех горутин.
	wg.Wait()

	// Находим максимум среди восьми максимумов.
	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	maxValue := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf(
		"Максимальное значение элемента: %d\nВремя поиска: %d мкс\n",
		maxValue,
		elapsed,
	)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	start = time.Now()
	maxValue = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf(
		"Максимальное значение элемента: %d\nВремя поиска: %d мкс\n",
		maxValue,
		elapsed,
	)
}
