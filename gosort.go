// Bengt Bucker 260ADM047
// Resources used:
// - https://go.dev/doc/ (used for everything)
// - GitHub Copilot in VS Code (used for autocompletion and commit messages, no chat)
// - GitHub Copilot in VS Code (used for code reviews, marked below, no chat)
// - Mistral Vibe Fast (used for Go Routine explanation, https://chat.mistral.ai/work/11ca965e-8a74-427f-b295-ff2173424b1c)

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Bengt"
	StudentSurname = "Bucker"
	StudentID      = "260ADM047"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	n := len(nums)
	size := n / k
	rest := n % k

	chunks := make([][]int, k)
	start := 0

	for i := 0; i < k; i++ {
		end := start + size
		if i < rest {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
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

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// My first idea was to merge the chunks one by one:
//
//	result := []int{}
//	for _, c := range chunks {
//	    result = MergeTwo(result, c)
//	}
//
// Copilot pointed out that merging in pairs repeatedly is more efficient than merging one by one.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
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

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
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

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
// GitHub Copilot: Copy nums first because chunks are sub-slices that share memory with it
func ConcurrentSort(nums []int) []int {
	work := make([]int, len(nums))
	copy(work, nums)

	k := ChunkCount(len(work))
	chunks := SplitChunks(work, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid number on line %d: %v", i+1, err)
		}
		nums = append(nums, num)
	}
	return nums, nil
}
