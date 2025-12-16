package d11

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"strings"
)

func SolvePart1(inputPath string) int {
	connections := parse(inputPath)
	// fmt.Printf("%s\n", connections)

	stack := make([]string, 0)
	stack = append(stack, connections["you"]...)

	paths := 0

	for len(stack) != 0 {
		input := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if input == "out" {
			paths += 1
		}

		outputs := connections[input]
		if len(outputs) > 0 {
			stack = append(stack, outputs...)
		}
	}

	return paths
}

type Node struct {
	Value   string
	Visited map[string]bool
	Path    []string
}

func SolvePart2(inputPath string) int {
	connections := parse(inputPath)

	svrFft := findPathsBetween("svr", "fft", connections)
	fmt.Printf("svr->fft: %v\n", svrFft)

	fftDac := findPathsBetween("fft", "dac", connections)
	fmt.Printf("fft->dac: %v\n", fftDac)

	dacOut := findPathsBetween("dac", "out", connections)
	fmt.Printf("dac->out: %v\n", dacOut)

	return svrFft * fftDac * dacOut
}

func findPathsBetween(start string, end string, connections map[string][]string) int {
	stack := make([]Node, 0)

	for _, output := range connections[start] {
		node := Node{
			Value:   output,
			Visited: make(map[string]bool),
			Path:    make([]string, 1),
		}

		node.Visited[start] = true
		node.Path[0] = start

		stack = append(stack, node)
	}

	successPaths := make(map[string]int)
	deadEnds := make(map[string]bool)

	for len(stack) != 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// fmt.Printf("Visit %v %v\n", node.Value, node.Visited)

		if successPaths[node.Value] > 0 {
			// fmt.Printf("Found existing path at %v %v\n", node.Value, successPaths)

			for input := range node.Visited {
				successPaths[input] += successPaths[node.Value]
			}

			// fmt.Printf("existing: %v\n%v\n%v\n%v\n\n", node.Value, node.Visited, successPaths, node.Path)

			continue

		} else if node.Value == end {
			// fmt.Printf("Found new path\n")

			for input := range node.Visited {
				successPaths[input] += 1
			}

			// fmt.Printf("new: %v\n%v\n%v\n%v\n\n", node.Value, node.Visited, successPaths, node.Path)

			continue
		}

		parent := node.Path[len(node.Path)-1]
		node.Visited[node.Value] = true
		node.Path = append(node.Path, node.Value)

		// fmt.Printf("%v\n", node.Path)

		outputs := connections[node.Value]

		if len(outputs) == 0 || deadEnds[node.Value] {
			deadEnds[node.Value] = true

			allDeadEnds := true
			for _, output := range connections[parent] {
				if !deadEnds[output] {
					allDeadEnds = false
				}
			}

			if allDeadEnds {
				deadEnds[parent] = true
			}
		} else {
			for _, output := range outputs {
				visisted := make(map[string]bool)
				maps.Copy(visisted, node.Visited)

				path := make([]string, len(node.Path))
				copy(path, node.Path)

				stack = append(stack, Node{
					Value:   output,
					Visited: visisted,
					Path:    path,
				})
			}
		}

		// fmt.Printf("dead ends: %v\n", deadEnds)
	}

	return successPaths[start]
}

func parse(inputPath string) map[string][]string {
	file, _ := os.Open(inputPath)
	defer file.Close()

	data := make(map[string][]string, 0)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		parts := strings.Split(line, ": ")
		input := parts[0]
		outputs := strings.Split(parts[1], " ")

		data[input] = outputs
	}

	return data
}
