package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoRate(t *testing.T) {
	s, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(s.Headline-14.49) > 0.05 {
		t.Fatalf("rate: %v", s.Headline)
	}
	if s.Extra["limiting_factor"] != "co2" {
		t.Fatalf("limiting: %v", s.Extra["limiting_factor"])
	}
}

func TestDemoOxygenAndGlucose(t *testing.T) {
	s, _ := Analyze(DemoInput())
	if math.Abs(s.Extra["o2_l_day"].(float64)-30.67) > 0.2 {
		t.Fatalf("o2: %v", s.Extra["o2_l_day"])
	}
	if math.Abs(s.Extra["glucose_g_day"].(float64)-37.56) > 0.3 {
		t.Fatalf("glucose: %v", s.Extra["glucose_g_day"])
	}
}

func TestDarknessNoPhotosynthesis(t *testing.T) {
	inp := DemoInput()
	inp.LightUMOL = 0
	s, err := Analyze(inp)
	if err != nil {
		t.Fatal(err)
	}
	if s.Headline != 0 || s.Extra["limiting_factor"] != "light" {
		t.Fatalf("dark: %v %v", s.Headline, s.Extra["limiting_factor"])
	}
}

func TestMoreLightMoreRateSaturating(t *testing.T) {
	low := DemoInput()
	low.LightUMOL = 200
	high := DemoInput()
	high.LightUMOL = 2000
	sl, _ := Analyze(low)
	sh, _ := Analyze(high)
	if !(sh.Headline > sl.Headline && sh.Headline < 28) {
		t.Fatalf("saturation: low %v high %v", sl.Headline, sh.Headline)
	}
}

func TestTemperatureOptimum(t *testing.T) {
	opt := DemoInput()
	opt.TempC = 25
	cold := DemoInput()
	cold.TempC = 5
	so, _ := Analyze(opt)
	sc, _ := Analyze(cold)
	if !(so.Headline > sc.Headline) {
		t.Fatalf("optimum: %v vs %v", so.Headline, sc.Headline)
	}
}

func TestErrors(t *testing.T) {
	for _, mut := range []func(*Input){
		func(i *Input) { i.LightUMOL = -1 },
		func(i *Input) { i.CO2PPM = 5000 },
		func(i *Input) { i.TempC = 80 },
		func(i *Input) { i.WaterPercent = 101 },
	} {
		inp := DemoInput()
		mut(&inp)
		if _, err := Analyze(inp); err == nil {
			t.Fatalf("expected error for %+v", inp)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	s, _ := Analyze(DemoInput())
	if ChartSVG(s) != ChartSVG(s) || !strings.Contains(ChartSVG(s), "co2") {
		t.Fatal("chart must be deterministic and list factors")
	}
}
