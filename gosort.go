// DzoannaSarlote Akselrode 251RDC072
// Resources used: Claude (Anthropic), AI chat, link: CHAT_LINK; A Tour of Go, https://go.dev/tour/

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "DzoannaSarlote"
	StudentSurname = "Akselrode"
	StudentID      = "251RDC072"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (Claude, Anthropic): prompt "I am a second-year student learning Go through A Tour of Go (https://go.dev/tour/)." Link: CHAT_LINK
// Claude wrote this function from the assignment text.
func ChunkCount(n int) int {
	k := 4
	for k*k < n {
		k++
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// AI (Claude, Anthropic): prompt "I am a second-year student learning Go through A Tour of Go (https://go.dev/tour/)." Link: CHAT_LINK
// Claude wrote this function from the assignment text.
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
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// AI (Claude, Anthropic): prompt "I am a second-year student learning Go through A Tour of Go (https://go.dev/tour/)." Link: CHAT_LINK
// Claude wrote this function from the assignment text.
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
// AI (Claude, Anthropic): prompt "I am a second-year student learning Go through A Tour of Go (https://go.dev/tour/)." Link: CHAT_LINK
// Claude wrote this function from the assignment text.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	// Merge the chunks in pairs, round after round, until one is left.
	for len(chunks) > 1 {
		var next [][]int
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i])
			}
		}
		chunks = next
	}
	return chunks[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (Claude, Anthropic): prompt "I am a second-year student learning Go through A Tour of Go (https://go.dev/tour/)." Link: CHAT_LINK
// Claude wrote this function using the WaitGroup example from the assignment.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(c)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
// AI (Claude, Anthropic): prompt "I am a second-year student learning Go through A Tour of Go (https://go.dev/tour/)." Link: CHAT_LINK
// Claude wrote this function from the assignment text.
func ConcurrentSort(nums []int) []int {
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)
	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (Claude, Anthropic): prompt "I am a second-year student learning Go through A Tour of Go (https://go.dev/tour/)." Link: CHAT_LINK
// Claude wrote this function from the assignment text.
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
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
