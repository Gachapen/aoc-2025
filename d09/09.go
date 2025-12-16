package d09

import (
	"aoc-2025/vec"
	"bufio"
	"fmt"
	"os"
)

func SolvePart1(inputPath string) int {
	positions := parse(inputPath)

	largestArea := 0

	for i, a := range positions {
		for _, b := range positions[i+1:] {
			upper := vec.Vec2{X: max(a.X, b.X), Y: max(a.Y, b.Y)}
			lower := vec.Vec2{X: min(a.X, b.X), Y: min(a.Y, b.Y)}

			distance := upper.Sub(lower)
			w := distance.X + 1
			h := distance.Y + 1

			area := h * w

			if area > largestArea {
				largestArea = area
			}
		}
	}

	return largestArea
}

type Rect struct {
	Lower vec.Vec2
	Upper vec.Vec2
}

func (self Rect) ContainsExclusive(pos vec.Vec2) bool {
	return pos.X > self.Lower.X && pos.X < self.Upper.X && pos.Y > self.Lower.Y && pos.Y < self.Upper.Y
}

func (self Rect) ContainsInclusive(pos vec.Vec2) bool {
	return pos.X >= self.Lower.X && pos.X <= self.Upper.X && pos.Y >= self.Lower.Y && pos.Y <= self.Upper.Y
}

func isRightTurn(a vec.Vec2, b vec.Vec2, c vec.Vec2) bool {
	currentDir := a.Sub(b)
	previousDir := b.Sub(c)

	return (currentDir.X > 0 && previousDir.Y < 0) ||
		(currentDir.Y > 0 && previousDir.X > 0) ||
		(currentDir.X < 0 && previousDir.Y > 0) ||
		(currentDir.Y < 0 && previousDir.X < 0)
}

func SolvePart2(inputPath string) int {
	positions := parse(inputPath)

	largestArea := 0

	for i, a := range positions {
		for _, b := range positions[i+1:] {
			upper := vec.Vec2{X: max(a.X, b.X), Y: max(a.Y, b.Y)}
			lower := vec.Vec2{X: min(a.X, b.X), Y: min(a.Y, b.Y)}
			rect := Rect{
				Upper: upper,
				Lower: lower,
			}

			distance := upper.Sub(lower)
			w := distance.X + 1
			h := distance.Y + 1

			area := h * w

			if area > largestArea {
				// fmt.Printf("Evaluate: %v (%v %v) %v\n", area, a, b, rect)

				if rectIsWithinPoints(rect, i, positions) {
					largestArea = area
					fmt.Printf("Largest: %v\n", largestArea)
				}
			}
		}
	}

	return largestArea
}

func rectIsWithinPoints(rect Rect, start int, positions []vec.Vec2) bool {
	i := start + 1
	previous := positions[start]
	completed := false

	for !completed {
		// fmt.Printf("%v %v\n", start, i)

		current := positions[i]
		if rectIntersectsLine(previous, current, rect) {
			return false
		}

		i += 1

		if i == len(positions) {
			i = 0
		}

		if i == start {
			completed = true
		}

		previous = current
	}

	return true
}

func rectIntersectsLine(start vec.Vec2, end vec.Vec2, rect Rect) bool {
	if start.X == end.X && start.X > rect.Lower.X && start.X < rect.Upper.X {
		lower := min(start.Y, end.Y)
		upper := max(start.Y, end.Y)

		if upper > rect.Lower.Y && lower < rect.Upper.Y {
			return true
		}
	} else if start.Y == end.Y && start.Y > rect.Lower.Y && start.Y < rect.Upper.Y {
		lower := min(start.X, end.X)
		upper := max(start.X, end.X)

		if upper > rect.Lower.X && lower < rect.Upper.X {
			return true
		}
	}

	return false
}

func SolvePart2BoundingBoxes(inputPath string) int {
	positions := parse(inputPath)

	largestArea := 0

	boundingBoxes := make([]Rect, 0)

	for i, pos := range positions {
		if i >= 2 && isRightTurn(pos, positions[i-1], positions[i-2]) {
			a, b, c := pos, positions[i-1], positions[i-2]

			rect := Rect{
				Upper: vec.Vec2{X: max(a.X, b.X, c.X), Y: max(a.Y, b.Y, c.Y)},
				Lower: vec.Vec2{X: min(a.X, b.X, c.X), Y: min(a.Y, b.Y, c.Y)},
			}

			boundingBoxes = append(boundingBoxes, rect)
		}
	}

	fmt.Printf("%v\n", boundingBoxes)

	for i, a := range positions {
		for j, b := range positions[i+1:] {
			j += i + 1

			upper := vec.Vec2{X: max(a.X, b.X), Y: max(a.Y, b.Y)}
			lower := vec.Vec2{X: min(a.X, b.X), Y: min(a.Y, b.Y)}

			distance := upper.Sub(lower)
			w := distance.X + 1
			h := distance.Y + 1

			area := h * w

			if area > largestArea {
				safe := true

				for _, box := range boundingBoxes {
					if !box.ContainsInclusive(upper) ||
						!box.ContainsInclusive(lower) ||
						!box.ContainsInclusive(vec.Vec2{X: upper.X, Y: lower.Y}) ||
						!box.ContainsInclusive(vec.Vec2{X: lower.X, Y: upper.Y}) {
						safe = false
					}
				}

				fmt.Printf("%v,%v: %v (%v)\n", a, b, area, safe)
				if safe {
					largestArea = area
				}
			}
		}
	}

	return largestArea
}

func parse(inputPath string) []vec.Vec2 {
	file, _ := os.Open(inputPath)
	defer file.Close()

	data := make([]vec.Vec2, 0)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		data = append(data, vec.ParseVec2(line))
	}

	return data
}
