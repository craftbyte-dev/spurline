// Package explain holds short notes on the science behind each of spurline's figures, so a
// grower can see where a number comes from and how far to trust it.
package explain

import (
	"fmt"
	"sort"
	"strings"
)

// Topic is one note.
type Topic struct {
	Name    string
	Summary string
	Text    string
}

var topics = []Topic{
	{"degree-days", "heat summed over a season, and the Winkler regions",
		`A vine does little below about 10 C. Degree days add up each day's warmth above that
base: the average method takes the day's mean less 10; the sine method fits a curve through
the least and greatest and counts the part above the base, which credits cool days with warm
afternoons. Summed over April to October in the north, or October to April in the south, they
place a site in one of Winkler's regions, from Ia, where only early whites ripen, to V, the
heat of fortified and bulk wine. A record missing days sums only the days it holds.`},
	{"harvest", "planning a pick",
		`A hand picker cuts about 80 to 120 kg of fruit an hour, a harvester eight tonnes or more.
The pace is held to what the winery can take in a day, so fruit does not wait warming in bins.
Bins in use are a day's worth for each day a bin is gone, filled, carted, tipped and returned;
truckloads follow from the bins a truck carries. A block's latest estimate is corrected by its own
record of picked against estimated before the plan is made. At the winery a tonne of white grapes
gives about 500 L running free and 200 more from the press; reds, pressed after they ferment, give
about 730 L in all; a sparkling base keeps only the gentle first pressing.`},
	{"indices", "the Huglin index, BEDD and the cool night index",
		`The Huglin index weighs the day's greatest temperature with its mean, April to September,
and lengthens the sum for the longer days of high latitudes. Gladstones's biologically effective
degree days cap each day at 9, since the vine works no faster past a mean of 19 C, and nudge it
for a wide or narrow spread between night and day. The cool night index is the mean least
temperature of the month before harvest: cool nights keep colour and aroma in the fruit.`},
	{"phenology", "when budburst, flowering, veraison and ripeness fall",
		`Flowering, veraison and ripeness follow the Grapevine Flowering Veraison model: daily means
above 0 C summed from 1 March, or 1 September in the south, until the variety's own sum for each
stage. Budburst answers to warmth above 5 C from the turn of the year. A stage the record has
not reached is projected at the pace of the last fortnight and marked so. A variety that ripens
only after the season ends is too late for the site in a year like the one recorded.`},
	{"rootstocks", "choosing a rootstock for a site",
		`Lime is the hard limit: past a stock's tolerance of active lime the vine yellows and fails,
so stocks the soil rules out are struck first, then those without defence against phylloxera or
nematodes where they are present, and those that will not take the salt. The rest are scored for
the vigour the soil wants, drought, wet ground and salt, with a point off for lime near the limit.`},
	{"labour", "the work of a vineyard year",
		`Hours a hectare for each task follow surveys of cool climate vineyards on a vertically shoot
positioned, cane pruned trellis, scaled for other systems: a sprawling high wire takes a third of
the pruning and no shoot positioning, a lyre or Geneva double curtain more of both. Machines cut
pruning to a third, leaf plucking and harvest to a few hours. Harvest is usually the busiest month
and sets the crew, at a worker's eight hours a day and twenty one days a month.`},
	{"layout", "rows, vines and posts in a block",
		`Rows end a headland short of the block's edge, the room a tractor needs to turn, and the
first vine stands a little in from the end post. A block given by its corners has each row line
cut where it crosses the boundary, so a block with a bay in it gets rows in two pieces; pieces
shorter than ten metres are not worth two end assemblies and are left out.`},
	{"sun", "the light each face of a row takes",
		`The canopy is taken as a wall along the row. Through the day each face takes the clear sky's
beam at the angle it meets it, less the part in the shadow the next row casts across the alley.
North south rows share the light between their faces; east west rows give one face most of it.`},
	{"trellis", "wire tension, sag and the pull on end posts",
		`A loaded wire sags, which asks for more length; it finds it by stretching, which raises its
tension until stretch and sag agree. Cold shortens a wire and tightens it; heat slackens it. The
end post must hold every wire's pull: taking moments about its foot, a tie at its top balances the
wires at their heights, and the tie's slope makes it carry more than the pull itself. Anchors are
chosen with half as much holding again as the load, scaled for the soil.`},
	{"canopy", "a canopy weighed against its crop",
		`Smart's targets for a well exposed canopy: 12 to 18 shoots a metre of row, 0.8 to 1.2 m2 of
leaf for each kilogram of fruit, and a foliage wall no taller than the alley beside it is wide.
Too little leaf and the fruit lags; too much and the fruit and inner leaves sit in shade.`},
	{"quadrat", "point quadrat counts of a canopy",
		`A thin rod pushed through the canopy at even steps, each leaf, cluster or shoot it touches
called in order. The first and last contacts are in the light; the rest are shaded. Aim for 20 to
40 percent gaps, a leaf layer number of 1 to 2, under 10 percent interior leaves and under 40
percent interior clusters.`},
	{"pruning", "balance at pruning and the buds to leave",
		`The Ravaz index, crop over pruning weight, sits between 5 and 10 in a balanced vine. Pruning
weight on each metre of row measures vigour: under 0.3 kg is weak, over 1 kg too strong for the
space. Balanced pruning leaves buds in proportion to the wood: so many for the first pound and
so many for each pound after, as the New York trials set them.`},
	{"estimate", "estimating the crop and how far to trust it",
		`Vines times bunches on a vine times a bunch's weight at harvest. Bunch weight at the lag
phase, when berries pause at about half their final weight, is doubled. The range is Student's t
on the bunch counts; counts that vary by a quarter need about 27 vines to come within a tenth.
A block's record of picked against estimated corrects for the habits of whoever counts.`},
	{"ripeness", "following fruit to harvest",
		`Sugar per berry, a berry's weight times its Brix, stops rising when the vine stops loading
sugar; any later rise in Brix is the berry drying out. That plateau starts the count of days to
pick for the style wanted: before it for sparkling, up to ten days after for fresh wines, ten to
twenty for balanced reds, twenty to thirty for full bodied ones. Trends are straight lines through
the latest samples.`},
	{"water", "the water vines use, and drip hours",
		`Reference evapotranspiration is what a broad field of short grass would give off: the FAO's
Penman-Monteith equation where humidity and wind are kept, Hargreaves's from temperatures alone
where not. Vines use a share of it set by the ground their canopy shades at noon, by Williams and
Ayars's line from weighing lysimeters. Rain past the first few millimetres counts toward the need.`},
	{"balance", "the root zone as a store of water",
		`The soil holds water between field capacity and wilting; vines draw on the first part of it,
about 45 percent, freely, then close their stomata and draw less, which slows them. Water beyond
full drains below the roots. Irrigation tops the store back up when it falls to the trigger.`},
	{"soil", "texture and the water a soil holds",
		`The texture class comes from the USDA triangle. Field capacity and wilting point come from
Saxton and Rawls's equations in sand, clay and organic matter; their difference is the water roots
can take. Stones hold none, so a gravelly soil holds less in each metre by their share.`},
	{"frost", "frost danger to buds, and when to start sprinklers",
		`A bud's hardiness falls as it opens: from many degrees of frost dormant to barely one at
flowering. Each stage has the temperature that kills a tenth of buds and the one that kills nine
tenths. Sprinklers protect by the heat water gives up as it freezes, but evaporation first cools
the buds toward the wet bulb, so start them while the wet bulb is still above the danger point.
The colder and windier the night, the faster they must lay water down, from 2.5 mm an hour on a
calm night of -2 C to over 7 near -7 C in a breeze. Wind machines draw down the warm air an
inversion holds overhead and win back about half of it, on still clear nights only.`},
	{"sprayer", "calibrating a sprayer",
		`Litres a hectare are the sprayer's output a minute, 600 times over, divided by the speed in
km/h and the swath in metres. Nozzle flow goes with the root of pressure, so twice the flow takes
four times the pressure. Time a run over a measured distance rather than trusting the dial.`},
	{"dose", "dosing to the canopy",
		`A label's dose a hectare assumes a full canopy. The leaf wall area, both faces of the canopy
along every metre of row on a hectare, scales it to the canopy there is, never above the label;
the tree row volume, the canopy's bulk, sets the water to carry it at about 0.1 L a cubic metre.`},
	{"mildew", "powdery and downy mildew pressure",
		`Gubler and Thomas's index adds 20 for a day with six hours on end between 21 and 30 C and
takes 10 off for any other day, and 10 more past 35 C; it runs from 0 to 100 and sets the spray
interval. Downy mildew infects by the 10-10-24 rule, shoots 10 cm long, 10 mm of rain, 10 C or
more, and shows as oil spots once its incubation, shorter in warmth, is done.`},
	{"intervals", "pre harvest intervals and re entry",
		`Each product's label sets the days that must pass between its last spray and the pick, and
the hours before workers may enter without protective gear. A pick inside any spray's interval is
an error in the record, and may be one in the wine.`},
	{"replanting", "planting back missing vines",
		`Vines die from trunk disease, frost, machinery and rodents, and a block loses a few in every
hundred each winter. Gaps are interplanted with young vines, which take about three years to come
to a full crop: nothing the first, a part the second, most of it the third. A row missing more than
a quarter of its vines is often better pulled and planted whole, since young vines in an old row
are shaded and outcompeted by the grown vines beside them.`},
	{"resistance", "fungicide resistance groups",
		`Fungicides acting at one site in the fungus lose their hold if sprayed too often: alternate
groups, with a protectant between two sprays of the same one, and keep each within its seasonal
limit. Sulfur, copper and the other many site groups, M on the label, carry no such risk.`},
	{"must", "sugar scales and potential alcohol",
		`Brix, specific gravity, Oechsle and Baume all read the density sugar gives the juice and
convert by way of gravity. About 25 g/L of a must's solids will not ferment; the rest makes one
percent of alcohol for each 16.83 g/L, more in warm red ferments. A hydrometer read warm reads
light. Alcohol bends light too, so a refractometer partway through a ferment needs correcting.`},
	{"corrections", "chaptalising, watering back and acid",
		`Sucrose raises the sugar and adds 0.63 L a kilogram to the volume; European zones cap the
raise. Water brings an overripe must down by the mass of solids, which water does not change, and
thins the acid as it goes. Acid is added or taken out by the gram, weighed by each product's mass
for each acid group; the pH follows by the must's buffer, about 120 mmol a litre for each unit.`},
	{"nutrition", "petiole analyses and the vine's nutrition",
		`The petiole of a leaf opposite a bunch, taken at full bloom or at veraison, shows what the vine
has taken up. Each nutrient is set against its sufficiency range for the stage: below it the vine
is short, below seven tenths of it deficient, above it in excess. Potassium and magnesium compete
at the root, so a ratio of potassium to magnesium past seven warns of magnesium shortage even when
both read within range. Sample the same blocks at the same stage each year to follow the trend.`},
	{"lint", "what a record is looked over for",
		`Lint finds what reads cleanly but a grower would question: vine counts the spacing cannot
give, trellises too wide for their rows, picks before a vine could bear or inside a spray's
interval, Brix too green for wine, and fungicide groups used against resistance advice.`},
}

// All lists the topics by name.
func All() []Topic {
	out := append([]Topic(nil), topics...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Named finds a topic.
func Named(name string) (Topic, error) {
	k := strings.ToLower(strings.TrimSpace(name))
	for _, t := range topics {
		if t.Name == k {
			return t, nil
		}
	}
	var close []string
	for _, t := range topics {
		if strings.Contains(t.Name, k) || strings.Contains(strings.ToLower(t.Summary), k) && k != "" {
			close = append(close, t.Name)
		}
	}
	if len(close) > 0 {
		return Topic{}, fmt.Errorf("no topic %q; perhaps %s", name, strings.Join(close, ", "))
	}
	return Topic{}, fmt.Errorf("no topic %q; spurline explain lists them", name)
}

// Topics lists the topics' names in order.
func Topics() []string {
	var out []string
	for _, t := range All() {
		out = append(out, t.Name)
	}
	return out
}
