package d10

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Instructions struct {
	Goal    int
	Buttons []int
}

type QueueItem struct {
	Diagram int
	Button  int
	Depth   int
}

func SolvePart1(inputPath string) int {
	instructions := parse(inputPath)

	sum := 0
	for _, instruction := range instructions {
		fmt.Printf("%v\n", instruction)

		queue := make([]QueueItem, len(instruction.Buttons))

		for i, button := range instruction.Buttons {
			queue[i] = QueueItem{
				Diagram: 0,
				Depth:   0,
				Button:  button,
			}
		}

		for len(queue) != 0 {
			item := queue[0]
			queue = queue[1:]

			diagram := item.Diagram ^ item.Button
			depth := item.Depth + 1

			// fmt.Printf("%v %v\n", diagram, depth)

			if item.Diagram == instruction.Goal {
				// fmt.Printf("%v", item.Depth)
				sum += item.Depth
				break
			}

			for _, button := range instruction.Buttons {
				if button == item.Button {
					continue
				}

				next := QueueItem{
					Diagram: diagram,
					Depth:   depth,
					Button:  button,
				}

				queue = append(queue, next)
			}
		}
	}

	return sum
}

func SolvePart2(inputPath string) int {
	instructions := parse(inputPath)
	return len(instructions)
}

func parse(inputPath string) []Instructions {
	file, _ := os.Open(inputPath)
	defer file.Close()

	instructions := make([]Instructions, 0)

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		buttonsStart := strings.Index(line, "(")
		if buttonsStart == -1 {
			log.Fatal("Failed to parse goal")
		}

		joltageStart := strings.Index(line, "{")
		if joltageStart == -1 {
			log.Fatal("Failed to parse buttons")
		}

		diagram := line[1 : buttonsStart-2]
		schematics := line[buttonsStart : joltageStart-1]

		// fmt.Printf("%v\n", diagram)

		goalMask := 0
		for _, value := range diagram {
			goalMask = goalMask << 1
			if value == '#' {
				goalMask = goalMask | 1
			}
		}

		// fmt.Printf("%v\n", goalMask)

		// fmt.Printf("%v\n", schematics)

		buttonStrings := strings.Split(schematics, " ")
		buttons := make([]int, len(buttonStrings))

		for i, buttonStr := range buttonStrings {
			buttonStr = buttonStr[1 : len(buttonStr)-1]
			// fmt.Printf("%v\n", buttonStr)
			buttonParts := strings.Split(buttonStr, ",")
			buttonMask := 0

			for _, part := range buttonParts {
				value, err := strconv.Atoi(part)
				if err != nil {
					log.Fatal(err)
				}

				buttonMask |= (1 << (len(diagram) - value - 1))
				// fmt.Printf("%v %v\n", value, button)
			}

			buttons[i] = buttonMask
		}

		instruction := Instructions{
			Goal:    goalMask,
			Buttons: buttons,
		}

		instructions = append(instructions, instruction)
	}

	// fmt.Printf("%v\n", instructions)

	return instructions
}
