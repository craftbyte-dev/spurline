package budget_test

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/budget"
	"github.com/craftbyte-dev/spurline/establish"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func prices(t *testing.T) budget.Prices {
	t.Helper()
	f, err := os.Open("../../examples/prices.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p, err := budget.ReadPrices(f)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadPrices(t *testing.T) {
	p := prices(t)
	if p.Currency != "USD" || p.Wage != 24.5 || p.Items["grafted vines"] != 4.6 || p.PerHa["planting"] != 2400 {
		t.Fatalf("got %+v", p)
	}
	for _, c := range []struct{ text, want string }{
		{`{"currency": "EUR", "colour": "red"}`, "unknown field"},
		{`{"items": {}}`, "no currency"},
		{`{"currency": "EUR", "wage": -1}`, "wage of -1"},
		{`{"currency": "EUR", "items": {"stakes": -1}}`, "stakes at -1"},
		{`{"currency": "EUR", "per_ha": {"ripping": -5}}`, "ripping at -5 a hectare"},
		{`[`, "not a price list"},
	} {
		if _, err := budget.ReadPrices(strings.NewReader(c.text)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: got %v", c.text, err)
		}
	}
}

func TestEstablish(t *testing.T) {
	items := []establish.Item{
		{Name: "grafted vines", Quantity: 1000, Unit: "vines"},
		{Name: "stakes", Quantity: 1000, Unit: "stakes"},
		{Name: "gold leaf", Quantity: 1, Unit: "sheets"},
	}
	c, err := budget.Establish(items, 20000, prices(t))
	if err != nil {
		t.Fatal(err)
	}
	// 4600 for vines, 550 for stakes, and 8800 a hectare of jobs over two hectares
	near(t, c.Total, 4600+550+2*8800, 1e-9)
	if len(c.Missing) != 1 || c.Missing[0] != "gold leaf" {
		t.Fatalf("missing %v", c.Missing)
	}
	if len(c.Lines) != 5 || c.Lines[2].Name != "planting" || c.Lines[2].Quantity != 2 {
		t.Fatalf("got %+v", c.Lines)
	}
	if _, err := budget.Establish(items, 0, prices(t)); err == nil {
		t.Fatal("no area")
	}
	l := budget.Labour(450, prices(t))
	near(t, l.Cost, 450*24.5, 1e-9)
}
