package d02

import (
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

type Range struct {
	start int
	end   int
}

func SolvePart1(inputPath string) int {
	ranges := parse(inputPath)

	sum := 0

	for _, r := range ranges {
		for i := r.start; i <= r.end; i++ {
			str := strconv.Itoa(i)
			length := len(str)
			middle := length / 2

			if length%2 == 0 && str[:middle] == str[middle:] {
				sum += i
			}
		}
	}

	return sum
}

func SolvePart2(inputPath string) int {
	ranges := parse(inputPath)

	sum := 0

	for _, r := range ranges {
		for id := r.start; id <= r.end; id++ {
			str := strconv.Itoa(id)

			length := len(str)

			for divider := length; divider > 1; divider-- {
				if length%divider == 0 && hasEqualParts(str, divider) {
					sum += id
					break
				}
			}
		}
	}

	return sum
}

func hasEqualParts(value string, numParts int) bool {
	partLength := len(value) / numParts
	firstPart := value[:partLength]

	for i := 1; i < numParts; i++ {
		start := i * partLength
		end := start + partLength
		if value[start:end] != firstPart {
			return false
		}
	}

	return true
}

func parse(inputPath string) []Range {
	file, _ := os.Open(inputPath)
	defer file.Close()

	text, _ := io.ReadAll(file)

	parts := strings.Split(strings.TrimSpace(string(text)), ",")

	ranges := make([]Range, len(parts))

	for i, part := range parts {
		elements := strings.Split(part, "-")

		start, err := strconv.Atoi(elements[0])
		if err != nil {
			log.Fatal(err)
		}

		end, err := strconv.Atoi(elements[1])
		if err != nil {
			log.Fatal(err)
		}

		ranges[i] = Range{start, end}
	}

	return ranges
}
