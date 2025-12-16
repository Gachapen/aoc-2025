package d03

import (
	. "aoc-2025/grd"
	. "aoc-2025/vert"
	"bufio"
	"log"
	"os"
	"strconv"
)

func SolvePart1(inputPath string) int {
	batteryBanks := parse(inputPath)
	sum := 0

	valueBuf := make([]byte, 2)

	for i := range batteryBanks.Height {
		start := batteryBanks.GetIndexFromPosition(Vertex{X: 0, Y: i})
		end := batteryBanks.GetIndexFromPosition(Vertex{X: batteryBanks.Width, Y: i})
		bank := batteryBanks.Data[start:end]

		sum += findLargestJoltageV2(bank, valueBuf)
	}

	return sum
}

func SolvePart2(inputPath string) int {
	batteryBanks := parse(inputPath)
	sum := 0

	valueBuf := make([]byte, 12)

	for i := range batteryBanks.Height {
		start := batteryBanks.GetIndexFromPosition(Vertex{X: 0, Y: i})
		end := batteryBanks.GetIndexFromPosition(Vertex{X: batteryBanks.Width, Y: i})
		bank := batteryBanks.Data[start:end]

		sum += findLargestJoltageV2(bank, valueBuf)
	}

	return sum
}

func findLargestJoltageV2(batteryBank []byte, valueBuf []byte) int {
	batterySize := len(valueBuf)
	start := 0

	for i := range batterySize {
		end := len(batteryBank) - batterySize + 1 + i
		highest := findIndexOfFirstHighest(batteryBank, start, end)
		valueBuf[i] = batteryBank[highest]
		start = highest + 1
	}

	value, err := strconv.Atoi(string(valueBuf))
	if err != nil {
		log.Fatal(err)
	}

	return value
}

func findIndexOfFirstHighest(list []byte, start int, end int) int {
	highest := byte(0)
	highestIndex := 0

	for i := start; i < end; i++ {
		if list[i] > highest {
			highest = list[i]
			highestIndex = i
		}
	}

	return highestIndex
}

func parse(inputPath string) Grid {
	file, _ := os.Open(inputPath)
	defer file.Close()

	data := make([]byte, 0)
	width := 0
	height := 0

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Bytes()
		width = len(line)
		height += 1

		data = append(data, line...)
	}

	return Grid{
		Data:   data,
		Width:  width,
		Height: height,
	}
}

func findLargestJoltageV1(batteryBank []byte, batterySize int) int {
	largest := 0

	value_buf := make([]byte, batterySize)
	tracker := make([]int, batterySize)

	for i := range batterySize {
		tracker[i] = i
	}

	moved := true
	for moved {
		for i := range batterySize {
			value_buf[i] = batteryBank[tracker[i]]
		}

		value, err := strconv.Atoi(string(value_buf))
		if err != nil {
			log.Fatal(err)
		}

		if value > largest {
			largest = value
		}

		moved = false

		for i := range batterySize {
			trackerIndex := batterySize - 1 - i

			if tracker[trackerIndex] < len(batteryBank)-1-i {
				tracker[trackerIndex] += 1

				for j := trackerIndex + 1; j < len(tracker); j++ {
					tracker[j] = tracker[j-1] + 1
				}

				moved = true
				break
			}
		}
	}

	return largest
}
