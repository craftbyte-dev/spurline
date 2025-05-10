package lint_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/lint"
	"github.com/craftbyte-dev/spurline/vineyard"
)

func load(t *testing.T) vineyard.Vineyard {
	t.Helper()
	f, err := os.Open("../../examples/carrow-hill.json")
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

func messages(fs []lint.Finding) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.String())
	}
	return strings.Join(out, "\n")
}

func TestTheExampleIsClean(t *testing.T) {
	fs := lint.Run(load(t))
	if len(fs) != 0 {
		t.Fatalf("got\n%s", messages(fs))
	}
	if lint.Worst(fs) != -1 {
		t.Fatal("no findings, no worst")
	}
}

func TestEachRuleFindsItsFault(t *testing.T) {
	cases := []struct {
		change func(v *vineyard.Vineyard)
		rule   string
		sev    lint.Severity
		want   string
	}{
		{func(v *vineyard.Vineyard) { v.Blocks[0].Vines = 9000 }, "vine-count", lint.Error, "more than 1.90 ha"},
		{func(v *vineyard.Vineyard) { v.Blocks[0].Vines = 4000 }, "vine-count", lint.Warning, "are rows missing"},
		{func(v *vineyard.Vineyard) { v.Blocks[3].RowSpace = 1.8; v.Blocks[3].Vines = 6000 }, "row-width", lint.Warning, "Scott Henry needs rows at least 2.0 m"},
		{func(v *vineyard.Vineyard) { v.Blocks[4].Planted = 2025 }, "first-crop", lint.Error, "before it was planted in 2025"},
		{func(v *vineyard.Vineyard) { v.Blocks[4].Planted = 2023 }, "first-crop", lint.Warning, "in only its second leaf"},
		{func(v *vineyard.Vineyard) { v.Blocks[1].Harvests[2].Brix = 0 }, "harvest-figures", lint.Note, "has no Brix"},
		{func(v *vineyard.Vineyard) { v.Blocks[1].Harvests[2].Brix = 12 }, "harvest-figures", lint.Warning, "too green"},
		{func(v *vineyard.Vineyard) { v.Blocks[1].Harvests[2].PH = 4.5 }, "harvest-figures", lint.Warning, "a juice pH of 4.50"},
		{func(v *vineyard.Vineyard) { v.Blocks[1].Harvests[2].Tonnes = 60 }, "harvest-figures", lint.Warning, "t/ha in 2024 is more than"},
		{func(v *vineyard.Vineyard) { v.Blocks[0].Harvests[2].Date = v.Blocks[0].Sprays[9].Date }, "pre-harvest", lint.Error,
			"0 days after Boscalid on 2024-08-24, inside its 14 day interval"},
		{func(v *vineyard.Vineyard) { v.Blocks[2].Sprays[4].Product = "Myclobutanil" }, "frac-rotation", lint.Warning,
			"group 3 sprayed on 2024-06-12 and again on 2024-06-26"},
		{func(v *vineyard.Vineyard) {
			for _, i := range []int{0, 1, 6} {
				v.Blocks[3].Sprays[i].Product = "Myclobutanil"
			}
		}, "frac-season", lint.Warning, "group 3 sprayed 5 times in the 2024 season, past the 3"},
	}
	for _, c := range cases {
		v := load(t)
		c.change(&v)
		fs := lint.Run(v)
		found := false
		for _, f := range fs {
			if f.Rule == c.rule && f.Severity == c.sev && strings.Contains(f.Message, c.want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("want %s %s %q, got\n%s", c.rule, c.sev, c.want, messages(fs))
		}
	}
}

func TestFindingsSortWorstFirst(t *testing.T) {
	v := load(t)
	v.Blocks[1].Harvests[2].Brix = 0
	v.Blocks[4].Harvests = v.Blocks[4].Harvests[2:]
	v.Blocks[4].Planted = 2025
	v.Blocks[0].Vines = 4000
	fs := lint.Run(v)
	if len(fs) != 3 || fs[0].Severity != lint.Error || fs[2].Severity != lint.Note {
		t.Fatalf("got\n%s", messages(fs))
	}
	if lint.Worst(fs) != lint.Error {
		t.Fatal("worst")
	}
	if !strings.HasPrefix(fs[0].String(), "B5: error: picked on") {
		t.Fatalf("got %q", fs[0].String())
	}
	if (lint.Finding{Rule: "x", Message: "m"}).String() != "vineyard: note: m [x]" {
		t.Fatal("a finding with no block is the vineyard's")
	}
}

func TestSouthernSeasonsSpanTheNewYear(t *testing.T) {
	f, err := os.Open("../../examples/tarrawin.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	v, err := vineyard.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	// a third strobilurin in January makes three in the season that began in October
	v.Blocks[0].Sprays[3].Product = "Trifloxystrobin"
	fs := lint.Run(v)
	if !strings.Contains(messages(fs), "group 11 sprayed 3 times in the 2024 season, past the 2") {
		t.Fatalf("got\n%s", messages(fs))
	}
	if !strings.Contains(messages(fs), "group 11 sprayed on 2023-12-01 and again on 2023-12-22") {
		t.Fatalf("got\n%s", messages(fs))
	}
}

func TestRules(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range lint.Rules {
		if r.About == "" || seen[r.Name] {
			t.Fatalf("rule %q", r.Name)
		}
		seen[r.Name] = true
		got, ok := lint.RuleNamed(strings.ToUpper(r.Name))
		if !ok || got.Name != r.Name {
			t.Fatalf("%s not found", r.Name)
		}
	}
	if _, ok := lint.RuleNamed("spelling"); ok {
		t.Fatal("no such rule")
	}
	if lint.Warning.String() != "warning" {
		t.Fatal("severity names")
	}
}
