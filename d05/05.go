package d05

import (
	"bufio"
	"cmp"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Range struct {
	Start int
	End   int
}

func SolvePart1(inputPath string) int {
	freshRanges, available := parse(inputPath)

	count := 0

	for _, id := range available {
		for _, fresh := range freshRanges {
			if id >= fresh.Start && id <= fresh.End {
				count += 1
				break
			}
		}
	}

	return count
}

func SolvePart2(inputPath string) int {
	freshRanges, _ := parse(inputPath)
	return solvePart2Parsed(freshRanges)
}

func solvePart2Parsed(freshRanges []Range) int {
	slices.SortFunc(freshRanges, func(a, b Range) int {
		return cmp.Compare(a.Start, b.Start)
	})

	count := 0
	lastEnd := -1

	for _, fresh := range freshRanges {
		if fresh.End <= lastEnd {
			continue
		}

		start := max(fresh.Start, lastEnd+1)
		end := fresh.End

		count += (end - start) + 1

		if end > lastEnd {
			lastEnd = end
		}
	}

	return count
}

func parse(inputPath string) ([]Range, []int) {
	file, _ := os.Open(inputPath)
	defer file.Close()

	ranges := make([]Range, 0)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}

		parts := strings.Split(line, "-")

		start, err := strconv.Atoi(parts[0])
		if err != nil {
			log.Fatal(err)
		}

		end, err := strconv.Atoi(parts[1])
		if err != nil {
			log.Fatal(err)
		}

		ranges = append(ranges, Range{Start: start, End: end})
	}

	ids := make([]int, 0)

	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		ids = append(ids, id)
	}

	return ranges, ids
}
