package main

import "testing"

func TestNewDeckCount(t *testing.T) {
	d := newDeck()
	expected := 4 * 4
	if len(d) != expected {
		t.Errorf("newDeck() returned %d cards, want %d", len(d), expected)
	}
}

func TestNewDeckRepresentativeCards(t *testing.T) {
	d := newDeck()

	want := []string{
		"Ace of Spades",
		"Two of Diamonds",
		"Three of Hearts",
		"Four of Clubs",
	}
	for _, card := range want {
		if !contains(d, card) {
			t.Errorf("newDeck() missing card %q", card)
		}
	}
}

func TestNewDeckNoDuplicates(t *testing.T) {
	d := newDeck()
	seen := make(map[string]bool)
	for _, card := range d {
		if seen[card] {
			t.Errorf("newDeck() contains duplicate card %q", card)
		}
		seen[card] = true
	}
}

func contains(d deck, card string) bool {
	for _, c := range d {
		if c == card {
			return true
		}
	}
	return false
}

