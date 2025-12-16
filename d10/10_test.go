package d10

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1Example(t *testing.T) {
	assert.Equal(t, 7, SolvePart1("example.txt"))
}

func TestPart2Example(t *testing.T) {
	assert.Equal(t, 0, SolvePart2("example.txt"))
}
