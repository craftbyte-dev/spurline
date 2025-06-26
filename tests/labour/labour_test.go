package labour_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/labour"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func hours(y labour.Year, task string) float64 {
	for _, l := range y.Lines {
		if l.Task == task {
			return l.Hours
		}
	}
	return -1
}

func base() labour.Plan {
	return labour.Plan{System: "VSP", Sprays: 10, Mowings: 5, HoursPerDay: 8, DaysPerMonth: 21}
}

func TestAHandWorkedVSPBlock(t *testing.T) {
	y, err := labour.Work(base())
	if err != nil {
		t.Fatal(err)
	}
	// every hand task, ten sprays and five mowings
	near(t, y.PerHa, 110+45+30+35+25+20+150+15+6+12, 1e-9)
	near(t, hours(y, "spraying"), 15, 1e-12)
	if y.Peak != 9 && y.Peak != 10 {
		t.Fatalf("harvest is the busiest month, got %d", y.Peak)
	}
	sum := 0.0
	for m := 1; m <= 12; m++ {
		sum += y.ByMonth[m]
	}
	near(t, sum, y.PerHa, 1e-9)
	// 75 hours a hectare in each harvest month over 10 ha: 750 hours, 168 a worker
	if n := y.Crew(10, base()); n != 5 {
		t.Fatalf("crew %d", n)
	}
}

func TestMachinesAndSystems(t *testing.T) {
	p := base()
	p.Machine = map[string]bool{"harvest": true, "pruning": true, "crop thinning": true}
	y, _ := labour.Work(p)
	near(t, hours(y, "harvest"), 3, 0)
	near(t, hours(y, "pruning"), 35, 0)
	// no machine thins crop, so it stays by hand
	near(t, hours(y, "crop thinning"), 20, 0)
	p = base()
	p.System = "High wire"
	y, _ = labour.Work(p)
	if hours(y, "tying down") != -1 || hours(y, "shoot positioning") != -1 {
		t.Fatal("a sprawling spur pruned system has no canes to tie nor shoots to position")
	}
	near(t, hours(y, "pruning"), 33, 1e-9)
	p.System = "Lyre"
	lyre, _ := labour.Work(p)
	vsp, _ := labour.Work(base())
	if lyre.PerHa <= vsp.PerHa-45 {
		t.Fatal("a divided canopy takes more work")
	}
}

func TestSkipsAndTheSouth(t *testing.T) {
	p := base()
	p.Skip = map[string]bool{"crop thinning": true, "leaf plucking": true}
	p.South = true
	y, err := labour.Work(p)
	if err != nil {
		t.Fatal(err)
	}
	if hours(y, "crop thinning") != -1 {
		t.Fatal("skipped")
	}
	// harvest falls in March and April south of the equator
	if y.Peak != 3 && y.Peak != 4 {
		t.Fatalf("peak %d", y.Peak)
	}
	for _, l := range y.Lines {
		if l.Task == "pruning" && (l.Months[0] != 7 || l.Months[2] != 9) {
			t.Fatalf("pruning months %v", l.Months)
		}
	}
}

func TestRefusalsAndHelpers(t *testing.T) {
	p := base()
	p.Sprays = 50
	if _, err := labour.Work(p); err == nil {
		t.Fatal("fifty sprays")
	}
	if (labour.Year{}).Crew(10, base()) != 0 {
		t.Fatal("no work, no crew")
	}
	if strings.Join(labour.Machinable(), ",") != "harvest,leaf plucking,pruning,shoot positioning" {
		t.Fatalf("got %v", labour.Machinable())
	}
}
