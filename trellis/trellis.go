// Package trellis holds the training systems a vine is grown on and the wire that carries
// them, and works out the loads a trellis takes: the tension in each wire, its sag under
// crop and canopy, and the pull the end assemblies must hold.
package trellis

import (
	"fmt"
	"sort"
	"strings"
)

// Wire is one wire of a trellis system.
type Wire struct {
	Name   string
	Height float64 // above the ground, m
	Count  int     // wires at that height: two for a pair of foliage wires
	Role   string  // cordon, cane, catch, foliage or drip
}

// System is a way of training vines along a row.
type System struct {
	Name     string
	Aliases  []string
	Wires    []Wire
	Post     float64 // a line post's height above the ground, m
	Canopy   float64 // the canopy's height, m
	Width    float64 // the canopy's width, m
	MinRow   float64 // the narrowest row it can be worked in, m
	Curtains int     // the curtains of shoots along a row
	Notes    string
}

var systems = []System{
	{Name: "VSP", Aliases: []string{"vertical shoot positioned", "vertical shoot positioning"}, Post: 1.9, Canopy: 1.1, Width: 0.45, MinRow: 1.0, Curtains: 1,
		Wires: []Wire{{"drip", 0.4, 1, "drip"}, {"fruiting", 0.85, 1, "cane"}, {"first catch", 1.15, 2, "catch"}, {"second catch", 1.45, 2, "catch"}, {"top", 1.8, 2, "foliage"}},
		Notes: "shoots tucked upright between pairs of wires; the narrow canopy of cool climates"},
	{Name: "Scott Henry", Post: 2.0, Canopy: 1.5, Width: 0.5, MinRow: 2.0, Curtains: 2,
		Wires: []Wire{{"drip", 0.4, 1, "drip"}, {"lower fruiting", 0.9, 1, "cane"}, {"upper fruiting", 1.05, 1, "cane"}, {"lower catch", 0.6, 2, "catch"}, {"upper catch", 1.4, 2, "catch"}, {"top", 1.85, 2, "foliage"}},
		Notes: "two tiers of canes, the upper shoots trained up and the lower down"},
	{Name: "Smart-Dyson", Aliases: []string{"Smart Dyson"}, Post: 2.0, Canopy: 1.6, Width: 0.5, MinRow: 2.0, Curtains: 2,
		Wires: []Wire{{"drip", 0.4, 1, "drip"}, {"cordon", 1.0, 1, "cordon"}, {"upper catch", 1.4, 2, "catch"}, {"top", 1.85, 2, "foliage"}},
		Notes: "one cordon, with shoots from its top trained up and from its underside down"},
	{Name: "GDC", Aliases: []string{"Geneva double curtain"}, Post: 1.8, Canopy: 1.0, Width: 1.4, MinRow: 3.3, Curtains: 2,
		Wires: []Wire{{"drip", 0.4, 1, "drip"}, {"cordon", 1.7, 2, "cordon"}},
		Notes: "two high cordons 1.2 m apart on cross arms, shoots hanging down; for vigorous vines"},
	{Name: "Lyre", Aliases: []string{"U system", "lyre trellis"}, Post: 2.0, Canopy: 1.0, Width: 1.3, MinRow: 3.0, Curtains: 2,
		Wires: []Wire{{"drip", 0.4, 1, "drip"}, {"cordon", 1.0, 2, "cordon"}, {"catch", 1.4, 4, "catch"}, {"top", 1.9, 4, "foliage"}},
		Notes: "two upright curtains 0.9 m apart, a U seen along the row"},
	{Name: "High wire", Aliases: []string{"sprawl", "single high wire", "HW"}, Post: 1.8, Canopy: 1.0, Width: 1.2, MinRow: 2.7, Curtains: 1,
		Wires: []Wire{{"drip", 0.4, 1, "drip"}, {"cordon", 1.7, 1, "cordon"}},
		Notes: "a high cordon left to sprawl; cheap and machine pruned, for warm sites"},
	{Name: "Pergola", Aliases: []string{"tendone", "parral"}, Post: 2.2, Canopy: 0.6, Width: 2.5, MinRow: 3.0, Curtains: 1,
		Wires: []Wire{{"drip", 0.4, 1, "drip"}, {"cordon", 1.8, 1, "cordon"}, {"canopy", 2.1, 5, "foliage"}},
		Notes: "an overhead roof of canes; shade for the fruit in hot sun"},
	{Name: "Cordon", Aliases: []string{"bilateral cordon", "spur pruned cordon"}, Post: 1.9, Canopy: 1.0, Width: 0.45, MinRow: 1.0, Curtains: 1,
		Wires: []Wire{{"drip", 0.4, 1, "drip"}, {"cordon", 0.9, 1, "cordon"}, {"first catch", 1.2, 2, "catch"}, {"top", 1.7, 2, "foliage"}},
		Notes: "a permanent arm along the wire, spur pruned; shoots positioned up as in VSP"},
	{Name: "Bush", Aliases: []string{"goblet", "gobelet", "head trained"}, Post: 0, Canopy: 1.0, Width: 1.0, MinRow: 1.0, Curtains: 1,
		Notes: "free standing head trained vines, staked if at all; dry warm sites"},
}

// All lists the systems, by name.
func All() []System {
	out := append([]System(nil), systems...)
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func key(s string) string {
	return strings.ToLower(strings.NewReplacer(" ", "", "-", "").Replace(s))
}

// Named finds a system by its name or an alias.
func Named(name string) (System, error) {
	k := key(name)
	for _, s := range systems {
		if key(s.Name) == k {
			return s, nil
		}
		for _, a := range s.Aliases {
			if key(a) == k {
				return s, nil
			}
		}
	}
	return System{}, fmt.Errorf("no trellis system %q; use one of %s", name, strings.Join(names(), ", "))
}

func names() []string {
	var out []string
	for _, s := range All() {
		out = append(out, s.Name)
	}
	return out
}

// Strands is the wires along one row of the system, pairs and sets counted singly.
func (s System) Strands() int {
	n := 0
	for _, w := range s.Wires {
		n += w.Count
	}
	return n
}

// Material is what a wire is drawn from.
type Material struct {
	Name      string
	Strength  float64 // ultimate tensile strength, MPa
	Modulus   float64 // Young's modulus, GPa
	Expansion float64 // linear thermal expansion, a degree
	Density   float64 // kg/m3
}

// Materials are the wires used in vineyards.
var Materials = map[string]Material{
	"high tensile": {"high tensile galvanised steel", 1200, 200, 11.5e-6, 7850},
	"mild":         {"mild galvanised steel", 420, 200, 11.5e-6, 7850},
	"stainless":    {"stainless steel", 1000, 193, 17.3e-6, 7900},
	"zinc-al":      {"zinc aluminium coated high tensile", 1300, 200, 11.5e-6, 7850},
}

// MaterialNamed finds a wire material.
func MaterialNamed(name string) (Material, error) {
	if m, ok := Materials[strings.ToLower(strings.TrimSpace(name))]; ok {
		return m, nil
	}
	var keys []string
	for k := range Materials {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return Material{}, fmt.Errorf("no wire %q; use one of %s", name, strings.Join(keys, ", "))
}

// Gauges are the common vineyard wire diameters, mm, with the American gauge each nearly is.
var Gauges = []struct {
	Diameter float64
	Gauge    string
}{{2.0, "14"}, {2.24, "13"}, {2.5, "12.5"}, {2.8, "12"}, {3.15, "11"}, {4.0, "8"}}
