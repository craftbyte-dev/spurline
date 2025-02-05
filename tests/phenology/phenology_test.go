package phenology_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/phenology"
	"github.com/craftbyte-dev/spurline/variety"
)

func day(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

// seasonal builds a record with a smooth yearly wave of temperature: coldest in mid
// January in the north, with the given yearly mean and swing.
func seasonal(t *testing.T, from, to string, mean, swing float64, south bool) climate.Record {
	t.Helper()
	var b strings.Builder
	b.WriteString("date,min,max\n")
	for d := day(from); !d.After(day(to)); d = d.AddDate(0, 0, 1) {
		phase := float64(d.YearDay()-15) / 365.25 * 2 * math.Pi
		m := mean - swing*math.Cos(phase)
		if south {
			m = mean + swing*math.Cos(phase)
		}
		fmt.Fprintf(&b, "%s,%.2f,%.2f\n", d.Format("2006-01-02"), m-6, m+6)
	}
	r, err := climate.Read(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestStagesFallInOrderAndInSeason(t *testing.T) {
	r := seasonal(t, "2024-01-01", "2024-12-31", 13, 9, false)
	v, _ := variety.Named("Pinot noir")
	f, err := phenology.Predict(r, v, 2024, 46)
	if err != nil {
		t.Fatal(err)
	}
	var prev time.Time
	for _, s := range f.Stages {
		if !s.Reached || s.Projected {
			t.Fatalf("%s: %+v", s.Name, s)
		}
		if !s.Date.After(prev) {
			t.Fatalf("%s out of order", s.Name)
		}
		prev = s.Date
	}
	bb, _ := f.Stage("budburst")
	fl, _ := f.Stage("flowering")
	ve, _ := f.Stage("veraison")
	rp, _ := f.Stage("ripe")
	// a cool temperate year: budburst about the turn of March and April, flowering in
	// June, veraison in August, ripe in September or October
	if bb.Date.Before(day("2024-03-20")) || bb.Date.After(day("2024-04-30")) || fl.Date.Month() != time.June ||
		ve.Date.Month() != time.August || rp.Date.Month() < time.September || rp.Date.Month() > time.October {
		t.Fatalf("budburst %v flowering %v veraison %v ripe %v", bb.Date, fl.Date, ve.Date, rp.Date)
	}
	if n, ok := f.Interval("flowering", "veraison"); !ok || n < 45 || n > 75 {
		t.Fatalf("flowering to veraison %d days", n)
	}
}

func TestLateVarietiesRipenLater(t *testing.T) {
	r := seasonal(t, "2024-01-01", "2024-12-31", 15, 9, false)
	pinot, _ := variety.Named("Pinot noir")
	cab, _ := variety.Named("Cabernet Sauvignon")
	a, _ := phenology.Predict(r, pinot, 2024, 44)
	b, _ := phenology.Predict(r, cab, 2024, 44)
	ra, _ := a.Stage("ripe")
	rb, _ := b.Stage("ripe")
	if !rb.Date.After(ra.Date.AddDate(0, 0, 10)) {
		t.Fatalf("pinot %v cabernet %v", ra.Date, rb.Date)
	}
	ba, _ := a.Stage("budburst")
	bbb, _ := b.Stage("budburst")
	if !bbb.Date.After(ba.Date) {
		t.Fatal("cabernet buds after pinot")
	}
}

func TestUnreachedStagesAreProjected(t *testing.T) {
	r := seasonal(t, "2024-01-01", "2024-07-15", 14, 9, false)
	v, _ := variety.Named("Merlot")
	f, err := phenology.Predict(r, v, 2024, 44)
	if err != nil {
		t.Fatal(err)
	}
	ve, _ := f.Stage("veraison")
	if !ve.Projected || !ve.Date.After(day("2024-07-15")) {
		t.Fatalf("veraison %+v", ve)
	}
	if !f.Last.Equal(day("2024-07-15")) || f.Pace < 15 {
		t.Fatalf("last %v pace %v", f.Last, f.Pace)
	}
	fl, _ := f.Stage("flowering")
	if fl.Projected {
		t.Fatal("flowering was reached in the record")
	}
	if _, ok := f.Stage("harvest"); ok {
		t.Fatal("no such stage")
	}
}

func TestTheSouthCountsFromSeptember(t *testing.T) {
	r := seasonal(t, "2023-07-01", "2024-06-30", 16, 7, true)
	v, _ := variety.Named("Shiraz")
	f, err := phenology.Predict(r, v, 2024, -34.5)
	if err != nil {
		t.Fatal(err)
	}
	fl, _ := f.Stage("flowering")
	rp, _ := f.Stage("ripe")
	if fl.Date.Year() != 2023 || fl.Date.Month() < time.October || fl.Date.Month() > time.December {
		t.Fatalf("flowering %v", fl.Date)
	}
	if rp.Date.Year() != 2024 || rp.Date.Month() > time.April || rp.Projected {
		t.Fatalf("ripe %+v", rp)
	}
}

func TestPredictRefuses(t *testing.T) {
	r := seasonal(t, "2024-04-01", "2024-10-31", 14, 9, false)
	v, _ := variety.Named("Riesling")
	if _, err := phenology.Predict(r, v, 2024, 48); err == nil || !strings.Contains(err.Error(), "must start by 2024-03-01") {
		t.Fatalf("got %v", err)
	}
	bad := v
	bad.Budburst = "never"
	if _, err := phenology.Predict(r, bad, 2024, 48); err == nil {
		t.Fatal("a variety without a budburst class")
	}
	if _, ok := (phenology.Forecast{}).Interval("budburst", "ripe"); ok {
		t.Fatal("an empty forecast has no intervals")
	}
}

func TestStarts(t *testing.T) {
	b, g := phenology.Starts(climate.South, 2025)
	if b.Format("2006-01-02") != "2024-07-01" || g.Format("2006-01-02") != "2024-09-01" {
		t.Fatal(b, g)
	}
	b, g = phenology.Starts(climate.North, 2025)
	if b.Format("2006-01-02") != "2025-01-01" || g.Format("2006-01-02") != "2025-03-01" {
		t.Fatal(b, g)
	}
}
