package d02

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1Example(t *testing.T) {
	result := SolvePart1("example.txt")
	assert.Equal(t, 1227775554, result)
}

func TestPart2Example(t *testing.T) {
	assert.Equal(t, true, hasEqualParts("1212121212", 5))
	assert.Equal(t, 4174379265, SolvePart2("example.txt"))
}
