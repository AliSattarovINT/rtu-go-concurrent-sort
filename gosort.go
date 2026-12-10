// Ali Sattarov 251ADB063
// Resources used: RTU lab instructions (https://estudijas.rtu.lv/mod/assign/view.php?id=7114463); see accompanying resources PDF.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Ali"
	StudentSurname = "Sattarov"
	StudentID      = "251ADB063"
)

func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	count := int(math.Ceil(math.Sqrt(float64(n))))
	// Correct possible rounding for very large integers.
	if uint64(count)*uint64(count) < uint64(n) {
		count++
	}
	return count
}

// RTU lab, section 3: distribute the remainder among the first chunks.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// RTU lab, section 3: take the smaller front element from the sorted slices.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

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

// RTU lab, section 3: use MergeTwo. Merging in pairs handles large inputs efficiently.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}

	for len(chunks) > 1 {
		next := make([][]int, 0, (len(chunks)+1)/2)
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i])
			}
		}
		chunks = next
	}
	return MergeTwo(chunks[0], nil)
}

// RTU lab, section 6: sync.WaitGroup example.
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

// RTU lab, section 6: copy the input so that sorting does not change it.
func ConcurrentSort(nums []int) []int {
	numbers := make([]int, len(nums))
	copy(numbers, nums)

	chunks := SplitChunks(numbers, ChunkCount(len(numbers)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// RTU lab, section 6: strings.Split, strings.TrimSpace, strconv.Atoi and fmt.Errorf.
func ParseNumbers(text string) ([]int, error) {
	var numbers []int
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, n)
	}
	return numbers, nil
}
