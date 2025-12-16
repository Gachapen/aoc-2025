package d04

import (
	. "aoc-2025/grd"
	. "aoc-2025/vert"
	"bufio"
	"os"
)

func SolvePart1(inputPath string) int {
	grid := parse(inputPath)

	count := 0

	for i, value := range grid.Data {
		if value != '@' {
			continue
		}

		if isAccessible(&grid, i) {
			count += 1
		}
	}

	return count
}

func SolvePart2(inputPath string) int {
	grid := parse(inputPath)

	count := 0
	stop := false

	for !stop {
		stop = true

		for i, value := range grid.Data {
			if value != '@' {
				continue
			}

			if isAccessible(&grid, i) {
				grid.Data[i] = '.'
				count += 1
				stop = false
			}
		}
	}

	return count
}

func isAccessible(grid *Grid, index int) bool {
	pos := grid.GetPositionFromIndex(index)

	yStart := -1
	yEnd := 1

	switch pos.Y {
	case 0:
		yStart = 0
	case grid.Height - 1:
		yEnd = 0
	}

	xStart := -1
	xEnd := 1

	switch pos.X {
	case 0:
		xStart = 0
	case grid.Width - 1:
		xEnd = 0
	}

	rolls := 0

	for y := yStart; y <= yEnd; y++ {
		for x := xStart; x <= xEnd; x++ {
			if (x != 0 || y != 0) && grid.GetCellValue(pos.Add(Vertex{X: x, Y: y})) == '@' {
				rolls += 1
			}
		}
	}

	return rolls < 4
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
