package canopy_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/canopy"
)

func TestParseQuadrat(t *testing.T) {
	got, err := canopy.ParseQuadrat("LL, G\nlcl;-  0\tSLL")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"LL", "", "LCL", "", "", "SLL"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q", got)
	}
	if _, err := canopy.ParseQuadrat("  "); err == nil {
		t.Fatal("nothing to count")
	}
	if _, err := canopy.ParseQuadrat("LL LXL"); err == nil || !strings.Contains(err.Error(), "insertion 2") {
		t.Fatalf("got %v", err)
	}
}

func TestCountAnOpenCanopy(t *testing.T) {
	// ten insertions: three gaps, the rest one or two leaves with outside clusters
	ins, _ := canopy.ParseQuadrat("G L LL CL G LC L LL G LCL")
	q, err := canopy.Count(ins)
	if err != nil {
		t.Fatal(err)
	}
	near(t, q.Gaps, 0.3, 1e-12)
	// L LL CL LC L LL LCL: 10 leaves over 10 insertions
	near(t, q.LeafLayers, 1.0, 1e-12)
	near(t, q.InteriorLeaves, 0, 0)
	if q.Clusters != 3 {
		t.Fatalf("clusters %d", q.Clusters)
	}
	// the cluster in LCL is inside
	near(t, q.InteriorClusters, 1.0/3, 1e-12)
	if len(q.Findings) != 0 {
		t.Fatalf("got %v", q.Findings)
	}
}

func TestCountADenseCanopy(t *testing.T) {
	ins, _ := canopy.ParseQuadrat("LLLL LLCLL LLL LCCL LLLLL LLCL LLL LLLL LCLL LLL")
	q, err := canopy.Count(ins)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(q.Findings, "; ")
	for _, want := range []string{"0% gaps, below 20%", "leaf layer number of 3.4", "interior leaves", "interior clusters"} {
		if !strings.Contains(all, want) {
			t.Fatalf("want %q in %v", want, q.Findings)
		}
	}
}

func TestCountAThinCanopy(t *testing.T) {
	ins, _ := canopy.ParseQuadrat("G G G G G L G L G G G L")
	q, _ := canopy.Count(ins)
	all := strings.Join(q.Findings, "; ")
	if !strings.Contains(all, "the canopy is thin") || !strings.Contains(all, "too little leaf") {
		t.Fatalf("got %v", q.Findings)
	}
	if q.InteriorClusters != 0 || q.InteriorLeaves != 0 {
		t.Fatal("nothing interior")
	}
}

func TestCountNeedsEnoughInsertions(t *testing.T) {
	if _, err := canopy.Count([]string{"L", "LL"}); err == nil || !strings.Contains(err.Error(), "too few") {
		t.Fatalf("got %v", err)
	}
}
