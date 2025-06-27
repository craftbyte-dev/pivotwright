package cli

// examples are a command line for each command, run against the files in examples/, as
// help shows them.
var examples = map[string]string{
	"capacity":    "pivotwright capacity --peak 0.32in --hours 22 examples/north-quarter.json",
	"catchcan":    "pivotwright catchcan --can 4in examples/north-quarter-cans.csv",
	"chem":        "pivotwright chem --rate 30lb/ac --product uan32 --timer 50 examples/north-quarter.json",
	"compare":     "pivotwright compare examples/north-quarter.json examples/home-circle.json",
	"completion":  "pivotwright completion bash",
	"depth":       "pivotwright depth --depth 1in examples/north-quarter.json",
	"et":          "pivotwright et --lat 41.2 --elevation 1200ft --wind-at 10ft examples/july-weather.csv",
	"explain":     "pivotwright explain CU",
	"field":       "pivotwright field examples/home-circle.json",
	"flowtest":    "pivotwright flowtest --flow 845gpm --pressure 37psi examples/north-quarter.json",
	"info":        "pivotwright info examples/home-circle.json",
	"lint":        "pivotwright lint examples/north-quarter.json examples/home-circle.json",
	"losses":      "pivotwright losses --temperature 95F --humidity 20 --wind 12mph examples/north-quarter.json",
	"map":         "pivotwright map examples/home-circle.json",
	"need":        "pivotwright need --adjust examples/home-circle.json examples/july-weather.csv",
	"new":         "pivotwright new --units us --towers 6 --span 180ft --flow 700gpm",
	"nozzles":     "pivotwright nozzles --at 20psi examples/north-quarter.json",
	"package":     "pivotwright package examples/north-quarter.json",
	"pressure":    "pivotwright pressure --around examples/hillside-wiper.json",
	"pump":        "pivotwright pump examples/home-circle.json",
	"regulators":  "pivotwright regulators examples/north-quarter.json",
	"report":      "pivotwright report --only info,package,uniformity examples/north-quarter.json",
	"runoff":      "pivotwright runoff --depth 18mm examples/home-circle.json",
	"schedule":    "pivotwright schedule examples/home-circle.json examples/july-weather.csv",
	"schema":      "pivotwright schema",
	"sensitivity": "pivotwright sensitivity --by 15 examples/north-quarter.json",
	"towers":      "pivotwright towers --inflation 20psi examples/north-quarter.json",
	"uniformity":  "pivotwright uniformity --timer 40 examples/north-quarter.json",
}

// Example is the example command line for a command, and whether it has one.
func Example(name string) (string, bool) {
	e, ok := examples[name]
	return e, ok
}

// Commands lists every command's name in order.
func Commands() []string { return names() }
