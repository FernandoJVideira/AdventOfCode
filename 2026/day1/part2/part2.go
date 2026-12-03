// Package part2 solves day 1, part 2: multiply the 3 values that appear least
// often in the input.
//
// How it works: the same steps as part 1 (count each value in a map, sort the
// distinct values from most to least frequent), but it takes the last 3 of the
// sorted list instead of the first 3.
package part2

import (
	"fmt"
	"maps"
	"slices"

	"github.com/FernandoVideira/AdventOfCode/2026/day1/input"
)

// Solve prints the product of the 3 values that appear LEAST often in the input.
// Same steps as part 1, but takes the end of the sorted list instead of the start.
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

	// The last 3 are the least frequent values; multiply them.
	ids := keys[len(keys)-3:]
	result := ids[0] * ids[1] * ids[2]

	fmt.Printf("Part 2: %d\n", result)
}
