package nonlinear

import "math"

type SwirlTransformation struct{}

func (s *SwirlTransformation) Transform(x, y float64) (float64, float64) {
	r2 := x*x + y*y
	newX := x*math.Sin(r2) - y*math.Cos(r2)
	newY := x*math.Cos(r2) + y*math.Sin(r2)
	return newX, newY
}

func (s *SwirlTransformation) Name() string {
	return "swirl"
}

func init() {
	registerNonlinear(&SwirlTransformation{})
}
