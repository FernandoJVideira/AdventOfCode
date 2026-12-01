package part2

import (
	"fmt"
	"maps"
	"slices"

	"github.com/FernandoVideira/AdventOfCode/2026/day1/input"
)

func Solve(filename string) {
	input := input.Parse(filename)
	count := make(map[int]int)

	for _, v := range input {
		count[v]++
	}

	keys := slices.Collect(maps.Keys(count))

	slices.SortFunc(keys, func(a, b int) int {
		return count[b] - count[a]
	})

	ids := keys[len(keys)-3:]
	result := ids[0] * ids[1] * ids[2]

	fmt.Printf("Part 2: %d\n", result)
}
