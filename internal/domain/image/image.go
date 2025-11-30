package image

type Pixel struct {
	R, G, B float64
	Counter uint64
}

type Image struct {
	Pixels [][]Pixel
	width  int
	height int
}

func NewImage(width, height int) *Image {
	pixels := make([][]Pixel, height)
	for i := range pixels {
		pixels[i] = make([]Pixel, width)
	}
	return &Image{
		Pixels: pixels,
		width:  width,
		height: height,
	}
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
