// Pamir Ali Koc 260ADM044
// Resources used: Claude (Anthropic, Claude Opus 5.5), link: https://claude.ai/share/2aa9c317-8637-4cda-8427-18d43eab1d2b ; A Tour of Go (go.dev/tour); assignment text (sync.WaitGroup and strings/strconv hints). Each function says who wrote it.

package main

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
// Written by me (Pamir). AI (Claude) only gave a hint: prompt "how do I compute
// ceil(sqrt(n)) with at least 4", answer: "start with k := 0, loop while k*k < n,
// then use 4 if k is smaller". Link: see line 2.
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
func SplitChunks(nums []int, k int) [][]int {
	// TODO
	return nil
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
//
// Written together: the AI (Claude) gave the skeleton (result slice, the two
// indexes i and j, and adding the rest at the end). Link: see line 2.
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
func MergeAll(chunks [][]int) []int {
	// TODO
	return nil
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// TODO
	return nil
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// TODO
	return nil, nil
}
