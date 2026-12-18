package main

import (
	"fmt"
	"math"
)

type Input struct {
	LightUMOL    float64 `json:"light_umol"`
	CO2PPM       float64 `json:"co2_ppm"`
	TempC        float64 `json:"temp_c"`
	WaterPercent float64 `json:"water_percent"`
}

func DemoInput() Input {
	return Input{LightUMOL: 800, CO2PPM: 420, TempC: 24, WaterPercent: 75}
}

func r2(x float64) float64 { return math.Round(x*100) / 100 }

// Assimilation model: A_max 28 umol/m2/s scaled by saturating light and CO2
// responses, a Gaussian temperature optimum at 25 C and a water factor.
func Analyze(inp Input) (Summary, error) {
	if inp.LightUMOL < 0 || inp.LightUMOL > 2500 {
		return Summary{}, fmt.Errorf("light_umol must be 0-2500")
	}
	if inp.CO2PPM < 0 || inp.CO2PPM > 2000 {
		return Summary{}, fmt.Errorf("co2_ppm must be 0-2000")
	}
	if inp.TempC < -10 || inp.TempC > 50 {
		return Summary{}, fmt.Errorf("temp_c must be -10 to 50")
	}
	if inp.WaterPercent < 0 || inp.WaterPercent > 100 {
		return Summary{}, fmt.Errorf("water_percent must be 0-100")
	}
	lightF := inp.LightUMOL / (inp.LightUMOL + 200)
	co2F := inp.CO2PPM / (inp.CO2PPM + 150)
	tempF := math.Exp(-math.Pow(inp.TempC-25, 2) / (2 * 100))
	waterF := math.Min(1, inp.WaterPercent/85)
	rate := 28 * lightF * co2F * tempF * waterF
	molPerDay := rate * 86400 / 1e6 // umol/m2/s -> mol/m2/day
	o2Litres := molPerDay * 24.5    // molar volume near 25 C
	glucoseG := molPerDay / 6 * 180
	factors := []struct {
		id string
		f  float64
	}{{"light", lightF}, {"co2", co2F}, {"temperature", tempF}, {"water", waterF}}
	limiting := factors[0]
	for _, f := range factors {
		if f.f < limiting.f {
			limiting = f
		}
	}
	s := Summary{Headline: r2(rate), HeadlineUnit: "umol/m2/s",
		Extra: map[string]any{"rate_umol_m2_s": r2(rate), "o2_l_day": r2(o2Litres),
			"glucose_g_day": r2(glucoseG), "limiting_factor": limiting.id}}
	s.Metrics = []Metric{
		{ID: "m1", Value: r2(rate), Unit: "umol/m2/s"},
		{ID: "m2", Value: r2(o2Litres), Unit: "L/m2"},
		{ID: "m3", Value: r2(glucoseG), Unit: "g/m2"},
		{ID: "m4", Value: r2(100 * limiting.f), Unit: "%"},
	}
	for i, f := range factors {
		s.Rows = append(s.Rows, Row{ID: fmt.Sprintf("r%d", i+1), Value: r2(100 * f.f), Unit: "%"})
		s.Series = append(s.Series, Point{Label: f.id, Value: r2(100 * f.f)})
	}
	s.Rows = append(s.Rows, Row{ID: "r5", Value: limiting.id, ValueKey: limiting.id, Unit: ""})
	return s, nil
}
