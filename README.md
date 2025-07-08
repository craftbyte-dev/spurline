# spurline

spurline plans a vineyard block and follows its season from the command line. It lays out
rows, trellis and end assemblies; sums the weather into degree days and foretells each
variety's stages; judges frost, water, canopy, pruning and crop; calibrates sprayers and
doses to the canopy; reads must and works out its corrections; and keeps a JSON record of
each block's plantings, sprays, estimates and harvests, which it can check, list, map and
report on.

It is written in Go with the standard library alone, and reads and writes metric or US
units throughout.

## Install

```
go install github.com/craftbyte-dev/spurline/cmd/spurline@latest
```

Go 1.23 or later. `spurline completion bash`, `zsh` or `fish` writes a completion script.

## Commands

| group | commands |
|---|---|
| planting | `varieties` `rootstocks` `soil` `layout` `rows` `trellis` `bill` `budget` |
| the season | `climate` `compare` `stages` `frost` `protect` `irrigate` `balance` |
| the vines | `replant` `prune` `canopy` `quadrat` `petiole` `feed` `sample` `estimate` `ripeness` |
| spraying | `mildew` `calibrate` `dose` `sprays` |
| the winery | `pick` `crush` `must` `adjust` |
| the record | `info` `list` `history` `record` `lint` `yields` `outlook` `labour` `map` `report` |
| files and help | `new` `schema` `explain` `completion` |

`spurline help <command>` shows a command's options and an example, and
`spurline explain <topic>` the science behind its figures.

## Examples

The `examples` folder holds Carrow Hill, a cool site at 45 degrees north with a year of
daily weather, and Tarrawin, a warm site in the south.

When will the varieties ripen this year?

```
$ spurline stages --variety "Pinot noir,Chardonnay" --latitude 45.2 examples/carrow-hill-2024.csv
examples/carrow-hill-2024.csv, the 2024 season

  variety     budburst  flowering  veraison  ripe    flowering to ripe
  Pinot noir  12 Apr    14 Jun     23 Aug    10 Oct  118 days
  Chardonnay  12 Apr    14 Jun     26 Aug    15 Oct  123 days

Heat since 1 Mar: 3807 C days to 31 Dec 2024.
```

How big is the crop?

```
$ spurline estimate --vines 8159 --missing 2% --lag 44g --area 2.05ha examples/carrow-bunch-counts.csv
From 30 vines, a mean of 34.1 bunches a vine, and twice the lag phase weight of 88 g:

  the estimate
  crop           24.0 t
  range          22.2 t to 25.8 t, within 8%
  on each vine   3.00 kg
  yield          11.7 t/ha
  vines bearing  7996
```

In what order will the blocks ripen, by this year's weather?

```
$ spurline outlook examples/carrow-hill.json
Carrow Hill, the 2024 season, from examples/carrow-hill-2024.csv

  block  variety     budburst  flowering  veraison  ripe
  B2     Pinot noir  12 Apr    14 Jun     23 Aug    10 Oct
  B3     Pinot noir  12 Apr    14 Jun     23 Aug    10 Oct
  B5     Pinot gris  12 Apr    14 Jun     25 Aug    10 Oct
  B1     Chardonnay  12 Apr    14 Jun     26 Aug    15 Oct
  B4     Riesling    21 Apr    16 Jun     29 Aug    21 Oct

Pick in the order B2, B3, B5, B1, B4.
```

Is the record in order? Tarrawin keeps one fault on purpose.

```
$ spurline lint examples/carrow-hill.json examples/tarrawin.json
examples/carrow-hill.json: clean
examples/tarrawin.json: S1: error: picked on 2024-03-04, 23 days after Trifloxystrobin on 2024-02-10, inside its 35 day interval [pre-harvest]
examples/tarrawin.json: G1: note: the pick on 2024-03-20 has no Brix [harvest-figures]
examples/tarrawin.json: 1 error, 0 warnings, 1 note
```

## The vineyard record

One JSON file holds the site and its blocks. Each block names its variety, rootstock and
trellis from the catalogues, its planting year, rows, vines, area and spacing, and may hold
its corners for the map, its sprays, crop estimates and harvests. Products list each spray's
resistance group, pre harvest interval and re entry time. `spurline new` starts a record and
`spurline schema` writes its JSON Schema for editors.

## Units

`spurline help --markdown` writes the table of commands above.

Every quantity is written with its unit: `2.4m`, `8ft`, `1.5ha`, `3acres`, `12t/ha`,
`5tons/acre`, `27C`, `80F`. A bare `ton` is refused, since a short ton and a tonne differ by
a tenth. `--units us` writes results in feet, acres, gallons and short tons.

## Exit codes

0 when a command ran and found nothing wanting, 1 when an input could not be read, 2 for a
command line that could not be run, and 3 when a command ran and found something to look at:
a lint finding, an overcropped canopy, a frost that would cost buds.

## Development

```
go vet ./...
go test ./...
```

Tests live in `tests/`, one folder for each package, and the command line tests run every
example in the help and in this file.
