// Package input reads the day 1 puzzle input.
package input

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

// Parse reads the file and returns one integer per line.
// It exits the program if the file can't be opened or read.
func Parse(filename string) (values []int) {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Read the file line by line.
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		strValue := scanner.Text()

		// Convert the line to a number. Errors are ignored, so a bad
		// or empty line becomes 0.
		val, _ := strconv.Atoi(strValue)

		values = append(values, val)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return values
}
