package d03

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1Example(t *testing.T) {
	assert.Equal(t, 357, SolvePart1("example.txt"))
}

func TestPart2Example(t *testing.T) {
	assert.Equal(t, 3121910778619, SolvePart2("example.txt"))
}

func BenchmarkPart2(b *testing.B) {
	for range b.N {
		SolvePart2("input.txt")
	}
}
