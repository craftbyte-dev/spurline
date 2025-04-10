package frost_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/frost"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestStagesHardenToSoftenInOrder(t *testing.T) {
	st := frost.ByOrder()
	for i, s := range st {
		if s.Ten <= s.Ninety || s.Describe == "" {
			t.Fatalf("%s: %+v", s.Name, s)
		}
		if i > 0 && s.Ten < st[i-1].Ten {
			t.Fatalf("%s is hardier than the stage before it", s.Name)
		}
	}
	s, err := frost.StageNamed(" Budburst ")
	if err != nil || s.Ten != -3.3 {
		t.Fatalf("got %+v %v", s, err)
	}
	if _, err := frost.StageNamed("veraison"); err == nil || !strings.Contains(err.Error(), "dormant, first swell") {
		t.Fatalf("got %v", err)
	}
}

func TestKill(t *testing.T) {
	s, _ := frost.StageNamed("budburst")
	// ten and ninety percent at their points
	near(t, s.Kill(-3.3), 0.1, 1e-9)
	near(t, s.Kill(-7.2), 0.9, 1e-9)
	near(t, s.Kill(0), 0, 0)
	near(t, s.Kill(-10), 1, 0)
	if s.Kill(-5) <= s.Kill(-4) {
		t.Fatal("colder kills more")
	}
}

func TestDewPointAndHumidity(t *testing.T) {
	// 10 C at 50 percent has a dew point near 0
	near(t, frost.DewPoint(10, 50), 0.0, 0.2)
	near(t, frost.DewPoint(5, 100), 5, 1e-9)
	near(t, frost.Humidity(10, frost.DewPoint(10, 63)), 63, 1e-9)
	near(t, frost.Humidity(0, 3), 100, 0)
}

func TestWetBulb(t *testing.T) {
	// Stull's own check: 20 C at 50 percent is a wet bulb of 13.7 C
	near(t, frost.WetBulb(20, 50), 13.7, 0.1)
	// saturated air's wet bulb is the air temperature
	near(t, frost.WetBulb(10, 99.9), 10, 0.35)
}

func TestStartSprinklers(t *testing.T) {
	s, _ := frost.StageNamed("budburst")
	// dry air with a dew point of -8 C: start well above freezing
	dry, err := frost.StartSprinklers(s, -8, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if dry < 0 || dry > 3 {
		t.Fatalf("got %v", dry)
	}
	near(t, frost.WetBulb(dry, frost.Humidity(dry, -8)), -2.8, 0.01)
	// moist air needs starting only near the danger point
	moist, _ := frost.StartSprinklers(s, -4, 0.5)
	if moist >= dry {
		t.Fatalf("moist %v dry %v", moist, dry)
	}
	wet, _ := frost.StartSprinklers(s, 0, 0.5)
	near(t, wet, -2.8, 1e-9)
	if _, err := frost.StartSprinklers(s, -8, 9); err == nil {
		t.Fatal("margin")
	}
	if _, err := frost.StartSprinklers(s, -35, 0.5); err == nil || !strings.Contains(err.Error(), "-30 to 25") {
		t.Fatalf("got %v", err)
	}
}
