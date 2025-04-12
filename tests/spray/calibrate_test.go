package spray_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/spray"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestNozzles(t *testing.T) {
	n, err := spray.NozzleNamed("Lilac")
	if err != nil || n.Code != "025" {
		t.Fatalf("got %+v %v", n, err)
	}
	if n, _ = spray.NozzleNamed("04"); n.Colour != "red" {
		t.Fatal("by code")
	}
	if _, err := spray.NozzleNamed("pink"); err == nil || !strings.Contains(err.Error(), "orange, green") {
		t.Fatalf("got %v", err)
	}
	// twice the flow takes four times the pressure
	near(t, n.FlowAt(12), 2*n.Flow, 1e-12)
	near(t, spray.PressureFor(n, 2*n.Flow), 12, 1e-12)
	prev := 0.0
	for _, z := range spray.Nozzles {
		if z.Flow <= prev {
			t.Fatal("in order of flow")
		}
		prev = z.Flow
	}
}

func TestRate(t *testing.T) {
	// eight nozzles of 1.2 L/min at 6 km/h over a 2.5 m row: 384 L/ha
	s := spray.Sprayer{Nozzles: 8, Flow: 1.2, Speed: 6, Swath: 2.5}
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	near(t, s.Rate(), 384, 1e-9)
	near(t, s.SpeedFor(300), 7.68, 1e-9)
	near(t, s.FlowFor(300), 0.9375, 1e-12)
	s.Flow = s.FlowFor(300)
	near(t, s.Rate(), 300, 1e-9)
}

func TestChoose(t *testing.T) {
	n, bar, err := spray.Choose(0.94, 3, 15)
	if err != nil {
		t.Fatal(err)
	}
	if bar < 3 || bar > 15 || math.Abs(n.FlowAt(bar)-0.94) > 1e-9 {
		t.Fatalf("got %v at %v", n, bar)
	}
	// the nearest to 5 bar wins among those that fit
	for _, z := range spray.Nozzles {
		p := spray.PressureFor(z, 0.94)
		if p >= 3 && p <= 15 && math.Abs(p-5) < math.Abs(bar-5) {
			t.Fatalf("%s at %v is nearer 5 bar", z.Colour, p)
		}
	}
	if _, _, err := spray.Choose(20, 3, 15); err == nil {
		t.Fatal("no nozzle gives 20 L/min")
	}
}

func TestTimedSpeed(t *testing.T) {
	v, err := spray.TimedSpeed(100, 60)
	if err != nil {
		t.Fatal(err)
	}
	near(t, v, 6, 1e-12)
	if _, err := spray.TimedSpeed(0, 60); err == nil {
		t.Fatal("no run")
	}
}

func TestFill(t *testing.T) {
	tk, err := spray.Fill(1500, 300, 2.5, 41000)
	if err != nil {
		t.Fatal(err)
	}
	near(t, tk.Area, 50000, 1e-9)
	near(t, tk.Product, 12.5, 1e-12)
	near(t, tk.Tanks, 0.82, 1e-12)
	if _, err := spray.Fill(0, 300, 1, 1); err == nil {
		t.Fatal("no tank")
	}
}

func TestCheckRefuses(t *testing.T) {
	for _, s := range []spray.Sprayer{
		{Nozzles: 0, Flow: 1, Speed: 6, Swath: 2.5}, {Nozzles: 8, Flow: 0, Speed: 6, Swath: 2.5},
		{Nozzles: 8, Flow: 1, Speed: 30, Swath: 2.5}, {Nozzles: 8, Flow: 1, Speed: 6, Swath: 0},
	} {
		if err := s.Check(); err == nil {
			t.Fatalf("%+v should be refused", s)
		}
	}
}
