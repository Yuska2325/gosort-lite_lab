// Yusif Gahramanli 251ADB086
// Resources used: https://share.gemini.google/Wuzr6wTf4VQ1; https://go.dev/tour/basics/13; https://go.dev/tour/flowcontrol/7; https://go.dev/tour/moretypes/7; https://go.dev/tour/flowcontrol/1; https://go.dev/tour/moretypes/15; https://go.dev/tour/moretypes/13; https://go.dev/wiki/SliceTricks; https://share.gemini.google/KTak0XMsvu1R; https://claude.ai/share/eaf57540-094c-4e8e-acd9-d5cf56e76e6e; assignment text (section 6)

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
	StudentName    = "Yusif"
	StudentSurname = "Gahramanli"
	StudentID      = "251ADB086"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
//Used:https://claude.ai/share/eaf57540-094c-4e8e-acd9-d5cf56e76e6e. Prompt: "I uploaded a ZIP file with my Go programming assignment.
//I want you to help me understand how to solve the tasks step by step. Please act as a tutor, not as someone who writes the code for me.
//For each function, I want you to:
//1. Explain the algorithm step by step using simple language or pseudocode.
//2. Explain why each step is needed and what Go concepts are involved.
//3. Point out possible edge cases and things I should be careful about.
//4. Suggest some test cases I can use to check my implementation.
//Please follow these rules:
//Don't write any Go code for me.
//Don't give me code snippets or complete solutions.
//Let me implement everything myself.
//Don't assume that I already understand all Go concepts. Explain unfamiliar things when necessary.
//If a function uses another function, explain how they work together.
//Start with the first function only. After explaining it, wait for me to ask before moving on to the next one.
//My goal is to understand the logic and write the code on my own.
//Do not ask me questions or give me exercises at the end of your explanation. Instead, finish with a short summary of the key points I should remember when implementing the function.
//Let me decide when I am ready to move on to the next function. Do not continue automatically."
// I used the explanation of the square-root approach, the algorithm steps, Go concepts (math package and type conversion), edge cases, and test cases. The code is my own.

//Used: https://share.gemini.google/Wuzr6wTf4VQ1. Prompt: "ChunkCount(n int) int	How many chunks n numbers are split into: ceil(sqrt(n)), but never fewer than 4. Examples: 0 → 4, 10 → 4, 16 → 4, 17 → 5, 100 → 10, 101 → 11. What is chunkcount in go language and what is the main idea of solving this type of problem? Do not give me a code."
// I took the explained general idea (sqrt, ceil, minimum 4, int/float64 conversion); the code is mine.

//Used: https://go.dev/tour/basics/13. I took the idea of how to convert int to float64 and float64 to int.

//Used: https://share.gemini.google/KTak0XMsvu1R. Prompt: " in go language, how can we find square root of float64 numbers, if we have only one variable? Do not give me a code."; "How can we use math.Ceil, if we have only one variable? Do not give me a code."
//I took the idea of how to use sqrt and ceil with one variable.
//Used: https://go.dev/tour/flowcontrol/7. I took the idea of using if and else statement in go language.

// Used: https://share.gemini.google/KTak0XMsvu1R. Prompt: "how to use return statement inside of an else statement if math.Ceil and math.Sqrt are outside of an if and else ?  Do not give me a code"
// I took the idea of using return inside of an else  statement in go language.
func ChunkCount(n int) int {
	f := float64(n)
	f = math.Sqrt(f)
	f = math.Ceil(f)
	n = int(f)
	if n < 4 {
		return 4
	} else {
		return n
	}
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
//Used:https://claude.ai/share/eaf57540-094c-4e8e-acd9-d5cf56e76e6e. Prompt: "I've finished reviewing Function 1 (`ChunkCount`).
//Now let's move on to Function 2: `SplitChunks(nums []int, k int)` (Grade 5).
//Please follow the same explanation format and rules as before:
//Explain the purpose of the function.
//Give me a step-by-step algorithm or pseudocode.
//Explain the relevant Go concepts.
//Cover important edge cases and common mistakes.
//Suggest test cases.
//Explain how this function relates to the other functions in the assignment.
//Remember, don't write any Go code or code snippets. I want to implement everything myself.
//Don't ask me questions or give me exercises at the end. Finish with a short summary and wait for me to request the next function."
//I used the step-by-step explanation of algorithm, including base size and remainder, distributing extra elements to the first chunks, using start and end positions for slicing, slices of slices, integer division, modulo, and subslicing.
//I also used the explanations of edge cases, memory sharing between slices, and how SplitChunks connects to other functions.
//The code is my own.

//Used: https://share.gemini.google/Wuzr6wTf4VQ1. Prompt: "SplitChunks(nums []int, k int) [][]int	Split nums into exactly k chunks (k ≥ 1). Keep the original order. Sizes differ by at most 1, and the larger chunks come first. If there are fewer numbers than chunks, some chunks are empty. 10 numbers, k = 4 → sizes 3, 3, 2, 2. 2 numbers, k = 4 → sizes 1, 1, 0, 0. What is splitchunks in go language and what is the main idea of solving this type of problem? Do not give me a code."
// I took the explained general idea and giving +1 extra item to the first remainder chunks; the code is mine.

//Used: https://go.dev/tour/moretypes/7. I took the idea of what is slices and what is the function of them in go language.

//Used: https://share.gemini.google/KTak0XMsvu1R. Prompt: "how to declare an empty int variable in go language? Do not give me a code."
// I took the idea of how to declare an empty int variable.

//Used: https://go.dev/tour/flowcontrol/1. I took the idea of how to use for statement.

//Used: https://share.gemini.google/Wuzr6wTf4VQ1. Prompt: "How can we write inside of for loop in this type of questions? Do not give me any code."
// I took the idea of how to fill inside of for loop this type of question.

//Used: https://go.dev/tour/moretypes/15. I took the idea of how to use append in slices.

func SplitChunks(nums []int, k int) [][]int {
	baseSize := len(nums) / k
	remainder := len(nums) % k
	start := 0
	var result [][]int
	for i := 0; i < k; i++ {
		size := baseSize
		if i < remainder {
			size += 1
		}
		result = append(result, nums[start:start+size])
		start += size
	}
	return result
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
//Used: https://claude.ai/share/eaf57540-094c-4e8e-acd9-d5cf56e76e6e. Prompt: "I've finished reviewing Function 2 (`SplitChunks`).Now let's move on to Function 3: MergeTwo(a, b []int) []int (Grade 6).
//Please follow the same explanation format and rules as before:
//Explain the purpose of the function.
//Give me a step-by-step algorithm or pseudocode.
//Explain the relevant Go concepts.
//Cover important edge cases and common mistakes.
//Suggest test cases.
//Explain how this function relates to the other functions in the assignment.
//Remember, don't write any Go code or code snippets. I want to implement everything myself.
//Don't ask me questions or give me exercises at the end. Finish with a short summary and wait for me to request the next function."
// I used the step-by-step explanation of algorithm, the two-index merging algorithm, comparing elements from both sorted slices, handling remaining elements, creating a new result slice, and the relevant Go slice concepts. The code is my own.

//Used:https://share.gemini.google/Wuzr6wTf4VQ1. Prompt: "MergeTwo(a, b []int) []int	Merge two sorted slices into one new sorted slice. Walk both slices with two indexes, always taking the smaller front element. Do not change a or b.[1 3 5] + [2 4] → [1 2 3 4 5]
// What is the main idea of solving this type of problem? Do not give me a code.
// Please explain in simple terms:
// How the two-index approach works.
// How to decide which element to take at each step.
// What happens when one slice runs out of elements.
// How to handle empty slices.
// Why the original slices should remain unchanged."
//I took the explanation of the two-index approach, comparing elements, handling remaining elements, empty slices, appending a whole slice with "..." and keeping the original slices unchanged. The code is my own.

//Used: https://go.dev/tour/moretypes/13. I took the idea of how to create a slice with make.

// Used: https://share.gemini.google/KTak0XMsvu1R. Prompt: "How to compare two variables in go language. Explain this without showing the code."
// I used for how to compare two variables.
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

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
//Used:https://claude.ai/share/eaf57540-094c-4e8e-acd9-d5cf56e76e6e. Prompt:"I've finished reviewing Function 3 (`MergeTwo`).
//Now let's move on to Function 4: MergeAll(chunks [][]int) []int (Grade 7).
//Please follow the same explanation format and rules as before:
//Explain the purpose of the function.
//Give me a step-by-step algorithm or pseudocode.
//Explain the relevant Go concepts.
//Cover important edge cases and common mistakes. Suggest test cases.
//Explain how this function relates to the other functions in the assignment.
//Remember, don't write any Go code or code snippets. I want to implement everything myself.
//Don't ask me questions or give me exercises at the end. Finish with a short summary and wait for me to request the next function."
// I used the step-by-step algorithm explanation, the accumulator approach, repeatedly merging chunks using MergeTwo, relevant Go concepts(range, blank identifier, variable reassignment, and slice handling), edge cases, performance considerations, and test cases.
// The code is my own.

// Used:https://share.gemini.google/Wuzr6wTf4VQ1. Prompt: "MergeAll(chunks [][]int) []int Merge any number of sorted chunks (some may be empty, or there may be none) into one sorted slice. Hint: use MergeTwo.
// What is the main idea of solving this type of problem? Please explain the step-by-step algorithm, how to use MergeTwo repeatedly, and how to handle empty chunks or no chunks.
// Do not provide any Go code or code snippets. Explain in simple terms."
// I used the explanation of the accumulator approach, repeatedly using MergeTwo, and handling empty chunks or no chunks.
func MergeAll(chunks [][]int) []int {
	result := make([]int, 0)
	for _, chunk := range chunks {
		result = MergeTwo(result, chunk)
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// Used: https://claude.ai/share/eaf57540-094c-4e8e-acd9-d5cf56e76e6e. Prompt: "I've finished reviewing Function 4 (`MergeAll`).
// Now let's move on to Function 5: SortChunks(chunks [][]int, sortFn func([]int)) (Grade 8).
// Please follow the same explanation format and rules as before:
// Explain the purpose of the function.
// Give me a step-by-step algorithm or pseudocode.
// Explain the relevant Go concepts.
// Cover important edge cases and common mistakes.
// Suggest test cases.
// Explain how this function relates to the other functions in the assignment.
// Remember, don't write any Go code or code snippets. I want to implement everything myself.
// Don't ask me questions or give me exercises at the end. Finish with a short summary and wait for me to request the next function."
// I used the step-by-step algorithm explanation, the use of goroutines and sync.WaitGroup, Go concepts (anonymous functions, defer, function parameters, and slice handling), edge cases, common mistakes, performance considerations, and test cases.
// Used: assignment text (section 6), the WaitGroup example. I copied its structure and adapted it for chunks and sortFn.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
//Used: https://claude.ai/share/eaf57540-094c-4e8e-acd9-d5cf56e76e6e. Prompt: "I've finished reviewing Function 5 (`SortChunks`).
//Now let's move on to Function 6: ConcurrentSort(nums []int) []int (Grade 9).
//Please follow the same explanation format and rules as before:
//Explain the purpose of the function.
//Give me a step-by-step algorithm or pseudocode.
//Explain the relevant Go concepts.
//Cover important edge cases and common mistakes.
//Suggest test cases.
//Explain how this function relates to the other functions in the assignment.
//Remember, don't write any Go code or code snippets. I want to implement everything myself.
//Don't ask me questions or give me exercises at the end. Finish with a short summary and wait for me to request the next function."
// I used the explanation of the sorting workflow, algorithm steps, slice copying, the use of copy, edge cases, test cases,and how this function relates to the previous functions.
// The code is my own.

// Used: https://go.dev/wiki/SliceTricks. I took the idea of how to use copy in slices.
func ConcurrentSort(nums []int) []int {
	copiedNums := make([]int, len(nums))
	copy(copiedNums, nums)
	k := ChunkCount(len(copiedNums))
	chunks := SplitChunks(copiedNums, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// Used: https://claude.ai/share/eaf57540-094c-4e8e-acd9-d5cf56e76e6e. Prompt: "I've finished reviewing Function 6 (`ConcurrentSort`).
// Now let's move on to Function 7: ParseNumbers(text string) ([]int, error) (Grade 10).
// Please follow the same explanation format and rules as before:
// Explain the purpose of the function.
// Give me a step-by-step algorithm or pseudocode.
// Explain the relevant Go concepts.
// Cover important edge cases and common mistakes.
// Suggest test cases.
// Explain how this function relates to the other functions in the assignment.
// Remember, don't write any Go code or code snippets. I want to implement everything myself.
// Don't ask me questions or give me exercises at the end. Finish with a short summary and wait for me to request the next function."
// I used the explanation of the step-by-step algorithm, Go concepts (strings, strconv, fmt, and error handling), edge cases, test cases, and how this function connects to main.go and ConcurrentSort. The code is my own.
// Used: assignment text (section 6), Text to numbers paragraph. I took the idea of how to split the text into lines, to remove spaces, to returns the number and an error, and to build an error message.
func ParseNumbers(text string) ([]int, error) {
	result := make([]int, 0)
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		} else {
			result = append(result, number)
		}
	}
	return result, nil
}
