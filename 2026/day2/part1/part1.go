// Package part1 solves day 2, part 1: follow the robot's program in order
// and add up how far it travels.
//
// How it works:
//  1. The six colors r,o,y,g,b,v sit in a loop, like a clock, numbered 0-5.
//     The robot starts on red (0) and only moves forward.
//  2. For each instruction, the distance to the target color is
//     (target - current + 6) % 6, which wraps past v back to r.
//  3. A distance of 0 means the same color again, so the robot goes a full
//     lap: 6 steps.
//  4. Add up every move.
package part1

import (
	"fmt"
	"log"
	"strings"

	"github.com/FernandoVideira/AdventOfCode/2026/day2/input"
)

// The waypoints repeat r,o,y,g,b,v forever, like a clock with 6 positions.
// A color's index in this string is its number: r=0, o=1, y=2, g=3, b=4, v=5.
const colors = "roygbv"

// Solve prints the total distance the robot travels running the program as written.
func Solve(filename string) {
	instructions, err := input.Parse(filename)
	if err != nil {
		log.Fatal(err)
	}

	// The robot starts on red (0).
	current, total := 0, 0
	for _, ch := range instructions {
		// Which color (0-5) this instruction asks for.
		target := strings.IndexRune(colors, ch)

		// Steps forward from current to the next target, wrapping past v back to r.
		// The +6 keeps it from going negative before the % 6.
		dist := (target - current + 6) % 6

		// Same color as now: the robot can't stay put, it goes a full lap.
		if dist == 0 {
			dist = 6
		}

		total += dist
		current = target
	}
	fmt.Printf("Part 1: %d\n", total)
}
