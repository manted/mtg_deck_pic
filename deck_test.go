package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestParseDecklist(t *testing.T) {
	for _, test := range []struct {
		name, input string
		main, side  int
	}{
		{"60 plus sideboard", "60 Main Card\n15 Side Card\n", 60, 15},
		{"80 plus sideboard", "80 Main Card\n15 Side Card\n", 80, 15},
		{"commander", "1 Commander\n99 Other Card\n", 100, 0},
		{"two commanders", "1 First Commander\n1 Second Commander\n98 Other Card\n", 100, 0},
		{"windows and whitespace", "\ufeff  // comment\r\n\r\n1\tCommander\r\n# lands\r\n99   Other Card  \r\n", 100, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			deck, err := parseDecklist(strings.NewReader(test.input))
			if err != nil {
				t.Fatal(err)
			}
			if len(deck.Maindeck) != test.main || len(deck.Sideboard) != test.side {
				t.Fatalf("got %d/%d, want %d/%d", len(deck.Maindeck), len(deck.Sideboard), test.main, test.side)
			}
			if test.side != 0 && (deck.Maindeck[test.main-1] != "Main Card" || deck.Sideboard[0] != "Side Card") {
				t.Fatal("incorrect main/sideboard boundary")
			}
			if test.side == 0 && deck.Maindeck[99] != "Other Card" {
				t.Fatal("card name or input order changed")
			}
		})
	}
}

func TestParseDecklistRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{
		"", "// empty\n", "60 Card\n", "99 Card\n", "101 Card\n", "60 Card\n41 Other\n",
		"Card\n", "1\n", "1   \n", "one Card\n", "0 Card\n100 Other\n", "-1 Card\n100 Other\n",
		"999999999999999999999 Card\n", "1000000000 Card\n", "1 " + strings.Repeat("x", 70000),
	} {
		if _, err := parseDecklist(strings.NewReader(input)); err == nil {
			t.Errorf("accepted invalid input %.80q", input)
		}
	}
	_, err := parseDecklist(strings.NewReader("// comment\n0 Card\n100 Other\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("missing line number: %v", err)
	}
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

func TestParseDecklistPropagatesReadError(t *testing.T) {
	want := errors.New("input disconnected")
	input := io.MultiReader(strings.NewReader("100 Card\n"), failingReader{want})
	if _, err := parseDecklist(input); !errors.Is(err, want) {
		t.Fatalf("got %v, want reader error", err)
	}
}
