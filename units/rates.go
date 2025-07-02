package units

import "math"

// Figures over an area or along a length, written per hectare and per metre in metric units
// and per acre and per foot in US ones.

// perAcre turns a figure a hectare into the same figure an acre.
const perAcre = Acre / Hectare

// Density writes a count a hectare, as vines a hectare or vines an acre.
func (s System) Density(perHa float64, noun string) string {
	if s.Name == "us" {
		return Number(perHa*perAcre, 0) + " " + noun + " an acre"
	}
	return Number(perHa, 0) + " " + noun + " a hectare"
}

// MassRate writes kilograms a hectare, or pounds an acre.
func (s System) MassRate(kgPerHa float64, decimals int) string {
	if s.Name == "us" {
		return Number(kgPerHa/Pound*perAcre, decimals) + " lb/acre"
	}
	return Number(kgPerHa, decimals) + " kg/ha"
}

// SprayRate writes litres a hectare, or gallons an acre.
func (s System) SprayRate(litresPerHa float64) string {
	if s.Name == "us" {
		return Number(litresPerHa/USGallon*perAcre, 1) + " gal/acre"
	}
	return Number(litresPerHa, 0) + " L/ha"
}

// LoadPerLength writes kilograms a metre, or pounds a foot.
func (s System) LoadPerLength(kgPerM float64) string {
	if s.Name == "us" {
		return Number(kgPerM/Pound*Foot, 2) + " lb/ft"
	}
	return Number(kgPerM, 2) + " kg/m"
}

// CountPerLength writes a count a metre of row, or a foot.
func (s System) CountPerLength(perM float64) string {
	if s.Name == "us" {
		return Number(perM*Foot, 1) + " a foot"
	}
	return Number(perM, 1) + " a metre"
}

// SurfacePerArea writes square metres a hectare, or square feet an acre.
func (s System) SurfacePerArea(m2PerHa float64) string {
	if s.Name == "us" {
		return Number(m2PerHa/Foot/Foot*perAcre, 0) + " sq ft an acre"
	}
	return Number(m2PerHa, 0) + " m2 a hectare"
}

// Depth writes a depth of water, mm or inches, each to its own decimals; a figure not kept
// is a dash.
func (s System) Depth(mm float64, metric, us int) string {
	if math.IsNaN(mm) {
		return "-"
	}
	if s.Name == "us" {
		return Number(mm/25.4, us) + " in"
	}
	return Number(mm, metric) + " mm"
}
