package report_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/climate"
	"github.com/craftbyte-dev/spurline/report"
	"github.com/craftbyte-dev/spurline/vineyard"
)

func load(t *testing.T, path string) vineyard.Vineyard {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	v, err := vineyard.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func weather(t *testing.T, path string) *climate.Record {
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
	return &r
}

func TestReportOfCarrowHill(t *testing.T) {
	v := load(t, "../../examples/carrow-hill.json")
	doc := report.Write(v, report.Options{Weather: weather(t, "../../examples/carrow-hill-2024.csv")})
	for _, want := range []string{
		"# Carrow Hill, the 2024 season", "5 blocks, 7.32 ha and 28747 vines at latitude 45.20, 180 m above the sea.",
		"## Blocks", "| B2 | Pinot noir | 777 | 101-14 Mgt | 2009 | 2.05 | 8159 | VSP |",
		"## Crop", "| B2 | 16.3 | 8.0 | 17.2 | 95% | 23.9 |", "The vineyard picked 58.3 t in 2024 against 60.8 t estimated.",
		"## Sprays", "| Sulfur | M02 | powdery | 15 | 5 |", "54 sprays in all.",
		"## Climate", "Winkler region Ib", "## Findings", "The record is clean.",
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q in\n%s", want, doc)
		}
	}
}

func TestReportOfAnEarlierSeasonAndTheSouth(t *testing.T) {
	v := load(t, "../../examples/carrow-hill.json")
	doc := report.Write(v, report.Options{Year: 2023, Weather: weather(t, "../../examples/carrow-hill-2024.csv")})
	for _, want := range []string{"the 2023 season", "| B4 | 12.4 | 10.3 | 11.2 | 111% | 21.9 |", "No sprays are recorded",
		"does not cover the season"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	south := load(t, "../../examples/tarrawin.json")
	doc = report.Write(south, report.Options{Weather: weather(t, "../../examples/tarrawin-2024.csv")})
	for _, want := range []string{"# Tarrawin, the 2024 season", "| G1 | 9.8 | 3.8 | - | - | - |", "| Sulfur | M02 | powdery |",
		"Winkler region IV", "- **error** S1: picked on 2024-03-04", "- **note** G1"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q in\n%s", want, doc)
		}
	}
}

func TestReportOfABareRecord(t *testing.T) {
	v, err := vineyard.Parse(strings.NewReader(`{"name": "Bare", "latitude": 44, "blocks": [{"id": "A", "variety": "Riesling",
		"rootstock": "SO4", "planted": 2010, "rows": 10, "vines": 3800, "area_ha": 1, "row_spacing_m": 2.5,
		"vine_spacing_m": 1, "trellis": "VSP", "sprays": [{"date": "2024-06-01", "product": "S", "rate": 1}]}],
		"products": [{"name": "S"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	doc := report.Write(v, report.Options{})
	for _, want := range []string{"# Bare\n", "| A | Riesling | - | SO4 |", "No harvests are recorded.", "| S | - | - | 1 | 1 |"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("lacks %q in\n%s", want, doc)
		}
	}
	if strings.Contains(doc, "## Climate") || strings.Contains(doc, "above the sea") {
		t.Fatal("no weather and no elevation")
	}
}
