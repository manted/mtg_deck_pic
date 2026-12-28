package main

import (
	"bufio"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"os"
	"strconv"
	"strings"

	"github.com/nfnt/resize"
)

const (
	DefaultDeckName = "grixis_delver"

	MaindeckSize60  = 60
	MaindeckSize80  = 80
	CommanderSize   = 100
	SideboardSize   = 15
	Col60           = 12
	Col80           = 16
	ColCommander    = 10 // 100 cards -> 10x10 grid
	ImgWidth        = 160
	ImgHeight       = 224
	SideboardGap    = 20
	SideboardRowOne = 7 // cards in the first sideboard row (8 in the second)
	ImgDir          = "img"
)

// Deck is a parsed decklist. Commander decks have no sideboard:
// all 100 cards live in Maindeck and Sideboard is empty.
type Deck struct {
	Maindeck   []string
	Sideboard  []string
	Commander  bool
	CardImgMap map[string]image.Image
}

// columns returns how many cards go in each row of the main grid.
func (d *Deck) columns() int {
	switch {
	case d.Commander:
		return ColCommander
	case len(d.Maindeck) == MaindeckSize80:
		return Col80
	default:
		return Col60
	}
}

func readDecklist(deckName string, withDownload bool) (*Deck, error) {
	file, err := os.Open(fmt.Sprintf("decklist/%s.txt", deckName))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	deck := &Deck{CardImgMap: map[string]image.Image{}}
	var decklist []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		numStr, cardName, found := strings.Cut(line, " ")
		if !found {
			return nil, fmt.Errorf("cannot parse decklist line %q (expected \"<count> <card name>\")", line)
		}
		numCopies, err := strconv.Atoi(numStr)
		if err != nil {
			return nil, fmt.Errorf("cannot parse card count in line %q: %w", line, err)
		}
		cardName = strings.TrimSpace(cardName)
		for i := 0; i < numCopies; i++ {
			decklist = append(decklist, cardName)
		}
		if _, ok := deck.CardImgMap[cardName]; !ok {
			img, err := getImage(cardName, withDownload)
			if err != nil {
				// Missing images are left blank in the picture.
				fmt.Println(err)
				continue
			}
			deck.CardImgMap[cardName] = resize.Resize(ImgWidth, ImgHeight, img, resize.Lanczos3)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Work out the format from the total card count. A 100-card list can
	// only be Commander (no sideboard); 60/80-card main decks come with a
	// 15-card sideboard appended.
	switch total := len(decklist); {
	case total == CommanderSize:
		deck.Commander = true
		deck.Maindeck = decklist
	case total == MaindeckSize60+SideboardSize, total == MaindeckSize80+SideboardSize:
		deck.Maindeck = decklist[:total-SideboardSize]
		deck.Sideboard = decklist[total-SideboardSize:]
	default:
		return nil, fmt.Errorf(
			"unsupported deck size: %d cards (expected %d or %d main deck + %d sideboard, or %d Commander)",
			total, MaindeckSize60, MaindeckSize80, SideboardSize, CommanderSize)
	}
	return deck, nil
}

// drawCard draws one card image at grid position (col, row) offset by
// (offsetX, offsetY). Missing images are left blank.
func drawCard(dst *image.RGBA, deck *Deck, cardName string, col, row, offsetX, offsetY int) {
	cardImg, ok := deck.CardImgMap[cardName]
	if !ok {
		return
	}
	topLeft := image.Point{offsetX + col*ImgWidth, offsetY + row*ImgHeight}
	bound := image.Rectangle{topLeft, topLeft.Add(image.Point{ImgWidth, ImgHeight})}
	draw.Draw(dst, bound, cardImg, image.Point{0, 0}, draw.Src)
}

func renderBackground(rgba *image.RGBA, canvas image.Rectangle) {
	bgFile, err := os.Open(ImgDir + "/background.jpg")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer bgFile.Close()

	bgImg, err := jpeg.Decode(bgFile)
	if err != nil {
		fmt.Println(err)
		return
	}
	resized := resize.Resize(uint(canvas.Dx()), 0, bgImg, resize.Lanczos3)
	topLeft := image.Point{0, canvas.Dy() - resized.Bounds().Dy()}
	bound := image.Rectangle{topLeft, topLeft.Add(resized.Bounds().Size())}
	draw.Draw(rgba, bound, resized, image.Point{0, 0}, draw.Src)
}

func generateDeckPic(deck *Deck) *image.RGBA {
	cols := deck.columns()
	mainRows := len(deck.Maindeck) / cols

	height := ImgHeight * mainRows
	if !deck.Commander {
		height += SideboardGap + ImgHeight*2
	}
	canvas := image.Rectangle{image.Point{0, 0}, image.Point{ImgWidth * cols, height}}
	rgba := image.NewRGBA(canvas)

	// A Commander deck fills the whole 10x10 canvas, so the background
	// would be completely covered — skip rendering it.
	if !deck.Commander {
		renderBackground(rgba, canvas)
	}

	for i, cardName := range deck.Maindeck {
		drawCard(rgba, deck, cardName, i%cols, i/cols, 0, 0)
	}

	if !deck.Commander {
		sideboardY := mainRows*ImgHeight + SideboardGap
		// Sideboard: 7 cards centred on the first row, 8 on the second.
		firstRow := deck.Sideboard[:SideboardRowOne]
		secondRow := deck.Sideboard[SideboardRowOne:]
		gapLeft := (canvas.Dx() - ImgWidth*len(firstRow)) / 2
		for i, cardName := range firstRow {
			drawCard(rgba, deck, cardName, i, 0, gapLeft, sideboardY)
		}
		gapLeft = (canvas.Dx() - ImgWidth*len(secondRow)) / 2
		for i, cardName := range secondRow {
			drawCard(rgba, deck, cardName, i, 0, gapLeft, sideboardY+ImgHeight)
		}
	}
	return rgba
}

func main() {
	deckName := flag.String("deck", DefaultDeckName, "decklist file name")
	withDownload := flag.Bool("d", false, "download missing images from Scryfall")
	flag.Parse()

	fmt.Printf("Generating deck pic for %s\n", *deckName)
	fmt.Println("Download from Scryfall?:", *withDownload)

	deck, err := readDecklist(*deckName, *withDownload)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if deck.Commander {
		fmt.Println("Commander deck detected: 100 cards, no sideboard, 10x10 grid")
	}

	rgba := generateDeckPic(deck)

	outputFileName := fmt.Sprintf("./decklist/%s.jpg", *deckName)
	out, err := os.Create(outputFileName)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer out.Close()

	if err := jpeg.Encode(out, rgba, &jpeg.Options{Quality: 85}); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("Successfully generated %s\n", outputFileName)
}
