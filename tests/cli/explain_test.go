package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
	"github.com/craftbyte-dev/spurline/explain"
)

func TestExplainListsAndShows(t *testing.T) {
	r := run("explain")
	code(t, r, cli.OK)
	contains(t, r, "topic", "degree-days", "resistance", "the Huglin index")
	r = run("explain", "ripeness")
	code(t, r, cli.OK)
	contains(t, r, "ripeness: following fruit to harvest", "Sugar per berry", "Used by: ripeness.")
	r = run("explain", "help")
	if r.code != cli.Usage || !strings.Contains(r.err, "spurline explain lists them") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	r = run("explain", "huglin")
	if r.code != cli.Usage || !strings.Contains(r.err, "perhaps indices") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	r = run("explain", "resistance")
	code(t, r, cli.OK)
	if strings.Contains(r.out, "Used by") {
		t.Fatal("no command points at it")
	}
}

func TestEveryCommandPointsAtARealTopic(t *testing.T) {
	see := cli.SeeAlso()
	for cmd, topic := range see {
		if _, err := explain.Named(topic); err != nil {
			t.Fatalf("%s points at %q: %v", cmd, topic, err)
		}
	}
	for _, name := range cli.Commands() {
		switch name {
		case "new", "schema", "explain", "map", "completion":
			continue
		}
		if _, ok := see[name]; !ok {
			t.Fatalf("%s has no explain topic", name)
		}
		r := run("help", name)
		contains(t, r, "see: spurline explain "+see[name])
	}
}

func TestEveryCommandIsInAGroup(t *testing.T) {
	placed := map[string]bool{}
	for _, cmds := range cli.Groups() {
		for _, c := range cmds {
			placed[c] = true
		}
	}
	for _, name := range cli.Commands() {
		if !placed[name] {
			t.Fatalf("%s is in no group", name)
		}
	}
	if strings.Contains(run("help").out, "other:") {
		t.Fatal("nothing falls into other")
	}
}

func TestTopicsAreWhole(t *testing.T) {
	all := explain.All()
	if len(all) < 20 {
		t.Fatalf("only %d topics", len(all))
	}
	for i, tp := range all {
		if tp.Summary == "" || len(tp.Text) < 200 {
			t.Fatalf("%s is thin", tp.Name)
		}
		if i > 0 && all[i-1].Name >= tp.Name {
			t.Fatal("in order")
		}
	}
}
