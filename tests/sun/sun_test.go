package sun_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/sun"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDeclination(t *testing.T) {
	near(t, sun.Declination(172), 23.44, 0.1)  // the June solstice
	near(t, sun.Declination(355), -23.44, 0.1) // the December solstice
	near(t, sun.Declination(81), 0, 0.5)       // about the March equinox
}

func TestPositionAtNoon(t *testing.T) {
	alt, az := sun.Position(45, 81, 12)
	near(t, alt, 45, 0.5)
	near(t, az, 180, 1e-6)
	// south of the equator the noon sun stands in the north
	alt, az = sun.Position(-35, 355, 12)
	near(t, alt, 90-35+23.44, 0.2)
	if az > 1e-6 && az < 359.999 {
		t.Fatalf("azimuth %v", az)
	}
}

func TestPositionThroughTheDay(t *testing.T) {
	// at the equinox the sun rises due east and sets due west
	_, am := sun.Position(45, 81, 6.01)
	_, pm := sun.Position(45, 81, 17.99)
	near(t, am, 90, 1.5)
	near(t, pm, 270, 1.5)
	a9, _ := sun.Position(45, 172, 9)
	a15, _ := sun.Position(45, 172, 15)
	near(t, a9, a15, 1e-9)
	night, _ := sun.Position(45, 172, 0)
	if night >= 0 {
		t.Fatal("midnight is dark at 45 north")
	}
}

func TestDayLength(t *testing.T) {
	near(t, sun.DayLength(0, 172), 12, 0.05)
	near(t, sun.DayLength(45, 81), 12, 0.1)
	near(t, sun.DayLength(45, 172), 15.4, 0.15)
	near(t, sun.DayLength(70, 172), 24, 0)
	near(t, sun.DayLength(70, 355), 0, 0)
}

func TestBeam(t *testing.T) {
	if sun.Beam(-5) != 0 || sun.Beam(0) != 0 {
		t.Fatal("no beam below the horizon")
	}
	near(t, sun.Beam(90), 1353*0.7, 1)
	if sun.Beam(10) >= sun.Beam(45) {
		t.Fatal("a low sun crosses more air")
	}
}

func TestNorthSouthRowsShareTheLight(t *testing.T) {
	r := sun.Rows{Bearing: 0, Height: 1.2, Alley: 1.9}
	l, err := r.Faces(45, 81)
	if err != nil {
		t.Fatal(err)
	}
	near(t, l.Left, l.Right, 0.02*l.Left)
	near(t, l.Morning, 0.5, 0.01)
	if l.Top <= 0 {
		t.Fatal("the top takes light")
	}
}

func TestEastWestRowsFavourTheSunnySide(t *testing.T) {
	r := sun.Rows{Bearing: 90, Height: 1.2, Alley: 1.9}
	l, err := r.Faces(45, 172)
	if err != nil {
		t.Fatal(err)
	}
	// looking east, the right face looks south
	if l.Right < 3*l.Left {
		t.Fatalf("south %v north %v", l.Right, l.Left)
	}
	// south of the equator the north face is the sunny one: strongly in winter, and still
	// in summer though the sun then rises and sets well south of east and west
	winter, _ := sun.Rows{Bearing: 90, Height: 1.2, Alley: 1.9}.Faces(-35, 172)
	if winter.Left < 3*winter.Right {
		t.Fatalf("north %v south %v", winter.Left, winter.Right)
	}
	summer, _ := sun.Rows{Bearing: 90, Height: 1.2, Alley: 1.9}.Faces(-35, 355)
	if summer.Left <= summer.Right {
		t.Fatalf("north %v south %v", summer.Left, summer.Right)
	}
}

func TestANarrowAlleyShadesTheFaces(t *testing.T) {
	wide, _ := sun.Rows{Bearing: 0, Height: 1.2, Alley: 2.5}.Faces(45, 172)
	narrow, _ := sun.Rows{Bearing: 0, Height: 1.2, Alley: 0.8}.Faces(45, 172)
	if narrow.Left >= wide.Left {
		t.Fatalf("narrow %v wide %v", narrow.Left, wide.Left)
	}
	near(t, narrow.Top, wide.Top, 1e-9)
}

func TestFacesRefuses(t *testing.T) {
	cases := []struct {
		r    sun.Rows
		lat  float64
		day  int
		want string
	}{
		{sun.Rows{Height: 1, Alley: 2}, 75, 100, "latitude"},
		{sun.Rows{Height: 1, Alley: 2}, 45, 0, "day 0"},
		{sun.Rows{Height: 0, Alley: 2}, 45, 100, "canopy"},
		{sun.Rows{Bearing: 200, Height: 1, Alley: 2}, 45, 100, "bearing"},
	}
	for _, c := range cases {
		if _, err := c.r.Faces(c.lat, c.day); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}
