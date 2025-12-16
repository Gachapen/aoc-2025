package d05

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1Example(t *testing.T) {
	assert.Equal(t, 3, SolvePart1("example.txt"))
}

func TestPart2Example(t *testing.T) {
	assert.Equal(t, 14, SolvePart2("example.txt"))
}

func BenchmarkPart2(b *testing.B) {
	for b.Loop() {
		SolvePart2("input.txt")
	}
}

func BenchmarkPart2Parsed(b *testing.B) {
	ranges, _ := parse("input.txt")

	for b.Loop() {
		solvePart2Parsed(ranges)
	}
}
