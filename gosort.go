// Pamir Ali Koc 260ADM044
// Resources used: Claude (Anthropic, Claude Opus 5.5), link: https://claude.ai/share/2aa9c317-8637-4cda-8427-18d43eab1d2b ; A Tour of Go (go.dev/tour); assignment text (sync.WaitGroup and strings/strconv hints). Each function says who wrote it.

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "PamirAli"
	StudentSurname = "Koc"
	StudentID      = "260ADM044"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
//
// Written by me (Pamir). AI (Claude) only gave a hint in the chat: "start with
// k := 0, loop while k*k < n, then use 4 if k is smaller". Link: see line 2.
// My own idea: start the counter at 4, so no extra "at least 4" check is needed.
func ChunkCount(n int) int {
	count := 4
	for count*count < n {
		count++
	}
	return count
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
//
// Written by the AI (Claude), prompt: the assignment text. Link: see line 2.
// The first len(nums)%k chunks get one extra number, so the sizes differ by at
// most 1 and the larger chunks come first. The chunks are sub-slices of nums.
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		k = 1
	}
	chunks := make([][]int, k)
	base := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		end := start + size
		// The third index limits the capacity, so appending to one chunk
		// can never overwrite the next chunk.
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
//
// Written together: the AI (Claude) gave the skeleton (result slice, the two
// indexes i and j, and adding the rest at the end). Prompt: "do it like last
// time, I want to do some parts myself, ask me" (in Turkish). Link: see line 2.
// The comparison inside the loop was written by me (Pamir).
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0 // i: position in a, j: position in b

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	// One slice is finished; add the rest of the other one.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
//
// Written by the AI (Claude), prompt: the assignment text. Link: see line 2.
// Neighbours are merged in pairs (1+2, 3+4, ...) with MergeTwo, again and again,
// until one slice is left. That takes about log2(k) rounds instead of k.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	level := chunks
	for len(level) > 1 {
		next := make([][]int, 0, (len(level)+1)/2)
		for i := 0; i < len(level); i += 2 {
			if i+1 < len(level) {
				next = append(next, MergeTwo(level[i], level[i+1]))
			} else {
				next = append(next, level[i]) // odd one out waits for the next round
			}
		}
		level = next
	}
	// Merging with an empty slice returns a new slice, so the result never
	// shares memory with the input chunks.
	return MergeTwo(level[0], nil)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
//
// Written by the AI (Claude), prompt: the assignment text. Link: see line 2.
// Uses the sync.WaitGroup example from section 6 of the assignment.
// Every goroutine works on a different chunk, so there is no data race.
//
// Explained by me (Pamir): I have several pieces to sort. I give every piece to
// a separate job so they are sorted in parallel (go func). Every job reports
// when it is finished (wg.Done), and I wait until all pieces are finished
// (wg.Wait).
// Without wg.Wait() the function could return before the sorting goroutines
// are finished, so the caller would go on while the chunks are still being
// sorted. There is no data race because every goroutine works on its own
// chunk; no chunk is given to two goroutines, so they never change the same
// numbers.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // before starting the goroutine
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
//
// Written by the AI (Claude), prompt: the assignment text. Link: see line 2.
// Works on a copy: the chunks are sub-slices, so sorting them would change nums.
func ConcurrentSort(nums []int) []int {
	work := make([]int, len(nums))
	copy(work, nums)

	chunks := SplitChunks(work, ChunkCount(len(work)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
//
// Written by the AI (Claude), prompt: the assignment text. Link: see line 2.
// Uses the strings/strconv hints from section 6 of the assignment.
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		s := strings.TrimSpace(line) // removes spaces, tabs and \r
		if s == "" {
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, s)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
