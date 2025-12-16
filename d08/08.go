package d08

import (
	. "aoc-2025/vec"
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Pair struct {
	First    int
	Second   int
	Distance float64
}

func SolvePart1(inputPath string, connectionsToMake int) int {
	junctions := parse(inputPath)

	pairs := make([]Pair, 0)

	for i := range junctions {
		for j := i + 1; j < len(junctions); j++ {
			connection := Pair{
				First:    i,
				Second:   j,
				Distance: junctions[j].Sub(junctions[i]).Length(),
			}
			pairs = append(pairs, connection)
		}
	}

	slices.SortFunc(pairs, func(a Pair, b Pair) int {
		return cmp.Compare(a.Distance, b.Distance)
	})

	circuits := make([][]int, len(junctions))
	junctionCircuit := make(map[int]int)

	for i := range junctions {
		circuits[i] = make([]int, 1)
		circuits[i][0] = i
		junctionCircuit[i] = i
	}

	for i := range connectionsToMake {
		pair := pairs[i]

		// fmt.Printf("%v <-> %v\n", pair.First, pair.Second)

		firstCircuit := junctionCircuit[pair.First]
		secondCircuit := junctionCircuit[pair.Second]

		if firstCircuit == secondCircuit {
			continue
		}

		// fmt.Printf("%v <- %v\n", circuits[firstCircuit], circuits[secondCircuit])
		circuits[firstCircuit] = append(circuits[firstCircuit], circuits[secondCircuit]...)

		for _, junction := range circuits[secondCircuit] {
			junctionCircuit[junction] = firstCircuit
		}

		// fmt.Printf("%v\n", junctionCircuit)
		circuits[secondCircuit] = nil

		//fmt.Printf("%v\n", circuits)
	}

	slices.SortFunc(circuits, func(a []int, b []int) int { return len(b) - len(a) })
	// fmt.Printf("%v\n", circuits)

	result := 1
	for _, circuit := range circuits[:3] {
		result *= len(circuit)
	}

	return result
}

func SolvePart2(inputPath string) int {
	junctions := parse(inputPath)

	pairs := make([]Pair, 0)

	for i := range junctions {
		for j := i + 1; j < len(junctions); j++ {
			connection := Pair{
				First:    i,
				Second:   j,
				Distance: junctions[j].Sub(junctions[i]).Length(),
			}
			pairs = append(pairs, connection)
		}
	}

	slices.SortFunc(pairs, func(a Pair, b Pair) int {
		return cmp.Compare(a.Distance, b.Distance)
	})

	circuits := make([][]int, len(junctions))
	junctionCircuit := make(map[int]int)

	for i := range junctions {
		circuits[i] = make([]int, 1)
		circuits[i][0] = i
		junctionCircuit[i] = i
	}

	result := 0

	for _, pair := range pairs[:len(pairs)-1] {
		// fmt.Printf("%v <-> %v\n", pair.First, pair.Second)

		firstCircuit := junctionCircuit[pair.First]
		secondCircuit := junctionCircuit[pair.Second]

		if firstCircuit == secondCircuit {
			continue
		}

		fmt.Printf("%v <- %v\n", circuits[firstCircuit], circuits[secondCircuit])
		circuits[firstCircuit] = append(circuits[firstCircuit], circuits[secondCircuit]...)

		if len(circuits[firstCircuit]) == len(junctions) {
			result = junctions[pair.First].X * junctions[pair.Second].X
			break
		}

		for _, junction := range circuits[secondCircuit] {
			junctionCircuit[junction] = firstCircuit
		}

		circuits[secondCircuit] = nil

		fmt.Printf("%v\n", circuits)
	}

	return result
}

func parse(inputPath string) []Vec3 {
	file, _ := os.Open(inputPath)
	defer file.Close()

	data := make([]Vec3, 0)
	buffer := make([]int, 3)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		split := strings.Split(line, ",")
		for i, str := range split {
			value, err := strconv.Atoi(str)
			if err != nil {
				log.Fatal(err)
			}
			buffer[i] = value
		}

		data = append(data, Vec3FromSlie(buffer))
	}

	return data
}
