package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/spurline/cli"
)

func TestCalibrateASprayer(t *testing.T) {
	r := run("calibrate", "--nozzles", "8", "--nozzle", "lilac", "--pressure", "8bar", "--timed", "100m in 58s", "--rows", "2.4m",
		"--target", "350", "--tank", "1500l", "--dose", "2.5", "--area", "2.05ha")
	code(t, r, cli.OK)
	contains(t, r, "8 nozzles of 1.60 L/min at 6.2 km/h over 2.40 m:", "rate   516 L/ha", "For 350 L/ha:",
		"drive at 9.1 km/h", "run the lilac nozzles at 3.7 bar", "fit yellow (02) nozzles at 5.7 bar",
		"A tank of 1500 l covers 4.29 ha and takes 10.71 of the product.", "The block takes 0.5 tankfuls.")
}

func TestCalibrateMeasuredFlowAndUS(t *testing.T) {
	r := run("calibrate", "--nozzles", "6", "--flow", "0.3gal/min", "--speed", "4mph", "--rows", "8ft", "--units", "us",
		"--target", "2000", "--tank", "400gal")
	code(t, r, cli.OK)
	contains(t, r, "gal/acre", "mph", "no ISO nozzle gives", "A tank of 400 gal covers")
	if strings.Contains(r.out, "tankfuls") {
		t.Fatal("no block area given")
	}
}

func TestCalibrateMistakes(t *testing.T) {
	base := []string{"calibrate", "--nozzles", "8", "--flow", "1l/min", "--speed", "6km/h", "--rows", "2.5m"}
	with := func(extra ...string) []string { return append(append([]string{}, base...), extra...) }
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"calibrate", "--nozzles", "8"}, cli.Usage, "--flow, or its --nozzle"},
		{with("--nozzle", "lilac"), cli.Usage, "not both"},
		{[]string{"calibrate", "--flow", "x"}, cli.Usage, "--flow"},
		{[]string{"calibrate", "--nozzle", "pink", "--pressure", "5bar"}, cli.Usage, "--nozzle"},
		{[]string{"calibrate", "--nozzle", "lilac", "--pressure", "x"}, cli.Usage, "--pressure"},
		{[]string{"calibrate", "--flow", "1l/min"}, cli.Usage, "--speed or a --timed"},
		{with("--timed", "100m in 60s"), cli.Usage, "not both"},
		{[]string{"calibrate", "--flow", "1l/min", "--speed", "x"}, cli.Usage, "--speed"},
		{[]string{"calibrate", "--flow", "1l/min", "--timed", "100m"}, cli.Usage, "100m in 60s"},
		{[]string{"calibrate", "--flow", "1l/min", "--timed", "x in 60s"}, cli.Usage, "--timed"},
		{[]string{"calibrate", "--flow", "1l/min", "--timed", "100m in xs"}, cli.Usage, "seconds"},
		{[]string{"calibrate", "--flow", "1l/min", "--timed", "100m in 0s"}, cli.Usage, "--timed"},
		{[]string{"calibrate", "--flow", "1l/min", "--speed", "6km/h"}, cli.Usage, "--rows"},
		{[]string{"calibrate", "--flow", "1l/min", "--speed", "6km/h", "--rows", "x"}, cli.Usage, "--rows"},
		{[]string{"calibrate", "--nozzles", "0", "--flow", "1l/min", "--speed", "6km/h", "--rows", "2m"}, cli.Failed, "nozzles"},
		{with("--tank", "x"), cli.Usage, "--tank"},
		{with("--tank", "100l", "--area", "x"), cli.Usage, "--area"},
		{with("--tank", "100l", "--dose", "-1"), cli.Failed, "a tank of"},
		{with("--units", "x"), cli.Usage, "--units"},
		{with("f.csv"), cli.Usage, "takes no file"},
	} {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
