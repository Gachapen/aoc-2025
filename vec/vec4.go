package vec

import (
	"log"
	"math"
	"strconv"
	"strings"
)

type Vec2 struct {
	X int
	Y int
}

func (a Vec2) Add(b Vec2) Vec2 {
	return Vec2{a.X + b.X, a.Y + b.Y}
}

func (a Vec2) Sub(b Vec2) Vec2 {
	return Vec2{a.X - b.X, a.Y - b.Y}
}

func (a Vec2) Equals(b Vec2) bool {
	return a.X == b.X && a.Y == b.Y
}

func (self Vec2) Negate() Vec2 {
	return Vec2{-self.X, -self.Y}
}

func (self Vec2) Length() float64 {
	return math.Sqrt(float64(self.X*self.X) + float64(self.Y*self.Y))
}

func (self Vec2) Divide(by int) Vec2 {
	return Vec2{self.X / by, self.Y / by}
}

func ZeroOutVec2Slice(vertices []Vec2) {
	for i := range vertices {
		vertices[i] = Vec2{}
	}
}

func Vec2FromSlie(slice []int) Vec2 {
	return Vec2{X: slice[0], Y: slice[1]}
}

func ParseVec2(str string) Vec2 {
	parts := strings.Split(str, ",")
	x, err := strconv.Atoi(parts[0])
	if err != nil {
		log.Fatal("Failed to parse x coordinate")
	}

	y, err := strconv.Atoi(parts[1])
	if err != nil {
		log.Fatal("Failed to parse y coordinate")
	}

	return Vec2{X: x, Y: y}
}
