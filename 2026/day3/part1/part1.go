// Package part1 solves day 3, part 1: count grid-aligned squares whose four
// corners are all trees.
//
// How it works:
//  1. For each row, collect the columns that hold a tree.
//  2. Every pair of those trees (left < right) is a possible top edge of a
//     square. The pair fixes the side length: s = right - left.
//  3. The bottom corners are then s rows down, in the same two columns.
//     If that row exists and both cells are trees, it is a square.
//
// Each square has exactly one top edge, so each is counted once. Looping over
// pairs of trees instead of every (row, col, side) is much less work on a
// sparse map.
package part1

import (
	"fmt"
	"log"

	"github.com/FernandoVideira/AdventOfCode/2026/day3/input"
)

// Solve prints how many axis-aligned squares have a tree on every corner.
func Solve(filename string) {
	count := 0
	treeMap, err := input.Parse(filename)
	if err != nil {
		log.Fatal(err)
	}

	for r := range treeMap {
		var treePos []int
		for i := range treeMap[r] {
			if treeMap[r][i] == '#'{
				treePos = append(treePos, i)
			}
		}

		// j starts at i+1, so each pair is tried once, left before right.
		for i:= 0; i < len(treePos); i++ {
			for j := i+1; j<len(treePos); j++ {
				left, right := treePos[i], treePos[j]
				s := right - left
				if r+s < len(treeMap) && treeMap[r+s][left] == '#' && treeMap[r+s][right] == '#' {
					count++
				}
			}
		}
	}
	fmt.Printf("Part 1: %d\n", count)
}
