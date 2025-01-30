package rootstock_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/rootstock"
)

func TestNamed(t *testing.T) {
	cases := map[string]string{
		"1103P": "1103P", "1103 Paulsen": "1103P", "1103-paulsen": "1103P", "kober 5bb": "5BB",
		"101-14": "101-14 Mgt", "101-14 Mgt.": "101-14 Mgt", "Salt Creek": "Ramsey",
		"ungrafted": "own roots", "st george": "Rupestris St George",
	}
	for in, want := range cases {
		s, err := rootstock.Named(in)
		if err != nil || s.Name != want {
			t.Fatalf("%q: got %q %v", in, s.Name, err)
		}
	}
	if _, err := rootstock.Named("AXR1"); err == nil {
		t.Fatal("AXR1 failed in California and is not offered")
	}
}

func TestCatalogueIsWhole(t *testing.T) {
	all := rootstock.All()
	if len(all) < 15 {
		t.Fatalf("only %d stocks", len(all))
	}
	for _, s := range all {
		for _, r := range []int{s.Vigour, s.Phylloxera, s.Nematodes, s.Salt, s.Drought, s.Wet} {
			if r < 1 || r > 5 {
				t.Fatalf("%s: rating %d", s.Name, r)
			}
		}
		if s.Lime <= 0 || s.Lime > 40 {
			t.Fatalf("%s: lime %g", s.Name, s.Lime)
		}
		if s.Ripening != "advances" && s.Ripening != "neutral" && s.Ripening != "delays" {
			t.Fatalf("%s: ripening %q", s.Name, s.Ripening)
		}
		if s.Parentage == "" || s.Notes == "" {
			t.Fatalf("%s: incomplete", s.Name)
		}
	}
}

func names(cs []rootstock.Choice) []string {
	var out []string
	for _, c := range cs {
		out = append(out, c.Stock.Name)
	}
	return out
}

func TestChalkRulesOutTheRipariaStocks(t *testing.T) {
	ok, out, err := rootstock.Recommend(rootstock.Site{Phylloxera: true, Lime: 30})
	if err != nil {
		t.Fatal(err)
	}
	got := names(ok)
	if len(got) != 2 || !(got[0] == "41B" || got[0] == "Fercal") {
		t.Fatalf("on chalk only 41B and Fercal remain, got %v", got)
	}
	found := false
	for _, r := range out {
		if r.Stock.Name == "Riparia Gloire" {
			found = strings.Contains(r.Reason, "stands 6% active lime")
		}
		if r.Stock.Name == "own roots" && !strings.Contains(r.Reason, "phylloxera") {
			t.Fatalf("own roots out for the wrong reason: %s", r.Reason)
		}
	}
	if !found {
		t.Fatal("riparia gloire should be ruled out by lime")
	}
	if len(ok)+len(out) != len(rootstock.All()) {
		t.Fatal("every stock is either a choice or ruled out")
	}
}

func TestDryHotSandPicksTheDroughtStocks(t *testing.T) {
	ok, _, err := rootstock.Recommend(rootstock.Site{Phylloxera: true, Nematodes: true, Dry: true,
		Salinity: 3, Lime: 2, Vigour: "high"})
	if err != nil {
		t.Fatal(err)
	}
	top := ok[0].Stock.Name
	if top != "Ramsey" && top != "1103P" && top != "140Ru" {
		t.Fatalf("got %v", names(ok)[:4])
	}
	for _, c := range ok {
		if c.Stock.Name == "Riparia Gloire" && c.Score >= ok[0].Score {
			t.Fatal("a shallow devigorating stock cannot top a dry site")
		}
	}
}

func TestWetFertileGroundWantsLowVigour(t *testing.T) {
	ok, _, err := rootstock.Recommend(rootstock.Site{Phylloxera: true, Wet: true, Lime: 3, Vigour: "low"})
	if err != nil {
		t.Fatal(err)
	}
	top := names(ok)[:3]
	joined := strings.Join(top, ",")
	if !strings.Contains(joined, "101-14 Mgt") && !strings.Contains(joined, "1616C") {
		t.Fatalf("got %v", top)
	}
	for _, c := range ok {
		if c.Stock.Name == "101-14 Mgt" {
			if !strings.Contains(strings.Join(c.Reasons, ","), "the vigour wanted") {
				t.Fatalf("reasons %v", c.Reasons)
			}
		}
	}
}

func TestSaltAndNematodesRuleOut(t *testing.T) {
	_, out, _ := rootstock.Recommend(rootstock.Site{Salinity: 6, Nematodes: true})
	why := map[string]string{}
	for _, r := range out {
		why[r.Stock.Name] = r.Reason
	}
	if !strings.Contains(why["41B"], "nematodes") {
		t.Fatalf("41B: %q", why["41B"])
	}
	if !strings.Contains(why["3309C"], "salt") {
		t.Fatalf("3309C: %q", why["3309C"])
	}
}

func TestNearTheLimeLimitIsMarked(t *testing.T) {
	ok, _, _ := rootstock.Recommend(rootstock.Site{Lime: 18})
	for _, c := range ok {
		if c.Stock.Name == "420A" && !strings.Contains(strings.Join(c.Reasons, ","), "near its lime limit") {
			t.Fatalf("420A at 18%% of its 20%%: %v", c.Reasons)
		}
	}
}

func TestRecommendRefusesNonsense(t *testing.T) {
	for _, s := range []rootstock.Site{{Vigour: "huge"}, {Lime: -1}, {Lime: 70}, {Salinity: 30}} {
		if _, _, err := rootstock.Recommend(s); err == nil {
			t.Fatalf("%+v should be refused", s)
		}
	}
}
