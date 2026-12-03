// Package input reads the day 3 puzzle input: a map of trees (#) and ground (.).
package input

import (
	"bufio"
	"os"
)

// Parse returns the map as one string per row, so treeMap[r][c] is the
// character at row r, column c.
func Parse(filename string) (treeMap []string, err error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Read the file line by line.
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		treeMap = append(treeMap, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return treeMap, nil
}
