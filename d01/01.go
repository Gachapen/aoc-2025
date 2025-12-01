package d01

import (
	"bufio"
	"os"
	"strconv"
)

type Direction bool

const (
	Left  Direction = true
	Right           = false
)

type Instruction struct {
	direction Direction
	steps     int
}

func SolvePart1(inputPath string) int {
	instructions := parse(inputPath)

	number := 50
	count := 0

	for _, instruction := range instructions {
		if instruction.direction == Right {
			number += instruction.steps
		} else {
			number -= instruction.steps
		}

		number = number % 100
		if number < 0 {
			number = 100 + number
		}

		if number == 0 {
			count += 1
		}
	}

	return count
}

func SolvePart2(inputPath string) int {
	instructions := parse(inputPath)

	number := 50
	count := 0

	for _, instruction := range instructions {
		var change int
		if instruction.direction == Right {
			change = instruction.steps
		} else {
			change = -instruction.steps
		}

		count += FindNumZeroes(number, change)

		number += change

		zero_hits := number / 100
		if zero_hits < 0 {
			zero_hits = -zero_hits
		}

		if number < 0 {
			zero_hits += 1
		}

		number = number % 100
		if number < 0 {
			number = 100 + number
		}
	}

	return count
}

func FindNumZeroes(start int, change int) int {
	result := start + change

	zero_passes := 0

	divided := result / 100
	if divided < 0 {
		zero_passes = -divided
	} else {
		zero_passes = divided
	}

	if result <= 0 && start != 0 {
		zero_passes += 1
	}

	return zero_passes
}

func parse(inputPath string) []Instruction {
	file, _ := os.Open(inputPath)
	defer file.Close()

	scanner := bufio.NewScanner(file)

	instructions := make([]Instruction, 0)

	for scanner.Scan() {
		line := scanner.Text()

		var direction Direction
		if line[0] == 'L' {
			direction = Left
		} else {
			direction = Right
		}

		steps, _ := strconv.Atoi(line[1:len(line)])

		instructions = append(instructions, Instruction{direction: direction, steps: steps})
	}

	return instructions
}
