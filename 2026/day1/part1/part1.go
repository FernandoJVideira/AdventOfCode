// Package part1 solves day 1, part 1: multiply the 3 values that appear most
// often in the input.
//
// How it works:
//  1. Count how many times each value appears, in a map value -> count.
//  2. Take the distinct values (the map keys) and sort them from most to
//     least frequent.
//  3. The first 3 in that order are the most frequent; multiply them.
package part1

import (
	"fmt"
	"maps"
	"slices"

	"github.com/FernandoVideira/AdventOfCode/2026/day1/input"
)

// Solve prints the product of the 3 values that appear MOST often in the input.
func Solve(filename string) {
	input := input.Parse(filename)

	// count[value] = how many times that value appears.
	count := make(map[int]int)
	for _, v := range input {
		count[v]++
	}

	// Get the distinct values (the map keys) as a slice.
	keys := slices.Collect(maps.Keys(count))

	// Sort them from most frequent to least frequent.
	// (Values with the same count end up in no fixed order.)
	slices.SortFunc(keys, func(a, b int) int {
		return count[b] - count[a]
	})

	// The first 3 are the most frequent values; multiply them.
	ids := keys[:3]
	result := ids[0] * ids[1] * ids[2]

	fmt.Printf("Part 1: %d\n", result)
}
