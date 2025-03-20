package crop_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/spurline/crop"
)

func TestSampleSize(t *testing.T) {
	// bunch counts commonly vary by a quarter: about 27 vines for a tenth, over a hundred for
	// a twentieth
	n, err := crop.SampleSize(0.25, 0.10)
	if err != nil {
		t.Fatal(err)
	}
	if n < 25 || n > 30 {
		t.Fatalf("got %d", n)
	}
	// the answer is the least n that meets the margin
	if crop.T95(n-1)*0.25/math.Sqrt(float64(n)) > 0.10 || crop.T95(n-2)*0.25/math.Sqrt(float64(n-1)) <= 0.10 {
		t.Fatalf("%d is not the least", n)
	}
	fine, _ := crop.SampleSize(0.25, 0.05)
	if fine < 3*n {
		t.Fatalf("halving the margin takes about four times the vines: %d", fine)
	}
	for _, c := range [][2]float64{{0, 0.1}, {5, 0.1}, {0.3, 0}, {0.3, 1}} {
		if _, err := crop.SampleSize(c[0], c[1]); err == nil {
			t.Fatalf("%v should be refused", c)
		}
	}
	if _, err := crop.SampleSize(3, 0.0001); err == nil {
		t.Fatal("past any reasonable sample")
	}
}

func TestPickSpreadsAcrossTheRows(t *testing.T) {
	rows := make([]int, 40)
	for i := range rows {
		rows[i] = 180
	}
	got, err := crop.Pick(rows, 20, 3, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 20 {
		t.Fatalf("got %d", len(got))
	}
	seen := map[int]bool{}
	for i, v := range got {
		if v.Position <= 3 || v.Position > 177 {
			t.Fatalf("vine %+v is at a row end", v)
		}
		if i > 0 && (got[i-1].Row > v.Row || got[i-1].Row == v.Row && got[i-1].Position >= v.Position) {
			t.Fatal("in order")
		}
		seen[v.Row] = true
	}
	// twenty vines over forty rows: one in every other row
	if len(seen) != 20 || !seen[1] || !seen[39] {
		t.Fatalf("rows %v", seen)
	}
	again, _ := crop.Pick(rows, 20, 3, 7)
	for i := range got {
		if got[i] != again[i] {
			t.Fatal("the same seed picks the same vines")
		}
	}
	other, _ := crop.Pick(rows, 20, 3, 8)
	same := 0
	for i := range got {
		if got[i] == other[i] {
			same++
		}
	}
	if same == 20 {
		t.Fatal("another seed picks other vines")
	}
}

func TestPickMoreVinesThanRows(t *testing.T) {
	rows := []int{12, 12, 12}
	got, err := crop.Pick(rows, 15, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	per := map[int]int{}
	taken := map[crop.Vine]bool{}
	for _, v := range got {
		per[v.Row]++
		if taken[v] {
			t.Fatalf("%+v picked twice", v)
		}
		taken[v] = true
	}
	if per[1] != 5 || per[2] != 5 || per[3] != 5 {
		t.Fatalf("got %v", per)
	}
	all, err := crop.Pick([]int{4, 4}, 4, 1, 3)
	if err != nil || len(all) != 4 {
		t.Fatalf("every inner vine: %v %v", all, err)
	}
}

func TestPickSkipsShortRowsAndRefuses(t *testing.T) {
	got, err := crop.Pick([]int{4, 60, 2, 60}, 4, 2, 5)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range got {
		if v.Row == 1 || v.Row == 3 {
			t.Fatalf("row %d has no vines clear of its ends", v.Row)
		}
	}
	if _, err := crop.Pick(nil, 1, 0, 1); err == nil {
		t.Fatal("no rows")
	}
	if _, err := crop.Pick([]int{10}, 1, -1, 1); err == nil {
		t.Fatal("negative skip")
	}
	if _, err := crop.Pick([]int{10}, 11, 0, 1); err == nil {
		t.Fatal("more than there are")
	}
	if _, err := crop.Pick([]int{10}, 0, 0, 1); err == nil {
		t.Fatal("none")
	}
}
