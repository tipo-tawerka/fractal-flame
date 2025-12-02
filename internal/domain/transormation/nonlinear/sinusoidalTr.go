package nonlinear

import "math"

type sinusoidalTransformation struct{}

func (st *sinusoidalTransformation) Transform(x, y float64) (float64, float64) {
	return math.Sin(x), math.Sin(y)
}

func (st *sinusoidalTransformation) Name() string {
	return "sinusoidal"
}

func init() {
	registerNonlinear(&sinusoidalTransformation{})
}
