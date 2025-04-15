package spray_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/spray"
)

func TestLeafWallAndVolume(t *testing.T) {
	near(t, spray.LeafWall(1.2, 2.4), 10000, 1e-9)
	near(t, spray.RowVolume(1.2, 0.5, 2.4), 2500, 1e-9)
}

func TestDoseScalesToTheCanopy(t *testing.T) {
	full, err := spray.Dose(spray.Canopy{Height: 1.2, Width: 0.5, Rows: 2.4}, 2)
	if err != nil {
		t.Fatal(err)
	}
	near(t, full.Share, 1, 1e-12)
	near(t, full.Dose, 2, 1e-12)
	near(t, full.Water, 250, 1e-9)
	// a spring canopy a third of the height takes a third of the dose
	spring, _ := spray.Dose(spray.Canopy{Height: 0.4, Width: 0.3, Rows: 2.4}, 2)
	near(t, spring.Dose, 2.0/3, 1e-12)
	near(t, spring.Water, 50, 1e-9)
	// a canopy taller than the reference never takes more than the label
	big, _ := spray.Dose(spray.Canopy{Height: 1.8, Width: 0.6, Rows: 2}, 2)
	near(t, big.Dose, 2, 1e-12)
	if big.Wall <= spray.ReferenceWall {
		t.Fatal("the wall is reported as it is")
	}
}

func TestDoseRefuses(t *testing.T) {
	cases := []struct {
		c     spray.Canopy
		label float64
		want  string
	}{
		{spray.Canopy{Height: 0, Width: 0.5, Rows: 2.4}, 1, "high"},
		{spray.Canopy{Height: 1, Width: 5, Rows: 2.4}, 1, "wide"},
		{spray.Canopy{Height: 1, Width: 0.5, Rows: 0.4}, 1, "no alley"},
		{spray.Canopy{Height: 1, Width: 0.5, Rows: 2.4}, 0, "label dose"},
	}
	for _, c := range cases {
		if _, err := spray.Dose(c.c, c.label); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c.c, err)
		}
	}
}
