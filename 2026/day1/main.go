// Entry point for day1: runs both parts on the input file given as the first argument.
// Usage: go run main.go <input-file>
package main

import (
	"fmt"
	"os"

	"github.com/FernandoVideira/AdventOfCode/2026/day1/part1"
	"github.com/FernandoVideira/AdventOfCode/2026/day1/part2"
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
