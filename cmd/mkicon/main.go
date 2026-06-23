// Generates winres/icon.png — run once before go-winres make.
// Usage: go run ./cmd/mkicon
package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	os.MkdirAll("winres", 0o755)
	f, err := os.Create("winres/icon.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	png.Encode(f, makeIcon(256))
}

func makeIcon(sz int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, sz, sz))
	bg := color.RGBA{22, 32, 58, 255}
	fg := color.RGBA{255, 255, 255, 255}
	for y := 0; y < sz; y++ {
		for x := 0; x < sz; x++ {
			img.Set(x, y, bg)
		}
	}
	r := sz / 9
	cx := sz / 2
	dot(img, cx, sz*3/8, r, fg)
	dot(img, cx, sz*5/8, r, fg)
	return img
}

func dot(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			if dx, dy := x-cx, y-cy; dx*dx+dy*dy <= r*r {
				img.Set(x, y, c)
			}
		}
	}
}
