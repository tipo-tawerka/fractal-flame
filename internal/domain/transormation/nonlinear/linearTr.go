package nonlinear

type LinearTransformation struct {
}

func (l *LinearTransformation) Transform(x, y float64) (float64, float64) {
	return x, y
}

func (l *LinearTransformation) Name() string {
	return "linear"
}

func init() {
	registerNonlinear(&LinearTransformation{})
}
