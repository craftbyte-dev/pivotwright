package et_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/pivotwright/et"
	"github.com/craftbyte-dev/pivotwright/units"
)

func TestReadWeather(t *testing.T) {
	text := `# station 4, Hollin farm
date,tmax (F),tmin (F),rhmax (%),rhmin,wind (mph),solar (W/m2),rain (in)
2025-07-01,90,62,85,30,6,300,
2025-07-02,88,60,90,35,8,,0.4
`
	recs, err := et.ReadWeather(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 || recs[0].Day.DOY != 182 || recs[0].Day.Year != 2025 {
		t.Fatalf("%+v", recs)
	}
	d := recs[0].Day
	near(t, "tmax", d.Tmax, 32.2222, 1e-3)
	near(t, "wind", d.Wind, 6*0.44704, 1e-9)
	near(t, "solar", d.Solar, 25.92, 1e-9)
	if !math.IsNaN(recs[0].Rain) || !math.IsNaN(recs[1].Day.Solar) || !math.IsNaN(d.Tdew) {
		t.Error("blank cells were filled")
	}
	near(t, "rain", recs[1].Rain, 0.4*units.Inch, 1e-12)
	if _, err := et.PenmanMonteith(et.Site{Latitude: 41, Elevation: 400}, recs[1].Day); err != nil {
		t.Error(err)
	}
}

func TestReadWeatherUnits(t *testing.T) {
	text := "date,tmax (C),tmin,tdew (C),rhmean,sun (h),solar (langley),wind (km/h),rain (mm)\n2025-05-10,20,8,5,60,7,500,18,2\n"
	recs, err := et.ReadWeather(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	d := recs[0].Day
	if d.Tmax != 20 || d.Tdew != 5 || d.RHmean != 60 || d.Sun != 7 || math.Abs(d.Solar-20.92) > 1e-9 || math.Abs(d.Wind-5) > 1e-9 || math.Abs(recs[0].Rain-0.002) > 1e-12 {
		t.Errorf("%+v", recs[0])
	}
}

func TestReadWeatherRefuses(t *testing.T) {
	cases := map[string]string{
		"date,tmax (C)\n":                                 "a header row and at least one day",
		"day,tmax (C)\n1,20\n":                            `no weather column "day"`,
		"tmax (C)\n20\n":                                  "no date column",
		"date,tmax (K)\n2025-01-01,280\n":                 `tmax: "K" is not C or F`,
		"date,rhmin (fraction)\n2025-01-01,0.4\n":         "humidity is in %",
		"date,wind (knots)\n2025-01-01,3\n":               `wind: "knots" is not a speed`,
		"date,solar (kWh)\n2025-01-01,3\n":                "solar:",
		"date,sun (min)\n2025-01-01,3\n":                  "sun:",
		"date,rain (gal)\n2025-01-01,3\n":                 `rain: "gal" is not a depth`,
		"date,tmax (C)\n2025-01-01\n":                     "row 2: 1 cells under 2 headings",
		"date,tmax (C)\n1 June,20\n":                      `row 2: "1 June" is not a date`,
		"date,tmax (C)\n2025-01-01,hot\n":                 `row 2: "hot" is not a number`,
		"date,tmax (C)\n2025-01-01,20\n2025-01-03,21\n":   "row 3: 2025-01-03 does not follow 2025-01-01",
		"date,tmax (C)\n2025-01-01,20\n\"2025-01-02,21\n": "",
	}
	for text, want := range cases {
		if _, err := et.ReadWeather(strings.NewReader(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func FuzzReadWeather(f *testing.F) {
	f.Add("date,tmax (F),tmin (F),rain (in)\n2025-07-01,90,62,\n2025-07-02,88,60,0.4\n")
	f.Add("date,wind (km/h),solar (langley)\n2025-01-01,3,200\n")
	f.Add("date,tmax (C)\n2025-02-28,1e308\n2025-03-01,-1e308\n")
	f.Fuzz(func(t *testing.T, text string) {
		recs, err := et.ReadWeather(strings.NewReader(text))
		if err != nil {
			return
		}
		for i, r := range recs {
			if i > 0 && !r.Date.Equal(recs[i-1].Date.AddDate(0, 0, 1)) {
				t.Fatalf("row %d does not follow the one before", i)
			}
			// a day read without error can be worked out or refused, never crash
			_, _ = et.PenmanMonteith(et.Site{Latitude: 40}, r.Day)
		}
	})
}
