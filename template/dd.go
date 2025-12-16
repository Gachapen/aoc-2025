package dxx

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

func SolvePart1(inputPath string) int {
	parsed := parse(inputPath)
	return len(parsed)
}

func SolvePart2(inputPath string) int {
	parsed := parse(inputPath)
	return len(parsed)
}

func parse(inputPath string) []int {
	file, _ := os.Open(inputPath)
	defer file.Close()

	data := make([]int, 0)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		value, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		data = append(data, value)
	}

	return data
}
