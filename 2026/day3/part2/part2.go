// Package part2 solves day 3, part 2: count squares at any rotation whose
// four corners are all trees.
//
// How it works:
//  1. Collect every tree on the map as a (row, col) cell.
//  2. Try every ordered pair of trees A -> B as one side of a square.
//     The side's step is (dr, dc) = B - A.
//  3. Turning a step by 90 degrees on the grid gives (dc, -dr). Adding it to
//     B gives corner C, and adding it to A gives corner D.
//  4. If C and D are inside the map and both are trees, the pair found a square.
//
// The turn always goes the same way, so of A -> B and B -> A only one finds a
// given square. Walking around it, each of its 4 sides finds it once, so the
// count is divided by 4. Upright squares are included: their step is (0, s).
package part2

import (
	"fmt"
	"log"

	"github.com/FernandoVideira/AdventOfCode/2026/day3/input"
)

// square is one cell of the map (a tree or a corner candidate), not a whole square.
type square struct {
	row, col int
}

// isInBounds reports whether the cell lies inside a grid of rows x cols.
func (s square) isInBounds(rows, cols int) bool {
	return s.row >= 0 && s.row < rows && s.col >= 0 && s.col < cols
}

// Solve prints how many squares, rotated or not, have a tree on every corner.
func Solve(filename string) {
	count := 0
	treeMap, err := input.Parse(filename)
	if err != nil {
		log.Fatal(err)
	}

	var treePos []square
	for r := range treeMap {
		for c := range treeMap[r] {
			if treeMap[r][c] == '#' {
				treePos = append(treePos, square{row: r, col: c})
			}
		}
	}

	for a := range treePos {
		for b := range treePos {
			if a == b {
				continue
			}

			A := treePos[a]
			B := treePos[b]

			dr := B.row - A.row
			dc := B.col - A.col

			C := square{
				row: B.row + dc,
				col: B.col - dr,
			}

			D := square{
				row: A.row + dc,
				col: A.col - dr,
			}

			if C.isInBounds(len(treeMap), len(treeMap[0])) && D.isInBounds(len(treeMap), len(treeMap[0])) {
				if treeMap[C.row][C.col] == '#' && treeMap[D.row][D.col] == '#' {
					count++
				}
			}
		}
	}

	// Each square is found once per side (A->B, B->C, C->D, D->A), so 4 times.
	fmt.Printf("Part 2: %d\n", count/4)
}
