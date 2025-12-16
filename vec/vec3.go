package vec

import "math"

type Vec3 struct {
	X int
	Y int
	Z int
}

func (a Vec3) Add(b Vec3) Vec3 {
	return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z}
}

func (a Vec3) Sub(b Vec3) Vec3 {
	return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z}
}

func (a Vec3) Equals(b Vec3) bool {
	return a.X == b.X && a.Y == b.Y
}

func (self Vec3) Negate() Vec3 {
	return Vec3{-self.X, -self.Y, -self.Z}
}

func (self Vec3) Length() float64 {
	return math.Sqrt(float64(self.X*self.X) + float64(self.Y*self.Y) + float64(self.Z*self.Z))
}

func (self Vec3) Divide(by int) Vec3 {
	return Vec3{self.X / by, self.Y / by, self.Z / by}
}

func ZeroOutVec3Slice(vertices []Vec3) {
	for i := range vertices {
		vertices[i] = Vec3{}
	}
}

func Vec3FromSlie(slice []int) Vec3 {
	return Vec3{X: slice[0], Y: slice[1], Z: slice[2]}
}
