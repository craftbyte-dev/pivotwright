// Package et works out reference evapotranspiration, the water a short green grass
// would use, by the FAO 56 Penman-Monteith equation from a day's weather:
//
//	ET0 = (0.408 D (Rn - G) + g 900 / (T + 273) u2 (es - ea)) / (D + g (1 + 0.34 u2))
//
// with D the slope of the vapour pressure curve, g the psychrometric constant, Rn the
// net radiation and u2 the wind at two metres. When the day's radiation is not known it
// is estimated from the spread of temperature, as Hargreaves does.
package et

import (
	"errors"
	"fmt"
	"math"
)

// Saturation is the saturation vapour pressure at a temperature in Celsius, kPa.
func Saturation(t float64) float64 { return 0.6108 * math.Exp(17.27*t/(t+237.3)) }

// SlopeOf is the slope of the saturation vapour pressure curve at t, kPa per degree.
func SlopeOf(t float64) float64 { return 4098 * Saturation(t) / ((t + 237.3) * (t + 237.3)) }

// Psychrometric is the psychrometric constant at an elevation in metres, kPa per degree.
func Psychrometric(z float64) float64 {
	p := 101.3 * math.Pow((293-0.0065*z)/293, 5.26)
	return 0.665e-3 * p
}

// WindAt2m brings a wind measured at height z metres to the two metres the equation
// wants.
func WindAt2m(u, z float64) float64 {
	if z == 2 {
		return u
	}
	return u * 4.87 / math.Log(67.8*z-5.42)
}

// Site is where the weather was taken.
type Site struct {
	Latitude  float64 // degrees, north positive
	Elevation float64 // metres above sea level
	WindAt    float64 // anemometer height, metres; 0 means 2
}

// Day is one day's weather. Leave a field NaN when it was not measured: the actual
// vapour pressure comes from the dew point, or both humidities, or the mean humidity, or
// the minimum temperature, in that order; radiation from the solar radiation, or the
// sunshine hours, or the temperature spread.
type Day struct {
	Year   int
	DOY    int     // day of the year, 1 to 366
	Tmax   float64 // C
	Tmin   float64 // C
	RHmax  float64 // percent
	RHmin  float64 // percent
	RHmean float64 // percent
	Tdew   float64 // C
	Wind   float64 // m/s at the site's anemometer height
	Solar  float64 // MJ/m2 a day
	Sun    float64 // hours of bright sunshine
}

// Blank is a day with nothing but its date, for the fields to be filled in.
func Blank(year, doy int) Day {
	n := math.NaN()
	return Day{Year: year, DOY: doy, Tmax: n, Tmin: n, RHmax: n, RHmin: n, RHmean: n, Tdew: n, Wind: n, Solar: n, Sun: n}
}

func has(v float64) bool { return !math.IsNaN(v) }

// Extraterrestrial is the radiation at the top of the atmosphere over a day, MJ/m2,
// with the day length in hours.
func Extraterrestrial(latitude float64, doy int) (ra, hours float64) {
	phi := latitude * math.Pi / 180
	j := float64(doy)
	dr := 1 + 0.033*math.Cos(2*math.Pi/365*j)
	delta := 0.409 * math.Sin(2*math.Pi/365*j-1.39)
	x := math.Max(-1, math.Min(1, -math.Tan(phi)*math.Tan(delta)))
	ws := math.Acos(x)
	ra = 24 * 60 / math.Pi * 0.0820 * dr * (ws*math.Sin(phi)*math.Sin(delta) + math.Cos(phi)*math.Cos(delta)*math.Sin(ws))
	return math.Max(0, ra), 24 / math.Pi * ws
}

// Actual is the actual vapour pressure of the day's air, kPa.
func (d Day) Actual() (float64, error) {
	switch {
	case has(d.Tdew):
		return Saturation(d.Tdew), nil
	case has(d.RHmax) && has(d.RHmin):
		return (Saturation(d.Tmin)*d.RHmax/100 + Saturation(d.Tmax)*d.RHmin/100) / 2, nil
	case has(d.RHmean):
		return d.RHmean / 100 * (Saturation(d.Tmax) + Saturation(d.Tmin)) / 2, nil
	case has(d.Tmin):
		// in a humid place the dew point is close to the night's low
		return Saturation(d.Tmin), nil
	}
	return 0, errors.New("no humidity, dew point or minimum temperature to find the vapour pressure from")
}

// Result is a day's reference ET and what went into it.
type Result struct {
	ET0       float64 // mm a day
	Rn        float64 // net radiation, MJ/m2
	Rs        float64 // solar radiation used, MJ/m2
	Estimated bool    // the radiation was estimated from the temperature spread
}

// PenmanMonteith works out a day's reference ET.
func PenmanMonteith(s Site, d Day) (Result, error) {
	if !has(d.Tmax) || !has(d.Tmin) {
		return Result{}, errors.New("the day needs a maximum and a minimum temperature")
	}
	if d.Tmin > d.Tmax {
		return Result{}, fmt.Errorf("the minimum %g C is above the maximum %g C", d.Tmin, d.Tmax)
	}
	if d.DOY < 1 || d.DOY > 366 {
		return Result{}, fmt.Errorf("day %d of the year", d.DOY)
	}
	if !has(d.Wind) {
		return Result{}, errors.New("the day needs a wind speed")
	}
	t := (d.Tmax + d.Tmin) / 2
	es := (Saturation(d.Tmax) + Saturation(d.Tmin)) / 2
	ea, err := d.Actual()
	if err != nil {
		return Result{}, err
	}
	ea = math.Min(ea, es)
	ra, hours := Extraterrestrial(s.Latitude, d.DOY)
	res := Result{}
	switch {
	case has(d.Solar):
		res.Rs = d.Solar
	case has(d.Sun):
		res.Rs = (0.25 + 0.5*math.Min(d.Sun, hours)/hours) * ra
	default:
		res.Rs = 0.16 * math.Sqrt(d.Tmax-d.Tmin) * ra
		res.Estimated = true
	}
	rso := (0.75 + 2e-5*s.Elevation) * ra
	rns := (1 - 0.23) * res.Rs
	ratio := 1.0
	if rso > 0 {
		ratio = math.Min(1, res.Rs/rso)
	}
	const sigma = 4.903e-9
	tk := (math.Pow(d.Tmax+273.16, 4) + math.Pow(d.Tmin+273.16, 4)) / 2
	rnl := sigma * tk * (0.34 - 0.14*math.Sqrt(ea)) * (1.35*ratio - 0.35)
	res.Rn = rns - rnl
	h := s.WindAt
	if h == 0 {
		h = 2
	}
	u2 := WindAt2m(d.Wind, h)
	delta := SlopeOf(t)
	gamma := Psychrometric(s.Elevation)
	num := 0.408*delta*res.Rn + gamma*900/(t+273)*u2*(es-ea)
	res.ET0 = math.Max(0, num/(delta+gamma*(1+0.34*u2)))
	return res, nil
}

// Hargreaves is the reference ET from temperatures alone, mm a day.
func Hargreaves(latitude float64, doy int, tmax, tmin float64) float64 {
	ra, _ := Extraterrestrial(latitude, doy)
	return math.Max(0, 0.0023*((tmax+tmin)/2+17.8)*math.Sqrt(math.Max(0, tmax-tmin))*0.408*ra)
}
