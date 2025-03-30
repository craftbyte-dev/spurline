package water_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/water"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func on(date string, lo, hi, rh, wind float64) climate.Day {
	t, _ := time.Parse("2006-01-02", date)
	return climate.Day{Date: t, Min: lo, Max: hi, Humidity: rh, Wind: wind, Rain: 0}
}

func TestExtraterrestrialMatchesFAO(t *testing.T) {
	// FAO-56 example 8: 20 degrees south on 3 September gives 32.2 MJ/m2
	near(t, water.Extraterrestrial(-20, 246), 32.2, 0.1)
	// higher in summer than winter in the north
	if water.Extraterrestrial(45, 172) <= 3*water.Extraterrestrial(45, 355) {
		t.Fatal("summer and winter")
	}
	// the polar night has none
	near(t, water.Extraterrestrial(75, 355), 0, 1e-9)
}

func TestHargreaves(t *testing.T) {
	// a warm clear July day at 45 north: about 5 to 6 mm
	et := water.Hargreaves(on("2024-07-15", 15, 31, math.NaN(), math.NaN()), 45)
	if et < 5 || et > 6.5 {
		t.Fatalf("got %v", et)
	}
	if water.Hargreaves(on("2024-07-15", 20, 20, 0, 0), 45) != 0 {
		t.Fatal("no spread, no sun by this measure")
	}
}

func TestPenmanMonteith(t *testing.T) {
	d := on("2024-07-15", 15, 31, 50, 2)
	et, err := water.PenmanMonteith(d, 45, 200)
	if err != nil {
		t.Fatal(err)
	}
	if et < 4.5 || et > 7.5 {
		t.Fatalf("got %v", et)
	}
	humid, _ := water.PenmanMonteith(on("2024-07-15", 15, 31, 85, 2), 45, 200)
	windy, _ := water.PenmanMonteith(on("2024-07-15", 15, 31, 50, 6), 45, 200)
	if humid >= et || windy <= et {
		t.Fatalf("humid %v windy %v base %v", humid, windy, et)
	}
	if _, err := water.PenmanMonteith(on("2024-07-15", 15, 31, math.NaN(), 2), 45, 200); err == nil ||
		!strings.Contains(err.Error(), "humidity and wind") {
		t.Fatalf("got %v", err)
	}
}

func TestET0ChoosesTheEquation(t *testing.T) {
	_, how := water.ET0(on("2024-07-15", 15, 31, 50, 2), 45, 0)
	if how != "Penman-Monteith" {
		t.Fatal(how)
	}
	et, how := water.ET0(on("2024-07-15", 15, 31, math.NaN(), 2), 45, 0)
	if how != "Hargreaves" || et <= 0 {
		t.Fatal(how, et)
	}
}
