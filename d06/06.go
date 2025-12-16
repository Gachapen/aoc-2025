package d06

import (
	. "aoc-2025/grd"
	. "aoc-2025/vert"
	"bufio"
	"log"
	"os"
	"strconv"
	"strings"
)

func SolvePart1(inputPath string) int {
	columns := parse(inputPath)

	sum := 0

	for _, col := range columns {
		operator := col[len(col)-1]

		if operator == -1 {
			value := 0
			for i := 0; i < len(col)-1; i++ {
				value += col[i]
			}
			sum += value
		} else if operator == -2 {
			value := 1
			for i := 0; i < len(col)-1; i++ {
				value *= col[i]
			}
			sum += value
		} else {
			log.Fatal("Unknown operator", operator)
		}
	}

	return sum
}

func SolvePart2(inputPath string) int {
	grid := ParseGrid(inputPath)

	numberBuffer := make([]byte, 0)
	numbers := make([]int, 0)

	sum := 0

	for x := grid.Width - 1; x >= 0; x-- {
		for y := 0; y < grid.Height-1; y++ {
			value := grid.GetCellValue(Vertex{X: x, Y: y})

			if value != ' ' {
				numberBuffer = append(numberBuffer, value)
			}
		}

		bottomValue := grid.GetCellValue(Vertex{X: x, Y: grid.Height - 1})

		number, err := strconv.Atoi(string(numberBuffer))
		if err != nil {
			log.Fatal(err)
		}

		numbers = append(numbers, number)
		numberBuffer = numberBuffer[:0]

		if bottomValue != ' ' {
			switch bottomValue {
			case '+':
				sum += addNumbers(numbers)
			case '*':
				sum += multiplyNumbers(numbers)
			}

			numbers = numbers[:0]
			x -= 1
		}
	}

	return sum
}

func multiplyNumbers(numbers []int) int {
	value := 1

	for _, num := range numbers {
		value *= num
	}

	return value
}

func addNumbers(numbers []int) int {
	value := 0

	for _, num := range numbers {
		value += num
	}

	return value
}

func parse(inputPath string) [][]int {
	file, _ := os.Open(inputPath)
	defer file.Close()

	var data [][]int

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		fields := strings.Fields(line)

		if data == nil {
			data = make([][]int, len(fields))
			for i := range len(data) {
				data[i] = make([]int, 0)
			}
		}

		for i, field := range fields {
			var value int

			switch field {
			case "+":
				value = -1
			case "*":
				value = -2
			default:

				parsed, err := strconv.Atoi(field)
				if err != nil {
					log.Fatal(err)
				}

				value = parsed
			}

			data[i] = append(data[i], value)
		}
	}

	return data
}
