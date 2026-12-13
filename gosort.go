// Demirkan Aktosun 241ADB124
// Resources used: Claude AI (https://claude.ai/share/39eec620-20c6-40c0-89ca-070b1d067d52)
// AI (Claude): helped explain and implement the assignment functions.
// A Tour of Go: https://go.dev/tour

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Demirkan"
	StudentSurname = "Aktosun"
	StudentID      = "241ADB124"
)

// AI (Claude): help with the ChunkCount implementation.
// Grade 4: calculate the number of chunks.
func ChunkCount(n int) int {
	root := math.Sqrt(float64(n))
	k := int(math.Ceil(root))

	if k < 4 {
		return 4
	}

	return k
}

// AI (Claude): help with splitting the numbers into chunks.
// Grade 5: split numbers into k chunks.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)

	base := len(nums) / k
	extra := len(nums) % k

	start := 0

	for i := 0; i < k; i++ {
		size := base

		if i < extra {
			size++
		}

		chunks[i] = nums[start : start+size]
		start += size
	}

	return chunks
}

// AI (Claude): help with the merge algorithm.
// Grade 6: merge two sorted slices.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))

	i := 0
	j := 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// AI (Claude): help with merging multiple chunks.
// Grade 7: merge all sorted chunks.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	current := chunks

	for len(current) > 1 {
		next := [][]int{}

		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				merged := MergeTwo(current[i], current[i+1])
				next = append(next, merged)
			} else {
				next = append(next, current[i])
			}
		}

		current = next
	}

	return MergeTwo(current[0], nil)
}

// AI (Claude): help with goroutines and WaitGroup.
// Grade 8: sort every chunk concurrently.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

// AI (Claude): help connecting the sorting functions.
// Grade 9: sort the complete list concurrently.
func ConcurrentSort(nums []int) []int {
	data := make([]int, len(nums))
	copy(data, nums)

	k := ChunkCount(len(data))

	chunks := SplitChunks(data, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// AI (Claude): help with reading and parsing text.
// Grade 10: read integers from text.
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}

	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = strings.Trim(line, " \t\r")

		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)

		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		nums = append(nums, n)
	}

	return nums, nil
}
