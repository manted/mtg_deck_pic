package main

import (
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/nfnt/resize"
)

type imageLoader struct {
	directory string
	download  func(directory, cardName string) error
}

func validateFilename(name string) error {
	if name == "" || strings.TrimSpace(name) != name || strings.HasSuffix(name, ".") ||
		strings.ContainsAny(name, `<>:"/\|?*`) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return fmt.Errorf("%q is not a portable filename; use a simple alias in the list and image filename", name)
	}
	base := strings.ToUpper(strings.SplitN(name, ".", 2)[0])
	reserved := base == "CON" || base == "PRN" || base == "AUX" || base == "NUL"
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '1' && base[3] <= '9' {
		reserved = true
	}
	if reserved {
		return fmt.Errorf("%q is a reserved Windows filename; use a simple alias", name)
	}
	return nil
}

func readImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	picture, _, err := image.Decode(file)
	return picture, err
}

func (loader imageLoader) local(cardName string) (image.Image, error) {
	for _, extension := range []string{".png", ".jpg", ".jpeg"} {
		picture, err := readImage(filepath.Join(loader.directory, cardName+extension))
		if err == nil || !errors.Is(err, os.ErrNotExist) {
			return picture, err
		}
	}
	return nil, fmt.Errorf("no .png, .jpg, or .jpeg image for %q: %w", cardName, os.ErrNotExist)
}

func (loader imageLoader) load(cardName string) (image.Image, error) {
	if err := validateFilename(cardName); err != nil {
		return nil, err
	}
	picture, err := loader.local(cardName)
	if !errors.Is(err, os.ErrNotExist) || loader.download == nil {
		return picture, err
	}
	if err := loader.download(loader.directory, cardName); err != nil {
		return nil, err
	}
	return loader.local(cardName)
}

func loadCardImages(deck *Deck, load func(string) (image.Image, error), warnings io.Writer) map[string]image.Image {
	images := make(map[string]image.Image)
	seen := make(map[string]bool)
	for _, section := range [][]string{deck.Maindeck, deck.Sideboard} {
		for _, name := range section {
			if seen[name] {
				continue
			}
			seen[name] = true
			picture, err := load(name)
			if err != nil {
				fmt.Fprintf(warnings, "Warning: %s: %v; leaving its slots blank\n", name, err)
				continue
			}
			images[name] = resize.Resize(ImgWidth, ImgHeight, picture, resize.Lanczos3)
		}
	}
	return images
}
