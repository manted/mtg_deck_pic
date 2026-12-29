package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestImage(t *testing.T, path string) {
	t.Helper()
	var data bytes.Buffer
	img := solidImage(color.RGBA{40, 90, 180, 255})
	var err error
	if filepath.Ext(path) == ".png" {
		err = png.Encode(&data, img)
	} else {
		err = jpeg.Encode(&data, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestImageLoaderLocalFormatsAndMissingFallback(t *testing.T) {
	for _, extension := range []string{".png", ".jpg", ".jpeg"} {
		t.Run(extension, func(t *testing.T) {
			dir := t.TempDir()
			writeTestImage(t, filepath.Join(dir, "Local"+extension))
			calls := 0
			loader := imageLoader{directory: dir, download: func(directory, name string) error {
				calls++
				writeTestImage(t, filepath.Join(directory, name+".png"))
				return nil
			}}
			if _, err := loader.load("Local"); err != nil {
				t.Fatal(err)
			}
			if calls != 0 {
				t.Fatal("downloaded over an existing local image")
			}
			for i := 0; i < 2; i++ {
				if _, err := loader.load("Missing"); err != nil {
					t.Fatal(err)
				}
			}
			if calls != 1 {
				t.Fatalf("download count = %d, want 1", calls)
			}
		})
	}
}

func TestImageLoaderDoesNotOverwriteCorruptLocalFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Card.png"), []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	loader := imageLoader{directory: dir, download: func(string, string) error {
		t.Fatal("must not replace user's existing image")
		return nil
	}}
	if _, err := loader.load("Card"); err == nil {
		t.Fatal("accepted corrupt image")
	}
}

func TestLoadImagesDeduplicatesFailuresAndSuccesses(t *testing.T) {
	deck := &Deck{Maindeck: []string{"Present", "Missing", "Present"}, Sideboard: []string{"Missing"}}
	calls := map[string]int{}
	var warnings bytes.Buffer
	images := loadCardImages(deck, func(name string) (image.Image, error) {
		calls[name]++
		if name == "Missing" {
			return nil, errors.New("not found")
		}
		return solidImage(color.White), nil
	}, &warnings)
	if calls["Present"] != 1 || calls["Missing"] != 1 || strings.Count(warnings.String(), "Warning:") != 1 {
		t.Fatalf("calls=%v, warnings=%s", calls, warnings.String())
	}
	if len(images) != 1 || images["Present"].Bounds().Size() != image.Pt(160, 224) {
		t.Fatalf("wrong resized image map: %v", images)
	}
}

func TestPortableFilenames(t *testing.T) {
	for _, name := range []string{"../Card", `..\Card`, "Fire // Ice", "Card: One", "NUL", "COM1.txt", "Card.", "", "Card\x00"} {
		if err := validateFilename(name); err == nil {
			t.Errorf("accepted invalid filename %q", name)
		}
	}
	for _, name := range []string{"Dragon's Rage Channeler", "Island_1", "Fire Ice", "Lórien Revealed"} {
		if err := validateFilename(name); err != nil {
			t.Errorf("rejected %q: %v", name, err)
		}
	}
}
