// Entry point for day 2: runs both parts on the input file given as the first argument.
// Usage: go run main.go <input-file>
//
// The input is the robot's program, a string of color letters (r,o,y,g,b,v).
// Part 1 adds up the distance for the program as written; part 2 finds the
// longest distance over any reordering. Each part parses the file with
// input.Parse and prints its own answer.
package main

import (
	"fmt"
	"os"

	"github.com/FernandoVideira/AdventOfCode/2026/day2/part1"
	"github.com/FernandoVideira/AdventOfCode/2026/day2/part2"
)

func main() {
	// Need the input file path as an argument.
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input-file>")
		return
	}

	file := os.Args[1]

	// Each part reads the file itself and prints its own answer.
	part1.Solve(file)
	part2.Solve(file)
}
