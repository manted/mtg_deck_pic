package main

import (
	"image"
	"image/draw"

	"github.com/nfnt/resize"
)

const (
	ImgWidth     = 160
	ImgHeight    = 224
	SideboardGap = 20
)

// renderDeck accepts a validated deck and images already resized to card size.
// It performs no file or network IO, including for the optional background.
func renderDeck(deck *Deck, cards map[string]image.Image, background image.Image) *image.RGBA {
	columns := 12
	switch len(deck.Maindeck) {
	case 80:
		columns = 16
	case 100:
		columns = 10
	}
	mainHeight := len(deck.Maindeck) / columns * ImgHeight
	height := mainHeight
	if len(deck.Sideboard) > 0 {
		height += SideboardGap + 2*ImgHeight
	}
	canvas := image.NewRGBA(image.Rect(0, 0, columns*ImgWidth, height))
	if background != nil {
		bg := resize.Resize(uint(canvas.Bounds().Dx()), 0, background, resize.Lanczos3)
		origin := image.Pt(0, height-bg.Bounds().Dy())
		draw.Draw(canvas, image.Rectangle{Min: origin, Max: origin.Add(bg.Bounds().Size())}, bg, bg.Bounds().Min, draw.Src)
	}
	drawCard := func(name string, x, y int) {
		if card := cards[name]; card != nil {
			origin := image.Pt(x, y)
			draw.Draw(canvas, image.Rectangle{Min: origin, Max: origin.Add(image.Pt(ImgWidth, ImgHeight))}, card, card.Bounds().Min, draw.Src)
		}
	}
	for i, name := range deck.Maindeck {
		drawCard(name, i%columns*ImgWidth, i/columns*ImgHeight)
	}
	if len(deck.Sideboard) > 0 {
		for row, names := range [][]string{deck.Sideboard[:7], deck.Sideboard[7:]} {
			left := (canvas.Bounds().Dx() - len(names)*ImgWidth) / 2
			for i, name := range names {
				drawCard(name, left+i*ImgWidth, mainHeight+SideboardGap+row*ImgHeight)
			}
		}
	}
	return canvas
}
