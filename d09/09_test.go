package d09

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1Example(t *testing.T) {
	assert.Equal(t, 50, SolvePart1("example.txt"))
}

func TestPart2Example(t *testing.T) {
	assert.Equal(t, 24, SolvePart2("example.txt"))
}
