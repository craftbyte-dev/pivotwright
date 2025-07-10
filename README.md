# pivotwright

Design and check centre pivot irrigation machines from the command line: size the
sprinkler package, follow the pressure down the lateral, and work out what the water
does when it lands, whether the soil takes it, whether the crop gets enough, and what the
pump costs to run.

- **The package.** A nozzle for every outlet so each ring of ground gets the same depth,
  with pressure regulators, drops, plugged outlets near the pivot, an end gun, and pipe
  friction by Hazen-Williams or Darcy-Weisbach. On a sloping field the package is
  designed with the lateral pointing uphill and checked all the way round.
- **Where the water lands.** Application rate under spray plates, rotators, impact
  sprinklers and LEPA bubblers against Green-Ampt infiltration, with ponding, surface
  storage and runoff. A predicted catch can test from the package, and the score of a
  real one by Heermann and Hein.
- **The season.** Reference ET by FAO 56 Penman-Monteith from a weather file, crop
  coefficients through the stages, the root zone water balance, and a day by day run of
  the machine round its field in sectors, so a pivot with too little capacity is seen to
  fall behind in a hot spell.
- **The machine and its supply.** Timer charts, drive train speeds, tower loads and
  wheel ground pressure, end gun arcs fitted to the field boundary, part circles, the
  pump's operating point and the energy a season takes, chemigation injection rates,
  and drift and evaporation losses.

Standard library only. Go 1.23 or later.

## Install

```sh
go install github.com/craftbyte-dev/pivotwright/cmd/pivotwright@latest
pivotwright help
```

## Commands

The machine and its package:

| command       | what it does                                                         |
| ------------- | -------------------------------------------------------------------- |
| `info`        | spans, towers, length, area watered, outlets, capacity and speed     |
| `package`     | the sprinkler chart: a nozzle for every outlet                       |
| `pressure`    | pressure and flow at each tower; `--around` a sloping field          |
| `nozzles`     | the nozzle chart at the package's pressures                          |
| `regulators`  | every regulator setting tried, and the highest that holds            |
| `sensitivity` | how the package moves with the end pressure and the flow             |
| `compare`     | two machine files side by side                                       |
| `flowtest`    | a flowmeter and gauge reading against the package, for worn nozzles |

Where the water lands:

| command      | what it does                                                     |
| ------------ | ---------------------------------------------------------------- |
| `depth`      | the timer chart; `--net` after drift and evaporation             |
| `runoff`     | application rate against the soil's intake at each tower         |
| `uniformity` | the catch can test the package should give, span by span         |
| `catchcan`   | score a real catch can test from CSV                             |
| `losses`     | drift and evaporation from the nozzles in a day's weather        |
| `field`      | the circle in its field: dry corners, end gun arcs and over throw |
| `map`        | a plan of the machine in its field as SVG                        |

The season and the supply:

| command    | what it does                                                     |
| ---------- | ---------------------------------------------------------------- |
| `et`       | reference ET a day from a weather file                           |
| `need`     | the crop's water use stage by stage                              |
| `schedule` | the machine run through the weather, sector by sector            |
| `capacity` | the system flow against a peak use                               |
| `pump`     | total dynamic head, the operating point and energy an acre inch |
| `towers`   | tower loads, wheel ground pressure and the track each runs       |
| `chem`     | injection rates for fertiliser put through the machine           |

Files and help: `report` (Markdown), `lint`, `new`, `schema`, `explain`, `completion`,
and `help` for any command or for the `files`, `units`, `crops` and `soils` topics.

Most reports take `--json`, and the drawings `--svg` or `--out`. Exit codes: 0 done,
1 a file or value could not be used, 2 the command line was wrong, 3 the machine was
checked and found wanting.

## A machine file

```json
{
  "name": "North quarter",
  "units": "us",
  "spans": [
    {"count": 5, "length": "180 ft", "pipe": "6 5/8", "spacing": "114 in"},
    {"count": 2, "length": "180 ft", "pipe": "6", "spacing": "114 in"}
  ],
  "overhang": {"length": "82 ft", "pipe": "4 1/2", "spacing": "57 in"},
  "flow": "800 gpm",
  "endPressure": "25 psi",
  "regulator": "15 psi",
  "drop": "8 ft",
  "speed": "9 ft/min"
}
```

Every quantity carries its unit, metric or US, and a file can mix them. The sprinkler,
soil, season, supply, field, end gun, ground slope and arc are all optional;
`pivotwright help files` describes each key and `pivotwright schema` gives a JSON Schema
for an editor to check a file with.

## Examples

`examples/` holds a quarter section machine in US units, a metric machine with its
field, end gun, well and season, a part circle on a hillside, a fortnight of July
weather and a catch can test:

```sh
pivotwright package examples/north-quarter.json
pivotwright report examples/home-circle.json
pivotwright schedule examples/home-circle.json examples/july-weather.csv
pivotwright runoff --depth 0.75in examples/hillside-wiper.json
pivotwright map --out home.svg examples/home-circle.json
```

Every command's help ends with an example that runs against these files.

## Caveats

The figures behind the models were transcribed for this tool and should be checked
against their sources before a design is relied on: the FAO 56 crop coefficients, stage
lengths and depletion fractions; the Green-Ampt parameters of Rawls, Brakensiek and
Miller and the available water of FAO 56 table 19; Trimmer's fit for drift and
evaporation, which is an upper figure for drops hung under a pivot; the end gun throw
fit; and the nozzle discharge coefficient, pipe walls and regulator margins, which vary
by maker. A maker's own nozzle chart and pipe figures belong in the machine file.
