package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
)

func solidImage(c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	return img
}

func TestRenderAllCardPositions(t *testing.T) {
	for _, test := range []struct {
		total, main, columns, width, height int
	}{
		{75, 60, 12, 1920, 1588},
		{95, 80, 16, 2560, 1588},
		{100, 100, 10, 1600, 2240},
	} {
		t.Run(fmt.Sprint(test.total), func(t *testing.T) {
			var input strings.Builder
			images := map[string]image.Image{}
			for i := 0; i < test.total; i++ {
				name := fmt.Sprintf("Card %d", i)
				fmt.Fprintln(&input, "1", name)
				images[name] = image.NewUniform(color.RGBA{uint8(i + 1), 100, 200, 255})
			}
			deck, err := parseDecklist(strings.NewReader(input.String()))
			if err != nil {
				t.Fatal(err)
			}
			canvas := renderDeck(deck, images, nil)
			if canvas.Bounds() != image.Rect(0, 0, test.width, test.height) {
				t.Fatalf("wrong canvas: %v", canvas.Bounds())
			}
			for i := 0; i < test.total; i++ {
				x, y := (i%test.columns)*160+80, (i/test.columns)*224+112
				if i >= test.main {
					index := i - test.main
					row, count := 0, 7
					if index >= 7 {
						row, count, index = 1, 8, index-7
					}
					x = (test.width-count*160)/2 + index*160 + 80
					y = 1120 + 20 + row*224 + 112
				}
				want := color.RGBA{uint8(i + 1), 100, 200, 255}
				if got := canvas.RGBAAt(x, y); got != want {
					t.Errorf("card %d at (%d,%d): got %v, want %v", i, x, y, got, want)
				}
			}
			if test.total != 100 {
				for _, point := range []image.Point{{0, 1125}, {0, 1200}, {test.width - 1, 1500}} {
					if got := canvas.RGBAAt(point.X, point.Y); got.A != 0 {
						t.Errorf("card drawn into gap at %v: %v", point, got)
					}
				}
			}
		})
	}
}

func TestRenderMissingCommanderCardShowsBackground(t *testing.T) {
	deck, err := parseDecklist(strings.NewReader("100 Missing\n"))
	if err != nil {
		t.Fatal(err)
	}
	background := solidImage(color.RGBA{10, 30, 50, 255})
	canvas := renderDeck(deck, nil, background)
	if got := canvas.RGBAAt(80, 2200); got != (color.RGBA{10, 30, 50, 255}) {
		t.Fatalf("missing card should expose background: %v", got)
	}
}
