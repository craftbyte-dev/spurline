# Changelog

## 0.3.0, 2025-07-10

- Seasons compared side by side, with the month by month heat and how far one ran ahead.
- Frost nights planned: the sprinkler rate, flow and water by the night's low and wind, wind
  machines by the inversion overhead, and which of them holds the buds.
- The year's labour by task, training system and machine, the crew the busiest month takes,
  and a budget for planting a block and working it, from a price list.
- The record command adds sprays, estimates and harvests to a vineyard record and says what
  lint finds in it after; outlook dates every block's stages from the record's weather.
- help --markdown writes the command table the README carries, and --long a full reference.
- The per hectare and per metre figures are written in one place, the units package.
- The command line itself is fuzzed, from the help examples with one word changed.

## 0.2.0, 2025-06-18

- Petiole analyses judged against the bloom and veraison ranges, and a fertiliser plan that
  replaces what the crop and prunings take, scaled by what the petioles showed.
- Harvest plans for hand crews or a machine within the winery's intake, with bins and loads,
  and the juice, wine, bottles and cases a pick makes, or the grapes for so many cases.
- Replanting plans from a crew's row count, and each block's history from its record.
- Block corners that touch themselves, and blocks stretching past five kilometres, are now
  refused; the fuzzer found both.
- The commands share one reader for lengths, dates and blocks, so mistakes read alike.

## 0.1.0, 2025-05-29

The first release.

- Planting: the variety and rootstock catalogues and a rootstock chooser, soil texture and
  held water, block layout from a rectangle or corners, row bearings by the light on each
  face, trellis wire tensions and end assemblies, and the bill of materials.
- The season: degree days, the Huglin, BEDD and cool night indices, Winkler regions, stage
  dates by the Grapevine Flowering Veraison model, frost danger and sprinkler starts,
  irrigation needs and a daily soil water balance.
- The vines: pruning balance, canopy and point quadrat checks, sample picking, crop
  estimates with their range, and ripeness tracking to a picking window.
- Spraying: powdery and downy mildew pressure, sprayer calibration, canopy adapted doses
  and the spray log with entry and picking holds.
- The winery: sugar scales, potential alcohol, chaptalising, watering back and acid.
- The record: a JSON vineyard record with info, list, lint, yields, map and report.
