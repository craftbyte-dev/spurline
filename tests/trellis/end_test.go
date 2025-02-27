package trellis_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/trellis"
)

func TestAnchorTieOfASingleWire(t *testing.T) {
	// one wire at the tie's own height, a tie at 45 degrees: the tie carries root two times
	a := trellis.Assembly{Kind: "anchor", Height: 1.8, Reach: 1.8}
	l, err := a.Bear([]trellis.Pull{{Height: 1.8, Tension: 1000}})
	if err != nil {
		t.Fatal(err)
	}
	near(t, l.Horizontal, 1000, 1e-9)
	near(t, l.Member, 1000*math.Sqrt2, 1e-9)
	near(t, l.Down, 1000, 1e-9)
	near(t, l.Effective, 1.8, 1e-12)
}

func TestLowWiresPullLessOnTheTie(t *testing.T) {
	a := trellis.Assembly{Kind: "anchor", Height: 1.8, Reach: 1.2}
	pulls := []trellis.Pull{{Height: 0.9, Tension: 1500}, {Height: 1.2, Tension: 800}, {Height: 1.2, Tension: 800}, {Height: 1.8, Tension: 800}}
	l, err := a.Bear(pulls)
	if err != nil {
		t.Fatal(err)
	}
	near(t, l.Horizontal, 3900, 1e-9)
	near(t, l.Moment, 0.9*1500+1.2*1600+1.8*800, 1e-9)
	// the tie's horizontal part balances the moment at the tie's height
	near(t, l.Member*math.Cos(math.Atan2(1.8, 1.2)), l.Moment/1.8, 1e-9)
	far := trellis.Assembly{Kind: "anchor", Height: 1.8, Reach: 2.4}
	lf, _ := far.Bear(pulls)
	if lf.Member >= l.Member || lf.Down >= l.Down {
		t.Fatal("an anchor set further out carries less and drives the post down less")
	}
}

func TestStrutPushesThePostUp(t *testing.T) {
	s := trellis.Assembly{Kind: "strut", Height: 1.2, Reach: 1.5}
	l, err := s.Bear([]trellis.Pull{{Height: 1.2, Tension: 1000}})
	if err != nil {
		t.Fatal(err)
	}
	if l.Down >= 0 {
		t.Fatal("a strut lifts the post")
	}
	near(t, l.Member, 1000/math.Cos(math.Atan2(1.2, 1.5)), 1e-9)
}

func TestBraceCarriesItThroughTheRail(t *testing.T) {
	b := trellis.Assembly{Kind: "brace", Height: 1.5, Reach: 2.5}
	l, err := b.Bear([]trellis.Pull{{Height: 1.5, Tension: 2000}})
	if err != nil {
		t.Fatal(err)
	}
	near(t, l.Member, 2000/math.Cos(math.Atan2(1.5, 2.5)), 1e-9)
	near(t, l.Down, 0, 0)
}

func TestBearRefuses(t *testing.T) {
	cases := []struct {
		a     trellis.Assembly
		pulls []trellis.Pull
		want  string
	}{
		{trellis.Assembly{Kind: "anchor", Height: 1.8, Reach: 1.8}, nil, "no wires"},
		{trellis.Assembly{Kind: "anchor", Height: 0, Reach: 1.8}, []trellis.Pull{{Height: 1, Tension: 1}}, "outside what is built"},
		{trellis.Assembly{Kind: "anchor", Height: 1.8, Reach: 9}, []trellis.Pull{{Height: 1, Tension: 1}}, "outside what is built"},
		{trellis.Assembly{Kind: "anchor", Height: 1.8, Reach: 1.8}, []trellis.Pull{{Height: 1, Tension: -1}}, "pulling"},
		{trellis.Assembly{Kind: "deadman", Height: 1.8, Reach: 1.8}, []trellis.Pull{{Height: 1, Tension: 1}}, "no assembly"},
	}
	for _, c := range cases {
		if _, err := c.a.Bear(c.pulls); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c.a, err)
		}
	}
}

func TestChooseAnchor(t *testing.T) {
	a, ok := trellis.ChooseAnchor(4000, 1)
	if !ok || a.Name != "75 mm disc" {
		t.Fatalf("got %v %v", a, ok)
	}
	a, ok = trellis.ChooseAnchor(4000, 0.5)
	if !ok || a.Name != "125 mm disc" {
		t.Fatalf("in sand: got %v %v", a, ok)
	}
	a, ok = trellis.ChooseAnchor(20000, 0.4)
	if ok || a.Name != "200 mm disc" {
		t.Fatalf("nothing holds that in wet clay: got %v %v", a, ok)
	}
	f, err := trellis.SoilNamed("Wet Clay")
	if err != nil || f != 0.4 {
		t.Fatalf("got %v %v", f, err)
	}
	if _, err := trellis.SoilNamed("peat"); err == nil || !strings.Contains(err.Error(), "firm, gravel, loam, sand, wet clay") {
		t.Fatalf("got %v", err)
	}
}
