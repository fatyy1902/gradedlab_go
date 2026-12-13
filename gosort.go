// Sokhna GUEYE 260ADB182
// Resources used: AI Chat GPT and https://go.dev/tour/
package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Sokhna"
	StudentSurname = "GUEYE"
	StudentID      = "260ADB182"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// TODO
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		return 4
	}
	return k

}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
// AI (Chat GPT): helped structure index/remainder splitting so larger chunks
// come first and capped slice capacity ([start:end:end]) to avoid shared-array aliasing.
func SplitChunks(nums []int, k int) [][]int {
	// TODO
	chunks := make([][]int, k)
	base := len(nums) / k
	rem := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < rem {
			size++
		}
		chunks[i] = nums[start : start+size : start+size]
		start += size
	}
	return chunks

}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	// TODO
	res := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			res = append(res, a[i])
			i++
		} else {
			res = append(res, b[j])
			j++
		}
	}
	res = append(res, a[i:]...)
	res = append(res, b[j:]...)
	return res

}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	// TODO
	res := []int{}
	for _, c := range chunks {
		res = MergeTwo(res, c)
	}
	return res

}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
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
func ConcurrentSort(nums []int) []int {
	// TODO
	cp := make([]int, len(nums))
	copy(cp, nums)
	chunks := SplitChunks(cp, ChunkCount(len(cp)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)

}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (ChatGPT): suggested tracking the original 1-based line index before
// trimming whitespace so error messages report accurate line numbers.
func ParseNumbers(text string) ([]int, error) {
	// TODO
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		v, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, v)
	}
	return nums, nil

}
