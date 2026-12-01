package part1

import (
	"fmt"
	"sort"

	"github.com/FernandoVideira/AdventOfCode/2026/day1/input"
)

func Solve(filename string) {
	input := input.Parse(filename)
	count := make(map[int]int)

	for _, v := range input {
		count[v]++
	}

	keys := make([]int, 0, len(count))

	for key := range count {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		return count[keys[i]] > count[keys[j]]
	})

	mostCommonIds := keys[:3]
	result := mostCommonIds[0] * mostCommonIds[1] * mostCommonIds[2]

	fmt.Printf("Part 1: %d\n", result)
}
