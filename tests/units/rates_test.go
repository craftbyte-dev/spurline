package units_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/spurline/units"
)

func TestRatesInEachSystem(t *testing.T) {
	cases := []struct{ got, want string }{
		{units.Metric.Density(4000, "vines"), "4000 vines a hectare"},
		{units.US.Density(4000, "vines"), "1619 vines an acre"},
		{units.Metric.MassRate(50, 1), "50.0 kg/ha"},
		{units.US.MassRate(50, 1), "44.6 lb/acre"},
		{units.Metric.SprayRate(300), "300 L/ha"},
		{units.US.SprayRate(300), "32.1 gal/acre"},
		{units.Metric.LoadPerLength(2.5), "2.50 kg/m"},
		{units.US.LoadPerLength(2.5), "1.68 lb/ft"},
		{units.Metric.CountPerLength(15), "15.0 a metre"},
		{units.US.CountPerLength(15), "4.6 a foot"},
		{units.Metric.SurfacePerArea(10000), "10000 m2 a hectare"},
		{units.US.SurfacePerArea(10000), "43560 sq ft an acre"},
		{units.Metric.Depth(12.7, 1, 2), "12.7 mm"},
		{units.US.Depth(12.7, 1, 2), "0.50 in"},
		{units.US.Depth(math.NaN(), 1, 2), "-"},
	}
	for i, c := range cases {
		if c.got != c.want {
			t.Fatalf("case %d: got %q, want %q", i, c.got, c.want)
		}
	}
}

func TestRatesRoundTripTheirFactors(t *testing.T) {
	// a ton an acre is the yield's own factor, so the mass rate agrees with the yield unit
	tons := units.US.MassRate(units.TonsPerAcre*1000, 0)
	if tons != "2000 lb/acre" {
		t.Fatalf("got %q", tons)
	}
}
