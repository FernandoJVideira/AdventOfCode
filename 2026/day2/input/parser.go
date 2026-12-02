// Package input reads the day 2 puzzle input.
package input

import (
	"os"
	"strings"
)

// Parse returns the whole file as one string (the robot's program, e.g. "obbvb").
// Surrounding whitespace, like the trailing newline, is removed so every
// character left is a color letter.
func Parse(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}
