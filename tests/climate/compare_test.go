package climate_test

import (
	"os"
	"testing"

	"github.com/craftbyte-dev/spurline/climate"
)

func readFile(t *testing.T, path string) climate.Record {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := climate.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCompareTwoSeasons(t *testing.T) {
	a := readFile(t, "../../examples/carrow-hill-2023.csv")
	b := readFile(t, "../../examples/carrow-hill-2024.csv")
	c, err := climate.Compare(a, b, 2023, 2024, 45.2, climate.Average)
	if err != nil {
		t.Fatal(err)
	}
	if c.Before.Year != 2023 || c.After.Year != 2024 || len(c.Changes) != 8 || len(c.Months) != 7 {
		t.Fatalf("got %+v", c)
	}
	gdd := c.Changes[0]
	if gdd.Name != "degree days" || gdd.Before != c.Before.GDD || gdd.Delta() != c.After.GDD-c.Before.GDD {
		t.Fatalf("got %+v", gdd)
	}
	sum := 0.0
	for _, m := range c.Months {
		sum += m.After
	}
	near(t, sum, c.After.GDD, 1e-6)
	if c.Months[0].Month.String() != "April" || c.Months[6].Month.String() != "October" {
		t.Fatal("April to October")
	}
	// the warmer 2024 reached the same heat earlier
	if c.After.GDD > c.Before.GDD && c.Lag > 0 {
		t.Fatalf("lag %d", c.Lag)
	}
}

func TestCompareASeasonWithItself(t *testing.T) {
	b := readFile(t, "../../examples/carrow-hill-2024.csv")
	c, err := climate.Compare(b, b, 2024, 2024, 45.2, climate.Sine)
	if err != nil {
		t.Fatal(err)
	}
	for _, ch := range c.Changes {
		if ch.Delta() != 0 {
			t.Fatalf("%s changed", ch.Name)
		}
	}
	if c.Lag != 0 {
		t.Fatal("no lag against itself")
	}
}

func TestCompareRefuses(t *testing.T) {
	b := readFile(t, "../../examples/carrow-hill-2024.csv")
	if _, err := climate.Compare(b, b, 2019, 2024, 45.2, climate.Average); err == nil {
		t.Fatal("no 2019 season")
	}
	if _, err := climate.Compare(b, b, 2024, 2019, 45.2, climate.Average); err == nil {
		t.Fatal("no 2019 season")
	}
}
