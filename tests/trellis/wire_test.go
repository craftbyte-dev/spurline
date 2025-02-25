package trellis_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/trellis"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func strand() trellis.Strand {
	return trellis.Strand{Material: trellis.Materials["high tensile"], Diameter: 2.5, Span: 6, Tension: 1100, At: 15}
}

func TestStrandFigures(t *testing.T) {
	s := strand()
	near(t, s.Area(), 4.9087, 1e-4)
	near(t, s.Breaking(), 5890.5, 0.1)
	// 4.9 mm2 of steel weighs about 38 g a metre
	near(t, s.Weight(), 0.0385*9.80665, 0.001)
}

func TestSagIsTheParabola(t *testing.T) {
	near(t, trellis.Sag(100, 6, 1000), 0.45, 1e-12)
	near(t, trellis.Sag(50, 6, 1000), 0.225, 1e-12)
}

func TestUnderOnlyItsOwnWeightKeepsTheTension(t *testing.T) {
	s := strand()
	st, err := s.Under(0, 15)
	if err != nil {
		t.Fatal(err)
	}
	near(t, st.Tension, 1100, 1e-6)
	near(t, st.Factor, s.Breaking()/1100, 1e-6)
	if st.Sag > 0.002 {
		t.Fatalf("a bare wire hardly sags: %v", st.Sag)
	}
}

func TestCropRaisesTheTensionAndSags(t *testing.T) {
	s := strand()
	load := trellis.CropLoad(2.5, 1.2, 1.5, 0.5)
	near(t, load, (2.5/1.2+2)*9.80665, 1e-9)
	st, err := s.Under(load, 15)
	if err != nil {
		t.Fatal(err)
	}
	if st.Tension <= 1100 || st.Sag < 0.05 || st.Sag > 0.4 {
		t.Fatalf("got %+v", st)
	}
	// the stretch and the sag must agree
	ea := 200e3 * s.Area()
	slack := 8 * st.Sag * st.Sag / (3 * 36)
	slack0 := 8 * math.Pow(trellis.Sag(s.Weight(), 6, 1100), 2) / (3 * 36)
	near(t, (st.Tension-1100)/ea, slack-slack0, 1e-9)
	heavier, _ := s.Under(load*2, 15)
	if heavier.Tension <= st.Tension || heavier.Sag <= st.Sag {
		t.Fatal("more crop, more tension and more sag")
	}
}

func TestColdTightensAndHeatSlackens(t *testing.T) {
	s := strand()
	cold, _ := s.Under(0, -10)
	hot, _ := s.Under(0, 40)
	if cold.Tension <= 1100 || hot.Tension >= 1100 {
		t.Fatalf("cold %v hot %v", cold.Tension, hot.Tension)
	}
	// 25 degrees of cold on a fully taut wire adds about E alpha A dT
	near(t, cold.Tension-1100, 200e3*11.5e-6*s.Area()*25, 15)
}

func TestShortSpansCarryLoadWithLessSag(t *testing.T) {
	s := strand()
	load := trellis.CropLoad(3, 1, 1.5, 0.5)
	long, _ := s.Under(load, 15)
	s.Span = 4
	short, _ := s.Under(load, 15)
	if short.Sag >= long.Sag {
		t.Fatalf("short %v long %v", short.Sag, long.Sag)
	}
}

func TestStrandChecks(t *testing.T) {
	cases := []struct {
		change func(*trellis.Strand)
		want   string
	}{
		{func(s *trellis.Strand) { s.Diameter = 1 }, "1.6 to 5 mm"},
		{func(s *trellis.Strand) { s.Span = 20 }, "2 to 12 m"},
		{func(s *trellis.Strand) { s.Tension = 9000 }, "breaking load"},
		{func(s *trellis.Strand) { s.Tension = 0 }, "breaking load"},
		{func(s *trellis.Strand) { s.At = 60 }, "-30 to 50"},
	}
	for _, c := range cases {
		s := strand()
		c.change(&s)
		if _, err := s.Under(10, 15); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("got %v, want %q", err, c.want)
		}
	}
	if _, err := strand().Under(-1, 15); err == nil {
		t.Fatal("a negative load")
	}
}
