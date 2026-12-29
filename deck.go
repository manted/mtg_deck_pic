package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

const maxDeckSize = 100

// Deck preserves the order in the input. For Commander, Maindeck includes
// the commander(s) and Sideboard is empty. This is not a legality checker.
type Deck struct {
	Maindeck  []string
	Sideboard []string
}

// parseDecklist validates the entire list before any images are read or fetched.
func parseDecklist(input io.Reader) (*Deck, error) {
	scanner := bufio.NewScanner(input)
	var cards []string
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		if lineNumber == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#") {
			continue
		}
		separator := strings.IndexFunc(line, unicode.IsSpace)
		if separator < 0 {
			return nil, fmt.Errorf("line %d: expected <count> <card name>", lineNumber)
		}
		count, err := strconv.Atoi(line[:separator])
		if err != nil || count <= 0 {
			return nil, fmt.Errorf("line %d: card count must be a positive integer", lineNumber)
		}
		// Check before expanding so a typo cannot allocate an unbounded slice.
		if count > maxDeckSize-len(cards) {
			return nil, fmt.Errorf("line %d: deck exceeds %d cards", lineNumber, maxDeckSize)
		}
		name := strings.TrimSpace(line[separator:])
		for i := 0; i < count; i++ {
			cards = append(cards, name)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read decklist near line %d: %w", lineNumber+1, err)
	}
	switch len(cards) {
	case 75, 95:
		split := len(cards) - 15
		return &Deck{Maindeck: cards[:split], Sideboard: cards[split:]}, nil
	case 100:
		return &Deck{Maindeck: cards}, nil
	default:
		return nil, fmt.Errorf("unsupported deck size: %d cards; expected 60 or 80 + 15 sideboard, or 100 including commander(s)", len(cards))
	}
}
