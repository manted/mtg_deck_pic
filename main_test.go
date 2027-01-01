package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupDeck(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	for _, subdir := range []string{"decklist", "img"} {
		if err := os.Mkdir(filepath.Join(dir, subdir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "decklist", "test.txt"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunWritesCommanderJPEG(t *testing.T) {
	dir := setupDeck(t, "100 Card\n")
	writeTestImage(t, filepath.Join(dir, "img", "Card.png"))
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-deck", "test", "-dir", dir}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "decklist", "test.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds() != image.Rect(0, 0, 1600, 2240) {
		t.Fatalf("bad JPEG: %v, %v", img, err)
	}
	r, g, b, _ := img.At(1520, 2128).RGBA()
	if r == 0 || g == 0 || b == 0 {
		t.Fatal("last Commander card is blank")
	}
	if !strings.Contains(stdout.String(), "100 main, 0 sideboard") || stderr.Len() != 0 {
		t.Fatalf("stdout=%s stderr=%s", &stdout, &stderr)
	}
}

func TestRunInvalidDeckDoesNotTouchImagesOrOutput(t *testing.T) {
	dir := setupDeck(t, "0 Card\n100 Missing\n")
	output := filepath.Join(dir, "decklist", "test.jpg")
	if err := os.WriteFile(output, []byte("previous picture"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-deck", "test", "-dir", dir}, &stdout, &stderr); err == nil {
		t.Fatal("accepted invalid deck")
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("performed image work for invalid deck: %s %s", &stdout, &stderr)
	}
	data, err := os.ReadFile(output)
	if err != nil || string(data) != "previous picture" {
		t.Fatalf("changed existing output: %q %v", data, err)
	}
}

func TestRunReportsOutputFailureAndBadArguments(t *testing.T) {
	dir := setupDeck(t, "100 Missing\n")
	if err := os.Mkdir(filepath.Join(dir, "decklist", "test.jpg"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"-dir", dir, "-deck", "test"}, {"-dir", dir, "-deck", "../outside"},
		{"-dir", dir, "-deck", "absent"}, {"-unknown"}, {"unexpected"},
	} {
		var stdout, stderr bytes.Buffer
		if err := run(args, &stdout, &stderr); err == nil {
			t.Errorf("accepted %v", args)
		}
		if strings.Contains(stdout.String(), "Generated") {
			t.Errorf("reported success for %v", args)
		}
	}
}

func TestRunHelpSucceeds(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-h"}, &stdout, &stderr); err != nil || !strings.Contains(stderr.String(), "-deck") {
		t.Fatalf("help failed: %v %s", err, &stderr)
	}
}
