// Package variety is the catalogue of grape varieties a block may be planted to, with the
// figures the planner needs for each: the heat it takes to flower, turn colour and ripen,
// the size of its berries and bunches, its usual crop, and its habits in the field.
//
// The heat sums follow the Grapevine Flowering Veraison model: daily mean temperatures
// above 0 C summed from the first of March, or of September south of the equator. Ripe is
// the sum at which a dry table wine is usually picked, about 22 to 24 Brix.
package variety

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Variety is one grape variety.
type Variety struct {
	Name    string
	Aliases []string
	Colour  string // red or white
	Origin  string
	// Heat sums, C days above 0 from the first of March
	Flowering, Veraison, Ripe float64
	Budburst                  string  // early, mid or late
	Vigour                    string  // low, moderate or high
	Berry                     float64 // a ripe berry, g
	Cluster                   float64 // a ripe bunch, g
	Yield                     float64 // a usual crop for quality wine, t/ha
	// How readily it takes each disease, 1 hardly to 5 badly
	Powdery, Downy, Botrytis int
	Notes                    string
}

var catalogue = []Variety{
	{Name: "Chardonnay", Colour: "white", Origin: "Burgundy", Flowering: 1217, Veraison: 2566, Ripe: 3350, Budburst: "early", Vigour: "moderate", Berry: 1.3, Cluster: 110, Yield: 8, Powdery: 4, Downy: 3, Botrytis: 3, Notes: "buds early, so frost takes it"},
	{Name: "Pinot noir", Aliases: []string{"Pinot nero", "Spatburgunder", "Blauburgunder"}, Colour: "red", Origin: "Burgundy", Flowering: 1219, Veraison: 2511, Ripe: 3300, Budburst: "early", Vigour: "moderate", Berry: 1.2, Cluster: 95, Yield: 6, Powdery: 4, Downy: 3, Botrytis: 5, Notes: "tight bunches rot in wet autumns"},
	{Name: "Sauvignon blanc", Aliases: []string{"Fume blanc"}, Colour: "white", Origin: "Loire", Flowering: 1268, Veraison: 2612, Ripe: 3400, Budburst: "mid", Vigour: "high", Berry: 1.5, Cluster: 115, Yield: 10, Powdery: 4, Downy: 3, Botrytis: 4, Notes: "vigorous; leaf it out to keep the flavours green-free"},
	{Name: "Cabernet Sauvignon", Colour: "red", Origin: "Bordeaux", Flowering: 1299, Veraison: 2685, Ripe: 3650, Budburst: "late", Vigour: "high", Berry: 1.1, Cluster: 120, Yield: 8, Powdery: 4, Downy: 3, Botrytis: 2, Notes: "late to ripen; needs a warm site"},
	{Name: "Merlot", Colour: "red", Origin: "Bordeaux", Flowering: 1269, Veraison: 2626, Ripe: 3450, Budburst: "mid", Vigour: "moderate", Berry: 1.6, Cluster: 140, Yield: 9, Powdery: 3, Downy: 4, Botrytis: 3, Notes: "prone to poor set in cold flowering weather"},
	{Name: "Syrah", Aliases: []string{"Shiraz"}, Colour: "red", Origin: "Northern Rhone", Flowering: 1277, Veraison: 2605, Ripe: 3500, Budburst: "mid", Vigour: "high", Berry: 1.4, Cluster: 130, Yield: 9, Powdery: 3, Downy: 3, Botrytis: 3, Notes: "berries shrivel if left hanging"},
	{Name: "Riesling", Aliases: []string{"Rhine Riesling", "White Riesling"}, Colour: "white", Origin: "Rhine", Flowering: 1259, Veraison: 2631, Ripe: 3400, Budburst: "late", Vigour: "moderate", Berry: 1.3, Cluster: 100, Yield: 8, Powdery: 4, Downy: 4, Botrytis: 4, Notes: "hardy in winter; noble rot for sweet wines"},
	{Name: "Grenache", Aliases: []string{"Garnacha", "Cannonau"}, Colour: "red", Origin: "Aragon", Flowering: 1323, Veraison: 2747, Ripe: 3800, Budburst: "mid", Vigour: "high", Berry: 1.8, Cluster: 180, Yield: 7, Powdery: 2, Downy: 4, Botrytis: 4, Notes: "drought hardy; bush trained in hot sites"},
	{Name: "Gewurztraminer", Aliases: []string{"Traminer"}, Colour: "white", Origin: "Alsace", Flowering: 1219, Veraison: 2526, Ripe: 3250, Budburst: "early", Vigour: "moderate", Berry: 1.2, Cluster: 85, Yield: 6, Powdery: 4, Downy: 3, Botrytis: 3, Notes: "acid falls fast once ripe"},
	{Name: "Pinot gris", Aliases: []string{"Pinot grigio", "Grauburgunder"}, Colour: "white", Origin: "Burgundy", Flowering: 1225, Veraison: 2535, Ripe: 3300, Budburst: "early", Vigour: "moderate", Berry: 1.2, Cluster: 100, Yield: 8, Powdery: 4, Downy: 3, Botrytis: 5, Notes: "a pink skinned sport of pinot noir"},
	{Name: "Tempranillo", Aliases: []string{"Tinta Roriz", "Aragonez", "Tinto Fino"}, Colour: "red", Origin: "Rioja", Flowering: 1264, Veraison: 2584, Ripe: 3400, Budburst: "early", Vigour: "high", Berry: 1.7, Cluster: 200, Yield: 8, Powdery: 4, Downy: 3, Botrytis: 3, Notes: "ripens early for a red; low acid in heat"},
	{Name: "Sangiovese", Aliases: []string{"Brunello", "Morellino", "Nielluccio"}, Colour: "red", Origin: "Tuscany", Flowering: 1284, Veraison: 2667, Ripe: 3600, Budburst: "early", Vigour: "high", Berry: 2.0, Cluster: 170, Yield: 8, Powdery: 3, Downy: 3, Botrytis: 4, Notes: "thin skins; rot in wet harvests"},
	{Name: "Nebbiolo", Aliases: []string{"Spanna", "Chiavennasca"}, Colour: "red", Origin: "Piedmont", Flowering: 1291, Veraison: 2702, Ripe: 3750, Budburst: "early", Vigour: "high", Berry: 1.6, Cluster: 180, Yield: 6, Powdery: 4, Downy: 3, Botrytis: 2, Notes: "buds first and picks last"},
	{Name: "Cabernet franc", Aliases: []string{"Bouchet", "Breton"}, Colour: "red", Origin: "Bordeaux", Flowering: 1278, Veraison: 2628, Ripe: 3450, Budburst: "mid", Vigour: "moderate", Berry: 1.2, Cluster: 110, Yield: 8, Powdery: 3, Downy: 3, Botrytis: 2, Notes: "ripens a week before its offspring cabernet sauvignon"},
	{Name: "Malbec", Aliases: []string{"Cot", "Auxerrois noir"}, Colour: "red", Origin: "Cahors", Flowering: 1262, Veraison: 2618, Ripe: 3450, Budburst: "mid", Vigour: "high", Berry: 1.5, Cluster: 140, Yield: 8, Powdery: 3, Downy: 4, Botrytis: 3, Notes: "coulure in cool springs"},
	{Name: "Zinfandel", Aliases: []string{"Primitivo", "Tribidrag"}, Colour: "red", Origin: "Dalmatia", Flowering: 1290, Veraison: 2650, Ripe: 3650, Budburst: "mid", Vigour: "high", Berry: 1.8, Cluster: 200, Yield: 9, Powdery: 3, Downy: 3, Botrytis: 4, Notes: "ripens unevenly, raisins beside green berries"},
	{Name: "Chenin blanc", Aliases: []string{"Steen", "Pineau de la Loire"}, Colour: "white", Origin: "Loire", Flowering: 1270, Veraison: 2640, Ripe: 3450, Budburst: "early", Vigour: "high", Berry: 1.7, Cluster: 150, Yield: 10, Powdery: 4, Downy: 3, Botrytis: 4, Notes: "keeps its acid in warm sites"},
	{Name: "Viognier", Colour: "white", Origin: "Northern Rhone", Flowering: 1270, Veraison: 2595, Ripe: 3450, Budburst: "mid", Vigour: "moderate", Berry: 1.3, Cluster: 90, Yield: 6, Powdery: 4, Downy: 3, Botrytis: 2, Notes: "poor set gives light crops"},
	{Name: "Gamay", Aliases: []string{"Gamay noir"}, Colour: "red", Origin: "Beaujolais", Flowering: 1225, Veraison: 2510, Ripe: 3250, Budburst: "early", Vigour: "high", Berry: 1.6, Cluster: 130, Yield: 9, Powdery: 3, Downy: 3, Botrytis: 4, Notes: "fertile basal buds; spur pruned short"},
	{Name: "Mourvedre", Aliases: []string{"Monastrell", "Mataro"}, Colour: "red", Origin: "Valencia", Flowering: 1340, Veraison: 2780, Ripe: 3900, Budburst: "late", Vigour: "high", Berry: 1.4, Cluster: 150, Yield: 7, Powdery: 4, Downy: 2, Botrytis: 2, Notes: "the last to ripen; wants heat"},
	{Name: "Gruner Veltliner", Colour: "white", Origin: "Lower Austria", Flowering: 1250, Veraison: 2600, Ripe: 3400, Budburst: "mid", Vigour: "high", Berry: 1.6, Cluster: 170, Yield: 10, Powdery: 3, Downy: 3, Botrytis: 3, Notes: "crops heavily if not thinned"},
	{Name: "Albarino", Aliases: []string{"Alvarinho"}, Colour: "white", Origin: "Galicia", Flowering: 1260, Veraison: 2610, Ripe: 3400, Budburst: "mid", Vigour: "high", Berry: 1.4, Cluster: 90, Yield: 8, Powdery: 4, Downy: 3, Botrytis: 2, Notes: "thick skins stand Atlantic rain"},
	{Name: "Muscat blanc", Aliases: []string{"Moscato bianco", "Muscat a petits grains"}, Colour: "white", Origin: "Greece", Flowering: 1240, Veraison: 2560, Ripe: 3400, Budburst: "early", Vigour: "moderate", Berry: 1.6, Cluster: 120, Yield: 7, Powdery: 4, Downy: 4, Botrytis: 4, Notes: "sweet berries draw wasps and birds"},
	{Name: "Semillon", Colour: "white", Origin: "Bordeaux", Flowering: 1265, Veraison: 2620, Ripe: 3450, Budburst: "mid", Vigour: "high", Berry: 1.5, Cluster: 140, Yield: 10, Powdery: 3, Downy: 3, Botrytis: 5, Notes: "the noble rot of Sauternes"},
}

// All lists every variety in the catalogue, by name.
func All() []Variety {
	out := append([]Variety(nil), catalogue...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// accents folds the accented letters grape names are written with.
var accents = strings.NewReplacer(
	"ä", "a", "à", "a", "á", "a", "â", "a", "å", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ö", "o", "ó", "o", "ò", "o", "ô", "o", "ø", "o",
	"ü", "u", "ú", "u", "ù", "u", "û", "u", "ç", "c", "ñ", "n", "ß", "ss",
)

// key folds a name for matching: lower case, without accents, spaces or dashes.
func key(name string) string {
	var b strings.Builder
	for _, r := range accents.Replace(strings.ToLower(name)) {
		if unicode.IsLetter(r) && r < unicode.MaxASCII {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Named finds a variety by its name or any of its aliases, ignoring case, accents and
// spacing, so "Spätburgunder" and "spatburgunder" both find pinot noir.
func Named(name string) (Variety, error) {
	k := key(name)
	if k == "" {
		return Variety{}, fmt.Errorf("name a variety")
	}
	for _, v := range catalogue {
		if key(v.Name) == k {
			return v, nil
		}
		for _, a := range v.Aliases {
			if key(a) == k {
				return v, nil
			}
		}
	}
	var close []string
	for _, v := range catalogue {
		if strings.HasPrefix(key(v.Name), k) || strings.Contains(key(v.Name), k) {
			close = append(close, v.Name)
		}
	}
	if len(close) > 0 {
		return Variety{}, fmt.Errorf("no variety %q; did you mean %s?", name, strings.Join(close, " or "))
	}
	return Variety{}, fmt.Errorf("no variety %q in the catalogue", name)
}
