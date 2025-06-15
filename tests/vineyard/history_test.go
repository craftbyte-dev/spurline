package vineyard_test

import (
	"strings"
	"testing"
	"time"
)

func TestHistoryOfABlock(t *testing.T) {
	v := load(t)
	b, _ := v.Block("B2")
	h := v.History(b, time.Time{}, time.Time{})
	if len(h) != 1+11+3+4 {
		t.Fatalf("got %d events", len(h))
	}
	if h[0].Kind != "planted" || h[0].Date.Year() != 2009 || !strings.Contains(h[0].Text, "8159 vines of Pinot noir on 101-14 Mgt, VSP") {
		t.Fatalf("first %+v", h[0])
	}
	for i := 1; i < len(h); i++ {
		if h[i].Date.Before(h[i-1].Date) {
			t.Fatal("in date order")
		}
	}
	last := h[len(h)-1]
	if last.Kind != "harvest" || last.Text != "7.2 t, 24.1 Brix, 6.1 g/L acid, pH 3.42, to estate" {
		t.Fatalf("last %+v", last)
	}
	found := false
	for _, e := range h {
		if e.Kind == "spray" && e.Text == "Myclobutanil at 0.3 l/ha against powdery" {
			found = true
		}
	}
	if !found {
		t.Fatal("sprays are written with their product")
	}
}

func TestHistoryBetweenDates(t *testing.T) {
	v := loadTarrawin(t)
	b, _ := v.Block("G1")
	h := v.History(b, day("2023-11-01"), day("2024-03-31"))
	if len(h) != 3 || h[0].Text != "Sulfur at 3 kg/ha against powdery" || h[2].Text != "9.8 t, to Bellbird Wines" {
		t.Fatalf("got %+v", h)
	}
	b.Sprays[0].Note = "wind rising"
	h = v.History(b, time.Time{}, day("2023-10-31"))
	if len(h) != 2 || !strings.HasSuffix(h[1].Text, "; wind rising") {
		t.Fatalf("got %+v", h)
	}
}
