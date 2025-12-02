package nonlinear

type SphericalTransformation struct{}

func (s *SphericalTransformation) Transform(x, y float64) (float64, float64) {
	r2 := x*x + y*y
	if r2 == 0 {
		return 0, 0
	}
	return x / r2, y / r2
}

func (s *SphericalTransformation) Name() string {
	return "spherical"
}

func init() {
	registerNonlinear(&SphericalTransformation{})
}
