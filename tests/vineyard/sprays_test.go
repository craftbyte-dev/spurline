package vineyard_test

import (
	"os"
	"testing"
	"time"

	"github.com/craftbyte-dev/spurline/vineyard"
)

func day(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func loadTarrawin(t *testing.T) vineyard.Vineyard {
	t.Helper()
	f, err := os.Open("../../examples/tarrawin.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	v, err := vineyard.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestPickHolds(t *testing.T) {
	v := loadTarrawin(t)
	b, _ := v.Block("S1")
	holds := v.PickHolds(b, day("2024-03-04"))
	if len(holds) != 1 || holds[0].Product.Name != "Trifloxystrobin" || !holds[0].Until.Equal(day("2024-03-16")) {
		t.Fatalf("got %+v", holds)
	}
	if !v.EarliestPick(b, day("2024-03-04")).Equal(day("2024-03-16")) {
		t.Fatal("earliest pick")
	}
	if len(v.PickHolds(b, day("2024-03-20"))) != 0 || !v.EarliestPick(b, day("2024-03-20")).Equal(day("2024-03-20")) {
		t.Fatal("clear after the interval")
	}
	// a spray after the day asked about does not hold it
	if len(v.PickHolds(b, day("2023-10-01"))) != 0 {
		t.Fatal("before any spray")
	}
}

func TestEntryHoldAndLastSpray(t *testing.T) {
	v := loadTarrawin(t)
	b, _ := v.Block("S1")
	s, ok := b.LastSpray(day("2024-01-01"))
	if !ok || s.Product != "Sulfur" || !s.Date.Equal(day("2023-12-22")) {
		t.Fatalf("got %+v", s)
	}
	if !v.EntryHold(s).Equal(day("2023-12-23")) {
		t.Fatalf("sulfur's 24 hours: %v", v.EntryHold(s))
	}
	if _, ok := b.LastSpray(day("2023-01-01")); ok {
		t.Fatal("no spray yet")
	}
}
