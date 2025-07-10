# Changelog

## 0.2.0 (2025-07-10)

- Part circles: a machine that sweeps an arc and reverses, through the area, the timer
  chart, the field, the map and the season.
- Pumping energy and its cost over a season, and the losses in the pivot's own fittings.
- Minor losses at each tower's joint.
- `regulators`, `sensitivity`, `nozzles`, `flowtest`, `compare`, `need` and the report's
  summary, regulator, sensitivity and lint sections.
- `--json` on the machine, pressure, field, runoff, season, tower and ET reports.
- `depth --net`, drift losses scaled for how low the sprinklers hang.
- `--from` and `--to` to run part of a weather file.
- Charts of a pass against the soil, the catch along the lateral and the season's
  depletion.
- A maker's own nozzle sizes in the machine file.
- Help examples for every command, and the `units`, `crops` and `soils` topics.
- Fixed: dry catch cans at the pivot point made the low quarter NaN, and cans at absurd
  radii overflowed the weights; losses wrote Celsius in a US report; a wiper's towers
  were given a whole circle of track.

## 0.1.0 (2025-04-26)

- Sprinkler packages with regulators, drops and plugged outlets, lateral hydraulics by
  Hazen-Williams or Darcy-Weisbach on level or sloping ground.
- Timer charts, application rate against Green-Ampt infiltration, catch can scoring.
- FAO 56 reference ET, crop coefficients, the root zone balance and the season by
  sectors.
- System capacity, pump head and operating point, end guns and field boundaries, tower
  loads, drive trains, chemigation and drift losses.
