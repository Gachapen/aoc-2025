package d08

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1Example(t *testing.T) {
	assert.Equal(t, 40, SolvePart1("example.txt", 10))
}

func TestPart2Example(t *testing.T) {
	assert.Equal(t, 25272, SolvePart2("example.txt"))
}
