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

// Solve prints the total distance when the robot always picks the
// furthest-moving instruction it has left (greedy).
func Solve(filename string) {
	instructions, err := input.Parse(filename)
	if err != nil {
		log.Fatal(err)
	}

	// We're allowed to reorder the program, so only HOW MANY of each color
	// matters, not their order. counts[i] = instructions left of color i.
	var counts [6]int
	for _, ch := range instructions {
		counts[strings.IndexRune(colors, ch)]++
	}

	// The robot starts on red (0). Every instruction is used exactly once,
	// so there is one move per instruction.
	current, total := 0, 0
	for range len(instructions) {
		// Try the biggest distance first (6 = same color, a full lap) down to 1.
		// The first distance whose color we still have is the best move.
		for dist := 6; dist >= 1; dist-- {
			// The color that is `dist` steps ahead of the current one.
			color := (current + dist) % 6
			if counts[color] > 0 {
				counts[color]-- // use up one instruction of that color
				total += dist
				current = color // the robot is now on that color
				break           // found the best move, go to the next one
			}
		}
	}

	fmt.Printf("Part 2: %d\n", total)
}
