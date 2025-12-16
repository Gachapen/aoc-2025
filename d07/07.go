package d07

import (
	. "aoc-2025/grd"
	. "aoc-2025/vert"
	"log"
	"slices"
)

func SolvePart1(inputPath string) int {
	grid := ParseGrid(inputPath)

	start, err := grid.FindPositionOf('S')
	if err != nil {
		log.Fatal(err)
	}

	beams := make([]int, 1)
	beams[0] = start.X

	splits := 0
	newBeams := make([]int, 0)

	for y := 1; y < grid.Height; y++ {
		for _, x := range beams {
			value := grid.GetCellValue(Vertex{X: x, Y: y})

			if value == '^' {
				splits += 1

				if x > 0 {
					newBeams = append(newBeams, x-1)
				}
				if x < grid.Width-1 {
					newBeams = append(newBeams, x+1)
				}
			} else {
				newBeams = append(newBeams, x)
			}
		}

		if len(newBeams) > 0 {
			slices.Sort(newBeams)
			newBeams = slices.Compact(newBeams)

			beams = beams[:0]
			beams = append(beams, newBeams...)
			newBeams = newBeams[:0]
		}
	}

	return splits
}

type Beam struct {
	X     int
	Count int
}

func SolvePart2(inputPath string) int {
	grid := ParseGrid(inputPath)

	start, err := grid.FindPositionOf('S')
	if err != nil {
		log.Fatal(err)
	}

	beams := make([]Beam, 1)
	beams[0] = Beam{X: start.X, Count: 1}

	nextBeams := make([]Beam, 0)

	for y := 1; y < grid.Height; y++ {
		for _, beam := range beams {
			x := beam.X
			value := grid.GetCellValue(Vertex{X: x, Y: y})

			if value == '^' {
				if x > 0 {
					nextBeams = append(nextBeams, Beam{X: x - 1, Count: beam.Count})
				}
				if x < grid.Width-1 {
					nextBeams = append(nextBeams, Beam{X: x + 1, Count: beam.Count})
				}
			} else {
				nextBeams = append(nextBeams, Beam{X: x, Count: beam.Count})
			}
		}

		if len(nextBeams) > 0 {
			slices.SortFunc(nextBeams, func(a Beam, b Beam) int { return b.X - a.X })

			beams = beams[:0]

			for i := 1; i < len(nextBeams); i++ {
				current := &nextBeams[i]
				previous := nextBeams[i-1]
				if previous.X == current.X {
					current.Count += previous.Count
				} else {
					beams = append(beams, previous)
				}
			}

			beams = append(beams, nextBeams[len(nextBeams)-1])
			//fmt.Printf("%d\n", nextBeams)
			//fmt.Printf("%d\n", beams)

			nextBeams = nextBeams[:0]
		}
	}

	sum := 0

	for _, beam := range beams {
		sum += beam.Count
	}

	return sum
}
