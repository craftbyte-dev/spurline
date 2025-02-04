package climate_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/climate"
)

// steady builds a record of every day from one date to another at the given least and
// greatest temperatures, with a millimetre of rain each day.
func steady(t *testing.T, from, to string, lo, hi float64) climate.Record {
	t.Helper()
	var b strings.Builder
	b.WriteString("date,min,max,rain\n")
	for d := day(from); !d.After(day(to)); d = d.AddDate(0, 0, 1) {
		fmt.Fprintf(&b, "%s,%g,%g,1\n", d.Format("2006-01-02"), lo, hi)
	}
	r, err := climate.Read(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSeasonIndicesOfASteadySeason(t *testing.T) {
	r := steady(t, "2024-03-01", "2024-11-15", 10, 26)
	ix, err := r.SeasonIndices(2024, 38.5, climate.Average)
	if err != nil {
		t.Fatal(err)
	}
	// 214 days of April to October at a mean of 18: 8 a day
	near(t, ix.GDD, 214*8, 1e-9)
	if ix.Region.Name != "III" {
		t.Fatalf("region %s", ix.Region.Name)
	}
	// Huglin, April to September, 183 days of (8 + 16) / 2
	near(t, ix.Huglin, 183*12, 1e-9)
	if ix.HuglinClass != "warm temperate" {
		t.Fatalf("huglin class %s", ix.HuglinClass)
	}
	// a spread of 16 adds three quarters to the mean's 8, which the cap of 9 allows
	near(t, ix.BEDD, 214*8.75, 1e-9)
	near(t, ix.CoolNight, 10, 1e-12)
	if ix.CoolClass != "very cool nights" || ix.GSTClass != "warm" {
		t.Fatalf("%s %s", ix.CoolClass, ix.GSTClass)
	}
	near(t, ix.GST, 18, 1e-12)
	near(t, ix.Rain, 214, 1e-9)
	if ix.Frosts != 0 || ix.Hot != 0 || ix.Complete != 1 {
		t.Fatalf("got %+v", ix)
	}
}

func TestSeasonIndicesInTheSouth(t *testing.T) {
	r := steady(t, "2023-09-01", "2024-05-31", 14, 30)
	ix, err := r.SeasonIndices(2024, -34.9, climate.Average)
	if err != nil {
		t.Fatal(err)
	}
	// October 2023 to April 2024 is 213 days, 2024 being a leap year
	near(t, ix.GDD, 213*12, 1e-9)
	near(t, ix.CoolNight, 14, 1e-12)
	if ix.CoolClass != "temperate nights" {
		t.Fatal(ix.CoolClass)
	}
}

func TestHigherLatitudesGetLongerDays(t *testing.T) {
	r := steady(t, "2024-04-01", "2024-10-31", 8, 22)
	low, _ := r.SeasonIndices(2024, 38, climate.Average)
	high, _ := r.SeasonIndices(2024, 49.5, climate.Average)
	near(t, high.Huglin/low.Huglin, 1.06, 1e-9)
	if high.BEDD <= low.BEDD {
		t.Fatal("BEDD gains with latitude too")
	}
	cases := map[float64]float64{30: 1, 41: 1.02, 43: 1.03, -45: 1.04, 47: 1.05, 52: 1.06}
	for lat, k := range cases {
		near(t, climate.HuglinLength(lat), k, 1e-12)
	}
	near(t, climate.BEDDLength(35), 1, 0)
	near(t, climate.BEDDLength(50), 1.045, 1e-12)
	near(t, climate.BEDDLength(70), 1+15*0.0045, 1e-12)
}

func TestBEDDCapsAndNarrowSpreads(t *testing.T) {
	hot := steady(t, "2024-04-01", "2024-10-31", 22, 34)
	ix, _ := hot.SeasonIndices(2024, 30, climate.Average)
	near(t, ix.BEDD, 214*9, 1e-9)
	if ix.HuglinClass != "very warm" || ix.GSTClass != "too hot" || ix.Region.Name != "V" {
		t.Fatalf("got %+v", ix)
	}
	// a spread of 6 takes a whole degree off each day's 8
	maritime := steady(t, "2024-04-01", "2024-10-31", 15, 21)
	ix, _ = maritime.SeasonIndices(2024, 30, climate.Average)
	near(t, ix.BEDD, 214*7, 1e-9)
}

func TestFrostsAndHotDaysAreCounted(t *testing.T) {
	r, err := climate.Read(strings.NewReader("date,min,max\n2024-04-01,-2,12\n2024-04-02,0,14\n" +
		"2024-07-15,22,38\n2024-07-16,21,35\n"))
	if err != nil {
		t.Fatal(err)
	}
	ix, err := r.SeasonIndices(2024, 45, climate.Sine)
	if err != nil {
		t.Fatal(err)
	}
	if ix.Frosts != 2 || ix.Hot != 1 {
		t.Fatalf("frosts %d hot %d", ix.Frosts, ix.Hot)
	}
	if !math.IsNaN(ix.CoolNight) || ix.CoolClass != "not kept" {
		t.Fatal("a record without September has no cool night index")
	}
	if ix.Complete > 0.02 {
		t.Fatalf("complete %v", ix.Complete)
	}
}

func TestSeasonIndicesRefuses(t *testing.T) {
	r := steady(t, "2024-04-01", "2024-04-10", 8, 20)
	if _, err := r.SeasonIndices(2023, 45, climate.Average); err == nil ||
		!strings.Contains(err.Error(), "no days in the 2023 season") {
		t.Fatalf("got %v", err)
	}
	if _, err := r.SeasonIndices(2024, 75, climate.Average); err == nil {
		t.Fatal("no vines at 75 degrees")
	}
}
