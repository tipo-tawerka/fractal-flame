package nonlinear

import "math"

type HorseShoeTransformation struct{}

func (hst *HorseShoeTransformation) Transform(x, y float64) (float64, float64) {
	r := math.Sqrt(x*x + y*y)
	if r == 0 {
		return 0, 0
	}
	newX := (x*x - y*y) / r
	newY := (2 * x * y) / r
	return newX, newY
}

func (hst *HorseShoeTransformation) Name() string {
	return "horseshoe"
}

func init() {
	registerNonlinear(&HorseShoeTransformation{})
}
