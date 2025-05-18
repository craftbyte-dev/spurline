package vineyard

// Schema is the JSON Schema of a vineyard record, for editors that check files as they
// are written.
func Schema() map[string]any {
	str := map[string]any{"type": "string"}
	date := map[string]any{"type": "string", "pattern": `^\d{4}-\d{2}-\d{2}$`}
	num := func(min, max float64) map[string]any {
		return map[string]any{"type": "number", "minimum": min, "maximum": max}
	}
	object := func(required []string, props map[string]any) map[string]any {
		return map[string]any{"type": "object", "required": required, "properties": props, "additionalProperties": false}
	}
	spray := object([]string{"date", "product", "rate"}, map[string]any{
		"date": date, "product": str, "rate": num(0, 1000), "water_l_ha": num(0, 5000), "note": str,
	})
	estimate := object([]string{"date", "tonnes"}, map[string]any{"date": date, "tonnes": num(0, 10000)})
	harvest := object([]string{"date", "tonnes"}, map[string]any{
		"date": date, "tonnes": num(0, 10000), "brix": num(0, 40), "acid": num(0, 30), "ph": num(2.5, 4.5), "buyer": str,
	})
	corner := map[string]any{"type": "array", "items": map[string]any{"type": "number"}, "minItems": 2, "maxItems": 2}
	block := object([]string{"id", "variety", "rootstock", "planted", "rows", "vines", "area_ha", "row_spacing_m",
		"vine_spacing_m", "trellis"}, map[string]any{
		"id": str, "name": str, "variety": str, "clone": str, "rootstock": str,
		"planted":        map[string]any{"type": "integer", "minimum": 1850, "maximum": 2100},
		"rows":           map[string]any{"type": "integer", "minimum": 1},
		"vines":          map[string]any{"type": "integer", "minimum": 1},
		"area_ha":        num(0, 500),
		"row_spacing_m":  num(0.8, 6),
		"vine_spacing_m": num(0.5, 4),
		"trellis":        str,
		"bearing":        num(0, 180),
		"corners":        map[string]any{"type": "array", "items": corner, "minItems": 3},
		"sprays":         map[string]any{"type": "array", "items": spray},
		"estimates":      map[string]any{"type": "array", "items": estimate},
		"harvests":       map[string]any{"type": "array", "items": harvest},
		"notes":          str,
	})
	product := object([]string{"name"}, map[string]any{
		"name": str, "frac": str, "target": str, "unit": str,
		"phi_days":  map[string]any{"type": "integer", "minimum": 0, "maximum": 120},
		"rei_hours": num(0, 720),
	})
	return map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"title":                "spurline vineyard record",
		"type":                 "object",
		"required":             []string{"name", "latitude", "blocks"},
		"additionalProperties": false,
		"properties": map[string]any{
			"name": str, "latitude": num(-60, 60), "elevation_m": num(-500, 4000), "weather": str,
			"blocks":   map[string]any{"type": "array", "items": block, "minItems": 1},
			"products": map[string]any{"type": "array", "items": product},
		},
	}
}
