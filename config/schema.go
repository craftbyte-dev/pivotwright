package config

// Schema is a JSON Schema for the machine file, so an editor can check a file as it is
// typed and offer the keys. It describes what the reader takes; the reader stays the
// judge of what a file means.
func Schema() map[string]any {
	q := func(desc string) map[string]any {
		return map[string]any{"type": "string", "description": desc + ", with its unit"}
	}
	num := func(desc string) map[string]any { return map[string]any{"type": "number", "description": desc} }
	obj := func(props map[string]any, required ...string) map[string]any {
		o := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
		if len(required) > 0 {
			o["required"] = required
		}
		return o
	}
	span := obj(map[string]any{
		"count":   map[string]any{"type": "integer", "minimum": 1, "description": "how many alike"},
		"length":  q("tower to tower"),
		"pipe":    map[string]any{"type": "string", "description": "a sold size such as 6 5/8, or an inside diameter with its unit"},
		"spacing": q("between outlets"),
	}, "length", "pipe")
	friction := obj(map[string]any{
		"formula":   map[string]any{"enum": []string{"hazen-williams", "darcy-weisbach"}},
		"c":         num("Hazen-Williams roughness coefficient"),
		"roughness": q("Darcy-Weisbach absolute roughness"),
		"joints":    num("minor loss coefficient of each tower's joint"),
	})
	point := obj(map[string]any{"at": q("radius"), "height": q("height of the ground")}, "at", "height")
	return map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"title":   "pivotwright machine file",
		"type":    "object",
		"properties": map[string]any{
			"name":        map[string]any{"type": "string"},
			"units":       map[string]any{"enum": []string{"metric", "us"}},
			"spans":       map[string]any{"type": "array", "items": span, "minItems": 1},
			"overhang":    span,
			"flow":        q("system flow on the lateral"),
			"endPressure": q("pipe pressure at the last outlet"),
			"regulator":   q("regulator setting"),
			"drop":        q("nozzle height below the pipe"),
			"friction":    friction,
			"catalog": map[string]any{"oneOf": []any{
				map[string]any{"enum": []string{"plain"}},
				obj(map[string]any{"name": map[string]any{"type": "string"}, "cd": num("discharge coefficient"), "min": num("smallest size"), "max": num("largest size"), "step": num("between sizes")}),
			}},
			"speed": q("the last tower's full speed"),
			"drive": obj(map[string]any{"motor": num("motor rpm"), "hz": map[string]any{"enum": []int{50, 60}}, "centre": num("centre gearbox ratio"), "wheel": num("wheel gearbox ratio"), "tyre": map[string]any{"type": "string", "description": "such as 11.2-38"}}),
			"ground": obj(map[string]any{
				"slope":   map[string]any{"type": "string", "description": "such as 2%"},
				"toward":  num("bearing the field rises toward"),
				"profile": map[string]any{"type": "array", "items": point},
			}),
			"sprinkler": obj(map[string]any{"type": map[string]any{"enum": []string{"spray", "rotator", "impact", "lepa"}}, "throw": q("wetted diameter")}),
			"soil": obj(map[string]any{
				"texture": map[string]any{"type": "string"}, "ks": q("saturated conductivity"), "wetness": num("share of the way to saturated"),
				"storage": q("surface storage"), "available": map[string]any{"type": "string", "description": "such as 2 in/ft"},
			}, "texture"),
			"season": obj(map[string]any{
				"crop": map[string]any{"type": "string"}, "stages": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "minItems": 4, "maxItems": 4},
				"planted": map[string]any{"type": "string", "format": "date"},
				"site":    obj(map[string]any{"latitude": num("degrees, north positive"), "elevation": q("above sea level"), "windAt": q("anemometer height")}, "latitude"),
				"depth":   q("gross depth a pass"), "start": q("depletion on the weather's first day"), "hours": num("running hours a day"), "efficiency": num("share reaching the roots"), "sectors": map[string]any{"type": "integer"},
			}, "crop", "planted", "site", "depth"),
			"supply": obj(map[string]any{
				"lift": q("water to the pump"), "rise": q("pump to the pivot ground"), "riser": q("pivot ground to the lateral"), "pivotLoss": q("lost in the pivot's fittings"),
				"main":  obj(map[string]any{"length": q("main line length"), "pipe": q("main line bore"), "friction": friction, "fittings": num("minor losses as a share")}, "length", "pipe"),
				"pump":  obj(map[string]any{"shutoff": q("head at no flow"), "flow": q("rated flow"), "head": q("rated head"), "efficiency": num("at the rated point")}, "shutoff", "flow", "head"),
				"motor": num("motor efficiency"), "price": num("a kWh"),
			}),
			"field": obj(map[string]any{
				"unit":     map[string]any{"type": "string"},
				"pivot":    map[string]any{"type": "array", "items": map[string]any{"type": "number"}, "minItems": 2, "maxItems": 2},
				"boundary": map[string]any{"type": "array", "items": map[string]any{"type": "array", "items": map[string]any{"type": "number"}, "minItems": 2, "maxItems": 2}, "minItems": 3},
			}, "unit", "pivot", "boundary"),
			"endGun": obj(map[string]any{"nozzle": q("nozzle bore"), "booster": q("booster pressure"), "cd": num("discharge coefficient"), "reach": num("share of the throw added"), "cover": num("share of the strip that must be field")}, "nozzle"),
			"arc":    obj(map[string]any{"from": num("bearing"), "to": num("bearing")}, "from", "to"),
		},
		"required":             []string{"spans", "flow", "endPressure"},
		"additionalProperties": false,
	}
}
