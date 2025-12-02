package image

import "errors"

type Colors struct {
	R, G, B float64
}

type Pixel struct {
	Colors
	Counter uint64
}

type Image struct {
	Pixels [][]Pixel
	width  int
	height int
}

func NewPixel(r, g, b float64, counter uint64) Pixel {
	return Pixel{
		Colors: Colors{
			R: r,
			G: g,
			B: b,
		},
		Counter: counter,
	}
}

func NewImage(width, height int) (*Image, error) {
	if width <= 0 || height <= 0 {
		return nil, errors.New("width and height must be positive")
	}
	pixels := make([][]Pixel, height)
	for i := range pixels {
		pixels[i] = make([]Pixel, width)
	}
	return &Image{
		Pixels: pixels,
		width:  width,
		height: height,
	}, nil
}

func (img *Image) SetPixel(x, y int, p Pixel) {
	if x < 0 || x >= img.width || y < 0 || y >= img.height {
		panic("SetPixel: coordinates out of bounds")
	}
	img.Pixels[y][x] = p
}

func (img *Image) GetPixel(x, y int) Pixel {
	if x < 0 || x >= img.width || y < 0 || y >= img.height {
		panic("GetPixel: coordinates out of bounds")
	}
	return img.Pixels[y][x]
}

func (img *Image) Width() int {
	return img.width
}

func (img *Image) Height() int {
	return img.height
}

func (img *Image) Merge(other *Image) error {
	if img.width != other.width || img.height != other.height {
		return errors.New("images must have the same dimensions to merge")
	}
	for y := range img.height {
		for x := range img.width {
			p1 := img.GetPixel(x, y)
			p2 := other.GetPixel(x, y)
			img.SetPixel(x, y, NewPixel(
				p1.R+p2.R, p1.G+p2.G, p1.B+p2.B, p1.Counter+p2.Counter))
		}
	}
	return nil
}
