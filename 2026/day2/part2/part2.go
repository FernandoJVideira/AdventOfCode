// Package part2 solves day 2, part 2: reorder the program so every move is
// as long as possible, and add up how far the robot travels.
package part2

import (
	"fmt"
	"log"
	"strings"

	"github.com/FernandoVideira/AdventOfCode/2026/day2/input"
)

// The waypoints repeat r,o,y,g,b,v forever, like a clock with 6 positions.
// A color's index in this string is its number: r=0, o=1, y=2, g=3, b=4, v=5.
const colors = "roygbv"

func Solve(filename string) {
	instructions, err := input.Parse(filename)
	if err != nil {
		log.Fatal(err)
	}

	// Loss = how far back the greedy walk ends: 6 − (lowest non-red color present).
	for f := 1; f <= 5; f++ {
		if strings.ContainsRune(instructions, rune(colors[f])) {
			fmt.Printf("Part 2: %d\n", (6*len(instructions) - (6 - f)))
			return
		}
	}

	fmt.Printf("Part 2: %d\n", 6*len(instructions))
}
