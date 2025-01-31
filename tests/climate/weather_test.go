package climate_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/spurline/climate"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestReadAPlainFile(t *testing.T) {
	r, err := climate.Read(strings.NewReader("date,min,max,rain\n2025-04-01,4.5,17,0\n2025-04-02,6,19.5,2.4\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Days) != 2 || len(r.Gaps) != 0 {
		t.Fatalf("got %+v", r)
	}
	d := r.Days[1]
	if !d.Date.Equal(day("2025-04-02")) || d.Min != 6 || d.Max != 19.5 || d.Rain != 2.4 {
		t.Fatalf("got %+v", d)
	}
	near(t, d.Mean(), 12.75, 1e-12)
	if !math.IsNaN(d.Humidity) || !math.IsNaN(d.Wind) {
		t.Fatal("fields not given are NaN")
	}
}

func TestReadConvertsUnitsInTheHeader(t *testing.T) {
	text := "Date, TMin (F), TMax (F), Rain (in), RH (%), Wind (mph)\n2025-07-01, 50, 86, 0.5, 60, 10\n"
	r, err := climate.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	d := r.Days[0]
	near(t, d.Min, 10, 1e-9)
	near(t, d.Max, 30, 1e-9)
	near(t, d.Rain, 12.7, 1e-9)
	near(t, d.Humidity, 60, 0)
	near(t, d.Wind, 4.4704, 1e-9)
	k, err := climate.Read(strings.NewReader("day,low (C),high,wind (km/h)\n2025-07-01,10,30,36\n"))
	if err != nil {
		t.Fatal(err)
	}
	near(t, k.Days[0].Wind, 10, 1e-9)
}

func TestReadNotesGapsAndSkipsComments(t *testing.T) {
	text := "# from the block 3 logger\ndate,min,max\n2025-04-01,4,15\n\n2025-04-04,5,16\n2025-04-05,6,18\n"
	r, err := climate.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Days) != 3 || len(r.Gaps) != 2 || !r.Gaps[0].Equal(day("2025-04-02")) {
		t.Fatalf("got %d days, gaps %v", len(r.Days), r.Gaps)
	}
	near(t, climate.RainTotal(r.Days), 0, 0)
}

func TestReadRefuses(t *testing.T) {
	cases := []struct{ text, want string }{
		{"", "empty"},
		{"date,min,max\n", "no days"},
		{"date,max\n2025-01-01,4\n", "no min column"},
		{"date,min,min,max\n", "two columns give the min"},
		{"date,min (R),max\n", "not a unit for the min"},
		{"date,min,max\n01/04/2025,4,15\n", "not a date"},
		{"date,min,max\n2025-04-01,x,15\n", "not a number"},
		{"date,min,max\n2025-04-01,,15\n", "no min temperature"},
		{"date,min,max\n2025-04-01,4\n", "no max"},
		{"date,min,max\n2025-04-01,18,15\n", "above the greatest"},
		{"date,min,max\n2025-04-01,4,70\n", "past any vineyard"},
		{"date,min,max,rain\n2025-04-01,4,15,-2\n", "mm of rain"},
		{"date,min,max,rh\n2025-04-01,4,15,140\n", "humidity"},
		{"date,min,max,wind\n2025-04-01,4,15,99\n", "wind"},
		{"date,min,max\n2025-04-02,4,15\n2025-04-01,4,15\n", "does not follow"},
		{"date,min,max\n2025-04-02,4,15\n2025-04-02,4,15\n", "does not follow"},
		{"date,min,max\n\"2025-04-02,4,15\n", "weather file"},
	}
	for _, c := range cases {
		_, err := climate.Read(strings.NewReader(c.text))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: got %v, want %q", c.text, err, c.want)
		}
	}
}

func TestBetweenAndRain(t *testing.T) {
	r, err := climate.Read(strings.NewReader("date,min,max,rain\n2025-04-01,4,15,1\n2025-04-02,4,15,\n" +
		"2025-04-03,4,15,3\n2025-04-04,4,15,5\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := r.Between(day("2025-04-02"), day("2025-04-03"))
	if len(got) != 2 {
		t.Fatalf("got %d days", len(got))
	}
	near(t, climate.RainTotal(got), 3, 0)
	near(t, climate.RainTotal(r.Days), 9, 0)
}

func TestReadSkipsAByteOrderMark(t *testing.T) {
	r, err := climate.Read(strings.NewReader("\uFEFFdate,min,max\n2025-04-01,4,15\n"))
	if err != nil || len(r.Days) != 1 {
		t.Fatalf("got %v %v", r, err)
	}
}
