package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates a slice of the given size filled with
// random positive integers. For a non-positive size it returns an empty slice.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	elements := make([]int, size)
	for i := range elements {
		// rand.Intn returns a value in [0, n), so +1 makes it strictly positive
		// without overflowing.
		elements[i] = rand.Intn(math.MaxInt) + 1
	}

	return elements
}

// maximum returns the maximum element of the slice.
// For an empty slice it returns 0.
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

// maxChunks returns the maximum element of the slice, searching for it
// concurrently in CHUNKS parts of the slice. For an empty slice it returns 0.
func maxChunks(data []int) int {
	// Splitting makes no sense when there are fewer elements than chunks:
	// chunk size would be 0.
	if len(data) < CHUNKS {
		return maximum(data)
	}

	chunkSize := len(data) / CHUNKS
	chunkMaximums := make([]int, CHUNKS)

	var wg sync.WaitGroup
	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		// The last chunk takes the remainder when len(data) is not divisible by CHUNKS.
		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)
		go func(chunkIndex int, chunk []int) {
			defer wg.Done()
			// Every goroutine writes only to its own index, so no mutex is needed.
			chunkMaximums[chunkIndex] = maximum(chunk)
		}(i, data[start:end])
	}
	wg.Wait()

	return maximum(chunkMaximums)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	maxValue := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d μs\n", maxValue, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	maxValue = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d μs\n", maxValue, elapsed)
}
