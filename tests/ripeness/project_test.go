package ripeness_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/spurline/ripeness"
)

func brix(s ripeness.Sample) float64 { return s.Brix }
func acid(s ripeness.Sample) float64 { return s.Acid }

func TestFitTheLastSamples(t *testing.T) {
	lg, _ := ripeness.Read(strings.NewReader("date,brix\n2024-09-01,18\n2024-09-08,19.4\n2024-09-15,20.8\n"))
	tr, err := lg.Fit(3, brix)
	if err != nil {
		t.Fatal(err)
	}
	near(t, tr.PerDay, 0.2, 1e-12)
	near(t, tr.At, 20.8, 1e-12)
	if tr.Samples != 3 || tr.Last.Format("2006-01-02") != "2024-09-15" {
		t.Fatalf("got %+v", tr)
	}
	when, ok := tr.When(23)
	if !ok || when.Format("2006-01-02") != "2024-09-26" {
		t.Fatalf("got %v %v", when, ok)
	}
}

func TestFitSkipsMissingFigures(t *testing.T) {
	lg, _ := ripeness.Read(strings.NewReader("date,brix,ta\n2024-09-01,18,9\n2024-09-08,19.4,\n2024-09-15,20.8,7\n"))
	tr, err := lg.Fit(2, acid)
	if err != nil {
		t.Fatal(err)
	}
	near(t, tr.PerDay, -2.0/14, 1e-12)
	when, ok := tr.When(6.5)
	if !ok || when.Format("2006-01-02") != "2024-09-19" {
		t.Fatalf("got %v %v", when, ok)
	}
	one, _ := ripeness.Read(strings.NewReader("date,brix,ta\n2024-09-01,18,9\n2024-09-08,19.4,\n"))
	if _, err := one.Fit(3, acid); err == nil {
		t.Fatal("one sample with acid is no trend")
	}
}

func TestWhenNeverAndAlready(t *testing.T) {
	falling := ripeness.Trend{Last: time.Date(2024, 9, 15, 0, 0, 0, 0, time.UTC), At: 20, PerDay: -0.1}
	if _, ok := falling.When(23); ok {
		t.Fatal("falling sugar never reaches 23")
	}
	at, ok := falling.When(20)
	if !ok || !at.Equal(falling.Last) {
		t.Fatal("already there")
	}
	flat := ripeness.Trend{Last: falling.Last, At: 20}
	if _, ok := flat.When(21); ok {
		t.Fatal("a flat trend never gets there")
	}
	past := ripeness.Trend{Last: falling.Last, At: 24, PerDay: 0.1}
	if d, ok := past.When(23); ok || !d.Equal(past.Last) {
		t.Fatal("past the target is reported as not reachable ahead, at the last sample")
	}
}

func TestStyles(t *testing.T) {
	s, err := ripeness.StyleNamed(" Neutral ")
	if err != nil {
		t.Fatal(err)
	}
	p := time.Date(2024, 9, 23, 0, 0, 0, 0, time.UTC)
	a, b := s.Window(p)
	if a.Format("2006-01-02") != "2024-10-03" || b.Format("2006-01-02") != "2024-10-13" {
		t.Fatal(a, b)
	}
	sp, _ := ripeness.StyleNamed("sparkling")
	a, _ = sp.Window(p)
	if !a.Before(p) {
		t.Fatal("sparkling picks before the plateau")
	}
	if _, err := ripeness.StyleNamed("jammy"); err == nil || !strings.Contains(err.Error(), "fresh, late, mature, neutral, sparkling") {
		t.Fatalf("got %v", err)
	}
	for k, st := range ripeness.Styles {
		if st.To <= st.From || st.Name != k || math.Abs(float64(st.To-st.From)) > 30 {
			t.Fatalf("%s: %+v", k, st)
		}
	}
}
