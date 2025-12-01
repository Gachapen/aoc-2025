package d01

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1Example(t *testing.T) {
	result := SolvePart1("example.txt")
	assert.Equal(t, 3, result)
}

func TestPart2Example(t *testing.T) {
	assert.Equal(t, 1, FindNumZeroes(50, 60))
	assert.Equal(t, 5, FindNumZeroes(50, 100*5))
	assert.Equal(t, 1, FindNumZeroes(50, -60))
	assert.Equal(t, 2, FindNumZeroes(50, -160))
	assert.Equal(t, 1, FindNumZeroes(99, 1))
	assert.Equal(t, 1, FindNumZeroes(1, -1))
	assert.Equal(t, 0, FindNumZeroes(0, -1))
	assert.Equal(t, 0, FindNumZeroes(0, 1))

	result := SolvePart2("example.txt")
	assert.Equal(t, 6, result)
}
