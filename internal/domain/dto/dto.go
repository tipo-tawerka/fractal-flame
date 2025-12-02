package dto

type Config struct {
	Size       *Size          `json:"size"`
	Iterations *int           `json:"iteration_count"`
	Output     *string        `json:"output_path"`
	Threads    *int           `json:"threads"`
	Seed       *int64         `json:"seed"`
	Gamma      *float64       `json:"gamma"`
	IsGamma    *bool          `json:"gamma_correction"`
	Symmetric  *int           `json:"symmetry_level"`
	Functions  []Function     `json:"functions"`
	Affine     []AffineParams `json:"affine_params"`
}

type Size struct {
	Width  *int `json:"width"`
	Height *int `json:"height"`
}

type Function struct {
	Name   *string  `json:"name"`
	Weight *float64 `json:"weight"`
}

type AffineParams struct {
	A *float64 `json:"a"`
	B *float64 `json:"b"`
	C *float64 `json:"c"`
	D *float64 `json:"d"`
	E *float64 `json:"e"`
	F *float64 `json:"f"`
}
