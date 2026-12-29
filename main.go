package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	DefaultDeckName = "grixis_delver"
	ImgDir          = "img"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("deck_pic_generator", flag.ContinueOnError)
	flags.SetOutput(stderr)
	deckName := flags.String("deck", DefaultDeckName, "decklist filename without .txt")
	directory := flags.String("dir", ".", "folder containing decklist/ and img/")
	download := flags.Bool("d", false, "download missing images from Scryfall")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(flags.Args(), " "))
	}
	if err := validateFilename(*deckName); err != nil {
		return fmt.Errorf("invalid -deck: %w", err)
	}
	inputPath := filepath.Join(*directory, "decklist", *deckName+".txt")
	input, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	deck, parseErr := parseDecklist(input)
	closeErr := input.Close()
	if parseErr != nil {
		return fmt.Errorf("%s: %w", inputPath, parseErr)
	}
	if closeErr != nil {
		return closeErr
	}
	imageDir := filepath.Join(*directory, ImgDir)
	loader := imageLoader{directory: imageDir}
	if *download {
		loader.download = newScryfallDownloader().download
	}
	cards := loadCardImages(deck, loader.load, stderr)
	background, err := readImage(filepath.Join(imageDir, "background.jpg"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stderr, "Warning: background:", err)
	}
	outputPath := filepath.Join(*directory, "decklist", *deckName+".jpg")
	if err := writeJPEG(outputPath, renderDeck(deck, cards, background)); err != nil {
		return fmt.Errorf("save deck picture: %w", err)
	}
	fmt.Fprintf(stdout, "Generated %s (%d main, %d sideboard)\n", outputPath, len(deck.Maindeck), len(deck.Sideboard))
	return nil
}

func writeJPEG(path string, picture image.Image) error {
	output, err := os.Create(path)
	if err != nil {
		return err
	}
	encodeErr := jpeg.Encode(output, picture, &jpeg.Options{Quality: 85})
	closeErr := output.Close()
	if encodeErr != nil {
		return encodeErr
	}
	return closeErr
}
