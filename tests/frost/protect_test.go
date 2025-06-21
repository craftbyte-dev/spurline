package frost_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/frost"
)

func TestSprinklerRateFromTheTable(t *testing.T) {
	cases := []struct{ low, wind, want float64 }{
		{-2.2, 0.5, 2.5},
		{-4.4, 1.5, 3.8},
		{-6.7, 3.0, 7.6},
		{-1.0, 0.5, 2.5}, // warmer than the table: its warmest row
		{-5.0, 0.5, 3.4}, // halfway between -4.4 and -5.6
		{-2.2, 2.25, 2.75},
		{-6.7, 4.0, 7.6}, // past the windiest column: its value
	}
	for _, c := range cases {
		got, err := frost.SprinklerRate(c.low, c.wind)
		if err != nil {
			t.Fatal(err)
		}
		near(t, got, c.want, 1e-9)
	}
	if r, _ := frost.SprinklerRate(1, 1); r != 0 {
		t.Fatal("no frost, no sprinkling")
	}
}

func TestSprinklerRateRisesWithColdAndWind(t *testing.T) {
	prev := 0.0
	for low := -1.0; low >= -6.7; low -= 0.1 {
		r, _ := frost.SprinklerRate(low, 1)
		if r < prev-1e-9 {
			t.Fatalf("rate fell at %v", low)
		}
		prev = r
	}
	calm, _ := frost.SprinklerRate(-4, 0.5)
	windy, _ := frost.SprinklerRate(-4, 3)
	if windy <= calm {
		t.Fatal("wind takes more water")
	}
}

func TestSprinklerRateRefuses(t *testing.T) {
	if _, err := frost.SprinklerRate(-3, 6); err == nil || !strings.Contains(err.Error(), "wind of 6") {
		t.Fatalf("got %v", err)
	}
	if _, err := frost.SprinklerRate(-8, 1); err == nil || !strings.Contains(err.Error(), "past what sprinklers") {
		t.Fatalf("got %v", err)
	}
}

func TestSprinkle(t *testing.T) {
	s, err := frost.Sprinkle(20500, 3, 8)
	if err != nil {
		t.Fatal(err)
	}
	near(t, s.Flow, 1025, 1e-9)
	near(t, s.Water, 492, 1e-9)
	if _, err := frost.Sprinkle(0, 3, 8); err == nil {
		t.Fatal("no area")
	}
	if _, err := frost.Sprinkle(100, 3, 20); err == nil {
		t.Fatal("no night is twenty hours of frost")
	}
}
