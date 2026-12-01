package input

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

func Parse(filename string) (values []int) {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		strValue := scanner.Text()

		val, _ := strconv.Atoi(strValue)

		values = append(values, val)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return values
}
