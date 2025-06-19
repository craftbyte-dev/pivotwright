package cli

// filesHelp describes the machine file, every key with its units and defaults.
const filesHelp = `A machine file is JSON. Every quantity is a string with its unit, such as
"180 ft", "6 5/8 in", "800 gpm", "25 psi", "2.7 m/min", "1 in" or "8 mm".

  name          what to call the machine
  units         "metric" or "us": how results are written (metric)
  spans         the spans from the pivot out, each:
                  count     how many alike (1)
                  length    tower to tower
                  pipe      a sold size (10, 8 5/8, 8, 6 5/8, 6, 5 9/16, 4 1/2)
                            or an inside diameter with its unit
                  spacing   between outlets (114 in)
  overhang      past the last tower: length, pipe, spacing
  flow          system flow on the lateral, end gun not included
  endPressure   pipe pressure wanted at the last outlet
  regulator     regulator setting; leave out for an open package
  drop          how far the nozzles hang below the pipe (0)
  friction      {"formula": "hazen-williams", "c": 130} or
                {"formula": "darcy-weisbach", "roughness": "0.15 mm"},
                either with "joints": the loss coefficient of each tower's joint
  catalog       nozzle catalog: "plain", #3 to #50 in half sizes
  speed         the last tower's full speed, or instead
  drive         {"motor": 1740 or "hz": 60, "centre": 40, "wheel": 52,
                 "tyre": "11.2-38"}
  ground        {"slope": "1.5%", "toward": 90} for a field on a slope, or
                {"profile": [{"at": "0 ft", "height": "0 ft"}, ...]} along the
                lateral; on a slope the package is designed pointing uphill
  sprinkler     {"type": "spray", "rotator", "impact" or "lepa",
                 "throw": wetted diameter}
  soil          {"texture": "silt loam", "ks": "0.3 in/h", "wetness": 0.4,
                 "storage": "0.2 in", "available": "2 in/ft"}
  season        {"crop": "maize", "planted": "2025-05-01",
                 "stages": [30, 40, 50, 30],
                 "site": {"latitude": 41.2, "elevation": "1200 ft",
                          "windAt": "2 m"},
                 "depth": gross depth a pass, "hours": 24,
                 "efficiency": 0.85, "sectors": 36,
                 "start": depletion on the weather's first day}
  supply        {"lift": "150 ft", "rise": "6 ft", "riser": "4 m",
                 "pivotLoss": "3 psi" lost in the pivot's own fittings,
                 "main": {"length", "pipe", "friction", "fittings": 0.1},
                 "pump": {"shutoff", "flow", "head", "efficiency": 0.75},
                 "motor": 0.92, "price": a kWh}
  field         {"unit": "ft", "pivot": [x, y], "boundary": [[x, y], ...]}
                x east and y north
  endGun        {"nozzle": "0.6 in", "booster": "25 psi", "cd": 0.97,
                 "reach": 0.75, "cover": 0.5}

Weather files are CSV with a date column and any of tmax, tmin, tdew, rhmax,
rhmin, rhmean, wind, solar, sun and rain, each with its unit in brackets:
  date,tmax (F),tmin (F),rhmax (%),rhmin (%),wind (mph),solar (MJ/m2),rain (in)

Catch can tests are CSV with a radius and a depth or a volume column:
  radius (ft),depth (in)       radius (m),volume (mL)
`
