package nutrition_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/nutrition"
)

func level(j nutrition.Judgement, n string) nutrition.Level {
	for _, x := range j.Nutrients {
		if x.Range.Nutrient == n {
			return x.Level
		}
	}
	return ""
}

func TestJudgeABalancedSample(t *testing.T) {
	j, err := nutrition.Judge("bloom", map[string]float64{"N": 2.1, "P": 0.31, "K": 1.9, "Ca": 1.8, "Mg": 0.38, "B": 34, "Zn": 41})
	if err != nil {
		t.Fatal(err)
	}
	if len(j.Findings) != 0 || len(j.Nutrients) != 7 {
		t.Fatalf("got %+v", j)
	}
	if math.Abs(j.KMg-1.9/0.38) > 1e-12 {
		t.Fatalf("K to Mg %v", j.KMg)
	}
}

func TestJudgeFindsShortagesAndExcess(t *testing.T) {
	j, err := nutrition.Judge("Bloom", map[string]float64{"N": 1.0, "K": 1.4, "Mg": 0.15, "B": 60, "Zn": 22})
	if err != nil {
		t.Fatal(err)
	}
	if level(j, "N") != nutrition.Deficient || level(j, "K") != nutrition.Low || level(j, "B") != nutrition.High ||
		level(j, "Zn") != nutrition.Low || level(j, "Mg") != nutrition.Deficient {
		t.Fatalf("got %+v", j.Nutrients)
	}
	all := strings.Join(j.Findings, "; ")
	for _, want := range []string{"N deficient: 1 %, well below 1.6", "K low", "B high: 60 ppm", "K to Mg of 9.3, above 7"} {
		if !strings.Contains(all, want) {
			t.Fatalf("want %q in %v", want, j.Findings)
		}
	}
	m, _ := nutrition.Judge("veraison", map[string]float64{"K": 1.2, "Mg": 0.5})
	if !strings.Contains(strings.Join(m.Findings, ";"), "magnesium is crowding out potassium") {
		t.Fatalf("got %v", m.Findings)
	}
	none, _ := nutrition.Judge("veraison", map[string]float64{"N": 1})
	if !math.IsNaN(none.KMg) {
		t.Fatal("no ratio without both")
	}
}

func TestJudgeRefuses(t *testing.T) {
	cases := []struct {
		stage  string
		sample map[string]float64
		want   string
	}{
		{"harvest", map[string]float64{"N": 1}, "bloom or veraison"},
		{"bloom", map[string]float64{}, "no nutrients"},
		{"bloom", map[string]float64{"Se": 1}, `no range for "Se"`},
		{"bloom", map[string]float64{"N": -1}, "N of -1"},
	}
	for _, c := range cases {
		if _, err := nutrition.Judge(c.stage, c.sample); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}

func TestReadLab(t *testing.T) {
	text := "# lab 24-0613, petioles at bloom\nblock,N,P,K,Mg,B\nB1,2.1,0.31,1.9,0.38,34\nB2,1.5,,1.3,0.21,22\n"
	got, err := nutrition.ReadLab(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].Block != "B2" || got[1].Values["K"] != 1.3 {
		t.Fatalf("got %+v", got)
	}
	if _, ok := got[1].Values["P"]; ok {
		t.Fatal("an empty cell is not a value")
	}
	for _, c := range []struct{ text, want string }{
		{"", "no header"},
		{"N,P\n1,2\n", "no block column"},
		{"block,N\n", "no samples"},
		{"block,N\nB1,x\n", "not a number"},
		{"block,N\n\"B1,1\n", "extraneous"},
	} {
		if _, err := nutrition.ReadLab(strings.NewReader(c.text)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: got %v", c.text, err)
		}
	}
}
