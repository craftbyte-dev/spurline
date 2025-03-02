package establish_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/block"
	"github.com/craftbyte-dev/spurline/establish"
	"github.com/craftbyte-dev/spurline/trellis"
)

func layout(t *testing.T) block.Layout {
	t.Helper()
	s := block.Spacing{Row: 2.5, Vine: 1}
	l, err := block.Rectangle(212, 105, s, block.DefaultOptions(s))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func find(t *testing.T, items []establish.Item, name string) establish.Item {
	t.Helper()
	for _, it := range items {
		if it.Name == name {
			return it
		}
	}
	t.Fatalf("no %s in %v", name, items)
	return establish.Item{}
}

func TestBillForAVSPBlock(t *testing.T) {
	l := layout(t)
	vsp, _ := trellis.Named("VSP")
	items, err := establish.Bill(l, vsp, establish.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if v := find(t, items, "grafted vines"); v.Quantity != 8567 || !strings.Contains(v.Note, "8159 planted and 5% spare") {
		t.Fatalf("got %+v", v)
	}
	if find(t, items, "end posts").Quantity != 82 || find(t, items, "line posts").Quantity != 1599 {
		t.Fatal("posts")
	}
	if find(t, items, "earth anchors").Quantity != 82 {
		t.Fatal("anchors")
	}
	// 8200 m of row and 1.5 m each end on 41 rows, eight strands, two percent spare
	wire := find(t, items, "trellis wire")
	if wire.Quantity != 67916 {
		t.Fatalf("wire %v", wire.Quantity)
	}
	if find(t, items, "wire coils").Quantity != 105 || find(t, items, "wire tensioners").Quantity != 328 {
		t.Fatal("coils or tensioners")
	}
	// six catch and foliage strands clipped at every post
	if find(t, items, "wire clips").Quantity != 6*(1599+82) {
		t.Fatal("clips")
	}
	if find(t, items, "drip line").Quantity != 8446 || find(t, items, "drippers").Quantity != 8159 {
		t.Fatal("drip")
	}
	if find(t, items, "vine guards").Quantity != 8159 {
		t.Fatal("guards")
	}
}

func TestBillForOtherAssembliesAndSystems(t *testing.T) {
	l := layout(t)
	gdc, _ := trellis.Named("GDC")
	o := establish.DefaultOptions()
	o.Assemblies = "brace"
	o.Guards = false
	o.Emitters = 2
	items, err := establish.Bill(l, gdc, o)
	if err != nil {
		t.Fatal(err)
	}
	find(t, items, "brace rails")
	if find(t, items, "drippers").Quantity != 2*8159 {
		t.Fatal("two drippers a vine")
	}
	for _, it := range items {
		if it.Name == "wire clips" || it.Name == "vine guards" || it.Name == "earth anchors" {
			t.Fatalf("GDC without guards takes no %s", it.Name)
		}
	}
	o.Assemblies = "strut"
	items, _ = establish.Bill(l, gdc, o)
	find(t, items, "struts")
	bush, _ := trellis.Named("Bush")
	items, _ = establish.Bill(l, bush, establish.DefaultOptions())
	for _, it := range items {
		if it.Name == "trellis wire" || it.Name == "end posts" {
			t.Fatal("a bush vineyard has no trellis")
		}
	}
	find(t, items, "stakes")
	o = establish.DefaultOptions()
	o.Anchors = false
	o.Emitters = 0
	items, _ = establish.Bill(l, gdc, o)
	for _, it := range items {
		if it.Name == "earth anchors" || it.Name == "drippers" {
			t.Fatalf("not asked for: %s", it.Name)
		}
	}
}

func TestBillRefuses(t *testing.T) {
	vsp, _ := trellis.Named("VSP")
	if _, err := establish.Bill(block.Layout{}, vsp, establish.DefaultOptions()); err == nil {
		t.Fatal("no rows")
	}
	l := layout(t)
	for _, change := range []func(*establish.Options){
		func(o *establish.Options) { o.Spares = 0.9 },
		func(o *establish.Options) { o.WireSpare = -1 },
		func(o *establish.Options) { o.Coil = 0 },
		func(o *establish.Options) { o.Emitters = -1 },
		func(o *establish.Options) { o.Assemblies = "deadman" },
	} {
		o := establish.DefaultOptions()
		change(&o)
		if _, err := establish.Bill(l, vsp, o); err == nil {
			t.Fatalf("%+v should be refused", o)
		}
	}
}
