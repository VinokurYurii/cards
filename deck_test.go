package main

import (
	"testing"
	"os"
)

var expectedDeckSize int = 16

func TestNewDeck(t *testing.T) {
	d := newDeck()
    firstCard := "Ace of Spades"
    lastCard := "Four of Clubs"

	if len(d) != expectedDeckSize {
		t.Errorf("Expected deck length of %d, but got %d", expectedDeckSize, len(d))
	}

    if d[0] != firstCard {
        t.Errorf("Expected first card %v, but got %v", firstCard, d[0])
    }

    if d[len(d) - 1] != lastCard {
        t.Errorf("Expected last card of %v, but got %v", lastCard, d[len(d) - 1])
    }
}

func TestSaveToFileAndNewDeckFromFile (t *testing.T) {
    testFilename := "_test_deck_file"

    os.Remove(testFilename)
    deck := newDeck()
    deck.saveToFile(testFilename)

    loadedDeck := newDeckFromFile(testFilename)

    if len(loadedDeck) != expectedDeckSize {
        t.Errorf("Expected %v cards in deck, but got %v", expectedDeckSize, len(loadedDeck))
    }

    os.Remove(testFilename)
}
