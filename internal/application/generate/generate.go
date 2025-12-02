package generate

import (
	"errors"
	"fmt"
	"hw4/internal/domain/IO"
	"hw4/internal/domain/dto"
	"hw4/internal/domain/generate"
	"hw4/internal/domain/postProcessing/gamma"
	"hw4/internal/domain/postProcessing/normal"
	"hw4/internal/domain/transormation/linear"
	"hw4/internal/domain/transormation/nonlinear"
	"image"
	"math/rand"
	"strconv"
	"strings"
)

type Generator struct {
	imageWriter IO.ImageWriter
	config      dto.Config
}

func NewGenerator(config dto.Config, imageWriter IO.ImageWriter) *Generator {
	return &Generator{imageWriter: imageWriter, config: config}
}

func (g *Generator) Generate(functions, affine string) error {
	err := g.parseFunctions(functions)
	if err != nil {
		return err
	}
	err = g.parseAffine(affine)
	if err != nil {
		return err
	}
	linearFunctions := g.getLinear(*g.config.Seed)
	nonLinear, err := g.getNonLinear()
	if err != nil {
		return err
	}
	gn := generate.NewGenerator(*g.config.Size.Width, *g.config.Size.Height,
		*g.config.Threads, *g.config.Symmetric, *linearFunctions, *nonLinear)
	img, err := gn.Generate(*g.config.Iterations, *g.config.Seed)
	if err != nil {
		return err
	}
	var resultImg *image.RGBA
	if *g.config.IsGamma {
		gm := gamma.PostGamma{}
		fmt.Println("DEBUG")
		resultImg = gm.Process(img, *g.config.Gamma)
	} else {
		postNormal := normal.PostNormal{}
		resultImg = postNormal.Process(img)
	}
	return g.imageWriter.WriteImage(*g.config.Output, resultImg)
}

func (g *Generator) parseFunctions(functionString string) error {
	if functionString == "" {
		return nil
	}
	functionsWithWeights := strings.Split(functionString, ",")
	for _, partStr := range functionsWithWeights {
		str := strings.Split(partStr, ":")
		if len(str) != 2 {
			return fmt.Errorf("invalid function format: %s", partStr)
		}
		w, err := strconv.ParseFloat(str[1], 64)
		if err != nil {
			return fmt.Errorf("invalid weight value: %s", str[1])
		}
		g.config.Functions = append(g.config.Functions, dto.Function{
			Name:   &str[0],
			Weight: &w,
		})
	}
	return nil
}

func (g *Generator) parseAffine(affineString string) error {
	if affineString == "" {
		return nil
	}
	affines := strings.Split(affineString, "\\")
	for _, partStr := range affines {
		str := strings.Split(partStr, ",")
		if len(str) != 6 {
			return fmt.Errorf("invalid affine format: %s", partStr)
		}
		a, err1 := strconv.ParseFloat(str[0], 64)
		b, err2 := strconv.ParseFloat(str[1], 64)
		c, err3 := strconv.ParseFloat(str[2], 64)
		d, err4 := strconv.ParseFloat(str[3], 64)
		e, err5 := strconv.ParseFloat(str[4], 64)
		f, err6 := strconv.ParseFloat(str[5], 64)
		if errors.Join(err1, err2, err3, err4, err5, err6) != nil {
			return fmt.Errorf("invalid affine parameter in: %s", partStr)
		}
		g.config.Affine = append(g.config.Affine, dto.AffineParams{
			A: &a,
			B: &b,
			C: &c,
			D: &d,
			E: &e,
			F: &f,
		})
	}
	return nil
}

const countLinear = 7

func (g *Generator) getLinear(seed int64) *linear.Linear {
	if g.config.Affine == nil {
		return linear.NewLinear(countLinear, seed)
	}
	rnd := rand.New(rand.NewSource(seed))
	var coeffs []linear.Coefficient
	for _, aff := range g.config.Affine {
		coeffs = append(coeffs, linear.Coefficient{
			A:     *aff.A,
			B:     *aff.B,
			C:     *aff.C,
			D:     *aff.D,
			E:     *aff.E,
			F:     *aff.F,
			Red:   rnd.Float64(),
			Green: rnd.Float64(),
			Blue:  rnd.Float64(),
		})
	}
	return linear.NewLinearWithCoef(coeffs)
}

func (g *Generator) getNonLinear() (*nonlinear.Transformer, error) {
	var funcs []string
	var weights []float64
	for _, fn := range g.config.Functions {
		funcs = append(funcs, *fn.Name)
		weights = append(weights, *fn.Weight)
	}
	if funcs == nil || weights == nil {
		return nonlinear.NewTransformer()
	}
	return nonlinear.NewTransformerConf(funcs, weights)
}
