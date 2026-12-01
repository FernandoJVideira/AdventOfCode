package main

import (
	"fmt"
	"os"

	"github.com/FernandoVideira/AdventOfCode/2026/day1/part1"
	"github.com/FernandoVideira/AdventOfCode/2026/day1/part2"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input-file>")
		return
	}

	file := os.Args[1]

	part1.Solve(file)
	part2.Solve(file)
}
