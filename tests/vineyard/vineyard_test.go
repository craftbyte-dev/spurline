package vineyard_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/vineyard"
)

const example = "../../examples/carrow-hill.json"

func load(t *testing.T) vineyard.Vineyard {
	t.Helper()
	f, err := os.Open(example)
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

func TestParseTheExample(t *testing.T) {
	v := load(t)
	if v.Name != "Carrow Hill" || v.Latitude != 45.2 || len(v.Blocks) != 5 || len(v.Products) != 7 {
		t.Fatalf("got %s %v %d %d", v.Name, v.Latitude, len(v.Blocks), len(v.Products))
	}
	b, ok := v.Block("b2")
	if !ok || b.Variety != "Pinot noir" || len(b.Harvests) != 4 || len(b.Corners) != 4 {
		t.Fatalf("got %+v", b)
	}
	if got := b.Picked(2024); got != 16.3 {
		t.Fatalf("picked %v", got)
	}
	if b.Picked(2023) != 18.8 || b.Picked(2021) != 0 {
		t.Fatal("18.8 t in 2023 and nothing in 2021")
	}
	if _, ok := v.Block("B9"); ok {
		t.Fatal("no block B9")
	}
	p, ok := v.Product("sulfur")
	if !ok || p.FRAC != "M02" || p.PHI != 1 {
		t.Fatalf("got %+v", p)
	}
	if _, ok := v.Product("DDT"); ok {
		t.Fatal("not listed")
	}
	ids := []string{}
	for _, b := range v.Sorted() {
		ids = append(ids, b.ID)
	}
	if strings.Join(ids, ",") != "B1,B2,B3,B4,B5" {
		t.Fatalf("got %v", ids)
	}
}

func TestDatesRoundTrip(t *testing.T) {
	var d vineyard.Date
	if err := json.Unmarshal([]byte(`"2024-10-04"`), &d); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(d)
	if string(b) != `"2024-10-04"` {
		t.Fatalf("got %s", b)
	}
	if err := json.Unmarshal([]byte(`"4 October"`), &d); err == nil {
		t.Fatal("not a date")
	}
	if err := json.Unmarshal([]byte(`20241004`), &d); err == nil {
		t.Fatal("a number is not a date")
	}
}

func mutate(t *testing.T, change func(map[string]any)) string {
	t.Helper()
	raw, err := os.ReadFile(example)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	change(doc)
	out, _ := json.Marshal(doc)
	return string(out)
}

func block(doc map[string]any, i int) map[string]any {
	return doc["blocks"].([]any)[i].(map[string]any)
}

func TestCheckFindsEveryFault(t *testing.T) {
	cases := []struct {
		change func(map[string]any)
		want   string
	}{
		{func(d map[string]any) { d["name"] = " " }, "has no name"},
		{func(d map[string]any) { d["latitude"] = 70.0 }, "latitude of 70"},
		{func(d map[string]any) { d["elevation_m"] = 9000.0 }, "elevation"},
		{func(d map[string]any) { d["blocks"] = []any{} }, "no blocks"},
		{func(d map[string]any) { block(d, 1)["id"] = "B1" }, "block B1 is listed twice"},
		{func(d map[string]any) { block(d, 1)["id"] = "" }, "has no id"},
		{func(d map[string]any) { block(d, 0)["variety"] = "Concord" }, "no variety"},
		{func(d map[string]any) { block(d, 0)["rootstock"] = "AXR1" }, "no rootstock"},
		{func(d map[string]any) { block(d, 0)["trellis"] = "espalier" }, "no trellis system"},
		{func(d map[string]any) { block(d, 0)["planted"] = 1700.0 }, "planted in 1700"},
		{func(d map[string]any) { block(d, 0)["vines"] = 3.0 }, "rows of 3 vines"},
		{func(d map[string]any) { block(d, 0)["area_ha"] = 0.0 }, "an area of 0"},
		{func(d map[string]any) { block(d, 0)["row_spacing_m"] = 9.0 }, "a spacing of 9"},
		{func(d map[string]any) { block(d, 0)["bearing"] = 200.0 }, "bearing of 200"},
		{func(d map[string]any) {
			block(d, 0)["sprays"].([]any)[0].(map[string]any)["product"] = "DDT"
		}, `"DDT" is not among the products`},
		{func(d map[string]any) { block(d, 0)["sprays"].([]any)[0].(map[string]any)["rate"] = -1.0 }, "a rate of -1"},
		{func(d map[string]any) { block(d, 0)["harvests"].([]any)[0].(map[string]any)["brix"] = 50.0 }, "at 50 Brix"},
		{func(d map[string]any) { block(d, 0)["estimates"].([]any)[0].(map[string]any)["tonnes"] = -2.0 }, "an estimate of -2"},
		{func(d map[string]any) { d["products"].([]any)[1].(map[string]any)["name"] = "Sulfur" }, `"Sulfur" is listed twice`},
		{func(d map[string]any) { d["products"].([]any)[1].(map[string]any)["name"] = "" }, "product 2 has no name"},
		{func(d map[string]any) { d["products"].([]any)[1].(map[string]any)["phi_days"] = 400.0 }, "pre harvest interval"},
	}
	for _, c := range cases {
		_, err := vineyard.Parse(strings.NewReader(mutate(t, c.change)))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("want %q, got %v", c.want, err)
		}
	}
}

func TestParseRefusesWhatIsNotARecord(t *testing.T) {
	cases := []struct{ text, want string }{
		{"", "not a vineyard record"},
		{"[]", "not a vineyard record"},
		{`{"name": "x", "colour": "red"}`, "unknown field"},
		{`{"name": "x"} {}`, "more follows"},
		{`{"name": "x", "blocks": [{"id": "a", "sprays": [{"date": "May"}]}]}`, "not a date"},
		{`{"name": "x", "blocks": [{"id": "a", "sprays": [{"product": "Sulfur"}]}], "latitude": 45}`, "spray 1: no date"},
	}
	for _, c := range cases {
		_, err := vineyard.Parse(strings.NewReader(c.text))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: got %v", c.text, err)
		}
	}
}
