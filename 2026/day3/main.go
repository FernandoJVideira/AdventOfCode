// Entry point for day 3: runs both parts on the input file given as the first argument.
// Usage: go run . <input-file>
//
// The input is a map of trees (#) and ground (.). Part 1 counts squares whose
// sides follow the grid; part 2 also counts rotated squares. Each part parses
// the file with input.Parse and prints its own answer.
package main

import (
	"fmt"
	"os"

	"github.com/FernandoVideira/AdventOfCode/2026/day3/part1"
	"github.com/FernandoVideira/AdventOfCode/2026/day3/part2"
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
