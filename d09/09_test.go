package d09

import (
	"aoc-2025/vec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1Example(t *testing.T) {
	assert.Equal(t, 50, SolvePart1("example.txt"))
}

func TestPart2Example(t *testing.T) {
	assert.Equal(t, 24, SolvePart2("example.txt"))
}

func TestRectIntersectsLineWithHorizontalLine(t *testing.T) {
	start := vec.Vec2{X: 0, Y: 2}
	end := vec.Vec2{X: 5, Y: 2}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 0},
		Upper: vec.Vec2{X: 5, Y: 5},
	}

	assert.True(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithVerticalLine(t *testing.T) {
	start := vec.Vec2{X: 2, Y: 0}
	end := vec.Vec2{X: 2, Y: 5}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 0},
		Upper: vec.Vec2{X: 5, Y: 5},
	}

	assert.True(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithReverseHorizontalLine(t *testing.T) {
	start := vec.Vec2{X: 5, Y: 2}
	end := vec.Vec2{X: 0, Y: 2}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 0},
		Upper: vec.Vec2{X: 5, Y: 5},
	}

	assert.True(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithReverseVerticalLine(t *testing.T) {
	start := vec.Vec2{X: 2, Y: 5}
	end := vec.Vec2{X: 2, Y: 0}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 0},
		Upper: vec.Vec2{X: 5, Y: 5},
	}

	assert.True(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithBottomEdge(t *testing.T) {
	start := vec.Vec2{X: 0, Y: 0}
	end := vec.Vec2{X: 5, Y: 0}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 0},
		Upper: vec.Vec2{X: 5, Y: 5},
	}

	assert.False(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithTopEdge(t *testing.T) {
	start := vec.Vec2{X: 0, Y: 5}
	end := vec.Vec2{X: 5, Y: 5}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 0},
		Upper: vec.Vec2{X: 5, Y: 5},
	}

	assert.False(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithLeftCrossingLine(t *testing.T) {
	start := vec.Vec2{X: 0, Y: 2}
	end := vec.Vec2{X: 2, Y: 2}
	rect := Rect{
		Lower: vec.Vec2{X: 1, Y: 0},
		Upper: vec.Vec2{X: 3, Y: 4},
	}

	assert.True(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithRightCrossingLine(t *testing.T) {
	start := vec.Vec2{X: 2, Y: 2}
	end := vec.Vec2{X: 4, Y: 2}
	rect := Rect{
		Lower: vec.Vec2{X: 1, Y: 0},
		Upper: vec.Vec2{X: 3, Y: 4},
	}

	assert.True(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithLeftEdge(t *testing.T) {
	start := vec.Vec2{X: 0, Y: 0}
	end := vec.Vec2{X: 0, Y: 5}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 0},
		Upper: vec.Vec2{X: 5, Y: 5},
	}

	assert.False(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithRightEdge(t *testing.T) {
	start := vec.Vec2{X: 5, Y: 0}
	end := vec.Vec2{X: 5, Y: 5}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 0},
		Upper: vec.Vec2{X: 5, Y: 5},
	}

	assert.False(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithBottomCrossingLine(t *testing.T) {
	start := vec.Vec2{X: 2, Y: 0}
	end := vec.Vec2{X: 2, Y: 2}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 1},
		Upper: vec.Vec2{X: 4, Y: 3},
	}

	assert.True(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithTopCrossingLine(t *testing.T) {
	start := vec.Vec2{X: 2, Y: 2}
	end := vec.Vec2{X: 2, Y: 4}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 1},
		Upper: vec.Vec2{X: 4, Y: 3},
	}

	assert.True(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithLineExitingFromTop(t *testing.T) {
	start := vec.Vec2{X: 1, Y: 2}
	end := vec.Vec2{X: 1, Y: 4}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 0},
		Upper: vec.Vec2{X: 2, Y: 2},
	}

	assert.False(t, rectIntersectsLine(start, end, rect))
}

func TestRectIntersectsLineWithLineExitingFromRight(t *testing.T) {
	start := vec.Vec2{X: 2, Y: 1}
	end := vec.Vec2{X: 4, Y: 1}
	rect := Rect{
		Lower: vec.Vec2{X: 0, Y: 0},
		Upper: vec.Vec2{X: 2, Y: 2},
	}

	assert.False(t, rectIntersectsLine(start, end, rect))
}
