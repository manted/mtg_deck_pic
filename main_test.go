package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeDecklist creates decklist/<name>.txt in a temp working directory
// and chdirs into it for the duration of the test.
func writeDecklist(t *testing.T, name, content string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "decklist"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ImgDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "decklist", name+".txt"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(orig) })
}

func decklistOf(n int) string {
	// n copies of one card; image lookup will miss and leave it blank,
	// which is fine for parsing tests.
	return strings.Repeat("1 Test Card\n", n)
}

func TestReadDecklistCommander(t *testing.T) {
	writeDecklist(t, "cmdr", decklistOf(100))
	deck, err := readDecklist("cmdr", false)
	if err != nil {
		t.Fatal(err)
	}
	if !deck.Commander {
		t.Error("100-card deck should be detected as Commander")
	}
	if len(deck.Maindeck) != 100 || len(deck.Sideboard) != 0 {
		t.Errorf("main=%d side=%d, want 100/0", len(deck.Maindeck), len(deck.Sideboard))
	}
	if deck.columns() != 10 {
		t.Errorf("columns=%d, want 10", deck.columns())
	}
}

func TestReadDecklist60PlusSideboard(t *testing.T) {
	writeDecklist(t, "legacy", decklistOf(75))
	deck, err := readDecklist("legacy", false)
	if err != nil {
		t.Fatal(err)
	}
	if deck.Commander {
		t.Error("75-card deck is not Commander")
	}
	if len(deck.Maindeck) != 60 || len(deck.Sideboard) != 15 {
		t.Errorf("main=%d side=%d, want 60/15", len(deck.Maindeck), len(deck.Sideboard))
	}
	if deck.columns() != Col60 {
		t.Errorf("columns=%d, want %d", deck.columns(), Col60)
	}
}

func TestReadDecklist80PlusSideboard(t *testing.T) {
	writeDecklist(t, "yorion", decklistOf(95))
	deck, err := readDecklist("yorion", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(deck.Maindeck) != 80 || len(deck.Sideboard) != 15 {
		t.Errorf("main=%d side=%d, want 80/15", len(deck.Maindeck), len(deck.Sideboard))
	}
	if deck.columns() != Col80 {
		t.Errorf("columns=%d, want %d", deck.columns(), Col80)
	}
}

func TestReadDecklistCountsAndComments(t *testing.T) {
	content := "// a comment\n\n4 Brainstorm\n2 Ponder\n" + decklistOf(94)
	writeDecklist(t, "counts", content)
	deck, err := readDecklist("counts", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(deck.Maindeck) != 100 {
		t.Errorf("total=%d, want 100", len(deck.Maindeck))
	}
	if deck.Maindeck[0] != "Brainstorm" || deck.Maindeck[4] != "Ponder" {
		t.Errorf("unexpected order: %q %q", deck.Maindeck[0], deck.Maindeck[4])
	}
}

func TestReadDecklistBadSize(t *testing.T) {
	writeDecklist(t, "short", decklistOf(50))
	if _, err := readDecklist("short", false); err == nil {
		t.Error("50-card deck should be rejected")
	}
}

func TestReadDecklistBadLine(t *testing.T) {
	writeDecklist(t, "bad", "Brainstorm\n")
	if _, err := readDecklist("bad", false); err == nil {
		t.Error("line without a count should be rejected")
	}
}

func TestGenerateCommanderGridSize(t *testing.T) {
	deck := &Deck{Commander: true, Maindeck: make([]string, 100)}
	img := generateDeckPic(deck)
	if got, want := img.Bounds().Dx(), ImgWidth*10; got != want {
		t.Errorf("width=%d, want %d (10 columns)", got, want)
	}
	if got, want := img.Bounds().Dy(), ImgHeight*10; got != want {
		t.Errorf("height=%d, want %d (10 rows, no sideboard)", got, want)
	}
}

func TestGenerate60GridSize(t *testing.T) {
	deck := &Deck{Maindeck: make([]string, 60), Sideboard: make([]string, 15)}
	img := generateDeckPic(deck)
	if got, want := img.Bounds().Dx(), ImgWidth*Col60; got != want {
		t.Errorf("width=%d, want %d", got, want)
	}
	wantH := ImgHeight*5 + SideboardGap + ImgHeight*2
	if got := img.Bounds().Dy(); got != wantH {
		t.Errorf("height=%d, want %d (5 main rows + gap + 2 sideboard rows)", got, wantH)
	}
}
