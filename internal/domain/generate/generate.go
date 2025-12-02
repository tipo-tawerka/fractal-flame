package generate

import (
	"errors"
	"hw4/internal/domain/image"
	"hw4/internal/domain/transormation/linear"
	"hw4/internal/domain/transormation/nonlinear"
	"math"
	"math/rand"

	"golang.org/x/sync/errgroup"
)

type Generator struct {
	linear        linear.Linear
	nonlinear     nonlinear.Transformer
	threads       int
	width, height int
	symmetry      int
}

func NewGenerator(width, height int, threads, symmetry int,
	linear linear.Linear, nonlinear nonlinear.Transformer) *Generator {
	if symmetry < 1 {
		symmetry = 1
	}
	return &Generator{
		width:     width,
		height:    height,
		threads:   threads,
		linear:    linear,
		nonlinear: nonlinear,
		symmetry:  symmetry,
	}
}

func (g *Generator) Generate(iterations int, seed int64) (*image.Image, error) {
	switch {
	case g.threads == 1:
		rnd := rand.New(rand.NewSource(seed))
		return g.singleThreadedGenerate(iterations, rnd)
	case g.threads > 1:
		return g.multiThreadedGenerate(iterations, seed)
	default:
		return nil, errors.New("number of threads must be positive")
	}
}

const (
	skipIterations = 20
)

func (g *Generator) singleThreadedGenerate(iterations int, rnd *rand.Rand) (*image.Image, error) {
	img, err := image.NewImage(g.width, g.height)
	if err != nil {
		return nil, err
	}
	x, y := rnd.Float64()*2-1, rnd.Float64()*2-1
	curColors := image.Colors{R: rnd.Float64(), G: rnd.Float64(), B: rnd.Float64()}
	var newColors image.Colors
	for i := -skipIterations; i < iterations; i++ {
		x, y, newColors = g.linear.Transform(rnd, x, y)
		x, y = g.nonlinear.Transform(rnd, x, y)
		curColors = image.Colors{
			R: (curColors.R + newColors.R) / 2,
			G: (curColors.G + newColors.G) / 2,
			B: (curColors.B + newColors.B) / 2,
		}
		if i < 0 {
			continue
		}
		err = g.drawSymmetryPoints(img, x, y, curColors)
		if err != nil {
			return nil, err
		}
	}
	return img, nil
}

func (g *Generator) drawSymmetryPoints(img *image.Image, x, y float64, p image.Colors) error {
	xBorder, yBorder := g.getBorders(g.width, g.height)
	if g.symmetry < 1 {
		return errors.New("symmetry must be positive")
	}
	for i := range g.symmetry {
		var angle float64
		angle = float64(i) * 2 * math.Pi / float64(g.symmetry)
		sinAngle := math.Sin(angle)
		cosAngle := math.Cos(angle)
		newX := x*cosAngle - y*sinAngle
		newY := x*sinAngle + y*cosAngle
		if newX < -xBorder || newX > xBorder || newY < -yBorder || newY > yBorder {
			continue
		}
		pixelX, pixelY := g.fromCordToPixel(newX, newY, xBorder, yBorder)
		existingPixel := img.GetPixel(pixelX, pixelY)
		existingPixel.Counter++
		existingPixel.R += p.R
		existingPixel.G += p.G
		existingPixel.B += p.B
		img.SetPixel(pixelX, pixelY, existingPixel)
	}
	return nil
}

func (g *Generator) multiThreadedGenerate(iterations int, seed int64) (*image.Image, error) {
	if iterations < 1 {
		return nil, errors.New("number of iterations must be positive")
	}
	partIterations := iterations / g.threads
	reminder := partIterations + iterations%g.threads
	resultChan := make(chan *image.Image, g.threads)
	var errGroup errgroup.Group
	for i := range g.threads - 1 {
		partIter := partIterations
		errGroup.Go(func() error {
			rnd := rand.New(rand.NewSource(int64(i) + seed))
			res, err := g.singleThreadedGenerate(partIter, rnd)
			if err != nil {
				return err
			}
			resultChan <- res
			return nil
		})
	}
	errGroup.Go(func() error {
		rnd := rand.New(rand.NewSource(int64(g.threads) + seed))
		res, err := g.singleThreadedGenerate(reminder, rnd)
		if err != nil {
			return err
		}
		resultChan <- res
		return nil
	})
	if err := errGroup.Wait(); err != nil {
		return nil, err
	}
	close(resultChan)
	var resultImage *image.Image
	for img := range resultChan {
		if resultImage == nil {
			resultImage = img
			continue
		}
		err := resultImage.Merge(img)
		if err != nil {
			return nil, err
		}
	}
	return resultImage, nil
}

func (g *Generator) getBorders(width, height int) (float64, float64) {
	if width >= height {
		return float64(width) / float64(height), 1.0
	}
	return 1.0, float64(height) / float64(width)
}

func (g *Generator) fromCordToPixel(x, y float64, xBorder, yBorder float64) (int, int) {
	pixelX := int((x + xBorder) / (2 * xBorder) * float64(g.width))
	pixelY := int((y + yBorder) / (2 * yBorder) * float64(g.height))
	if pixelX < 0 {
		pixelX = 0
	}
	if pixelX >= g.width {
		pixelX = g.width - 1
	}
	if pixelY < 0 {
		pixelY = 0
	}
	if pixelY >= g.height {
		pixelY = g.height - 1
	}
	return pixelX, pixelY
}
