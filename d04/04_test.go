package d04

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1Example(t *testing.T) {
	assert.Equal(t, 13, SolvePart1("example.txt"))
}

func TestPart2Example(t *testing.T) {
	assert.Equal(t, 43, SolvePart2("example.txt"))
}
