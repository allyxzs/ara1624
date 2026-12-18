package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var titles = map[string]string{"en": "ARA 1624 — Photosynthesis Lab (demo, 2026-12-18)", "pt": "ARA 1624 — Laboratório de Fotossíntese (demo, 2026-12-18)", "es": "ARA 1624 — Laboratorio de Fotosíntesis (demo, 2026-12-18)"}
var labels = map[string]map[string]string{"en": {"m1": "Assimilation rate", "m2": "Oxygen per day", "m3": "Glucose per day", "m4": "Limiting factor efficiency", "r1": "Light efficiency", "r2": "CO2 efficiency", "r3": "Temperature efficiency", "r4": "Water efficiency", "r5": "Limiting factor", "light": "light", "co2": "CO2", "temperature": "temperature", "water": "water"}, "pt": {"m1": "Taxa de assimilação", "m2": "Oxigênio por dia", "m3": "Glicose por dia", "m4": "Eficiência do fator limitante", "r1": "Eficiência da luz", "r2": "Eficiência do CO2", "r3": "Eficiência da temperatura", "r4": "Eficiência da água", "r5": "Fator limitante", "light": "luz", "co2": "CO2", "temperature": "temperatura", "water": "água"}, "es": {"m1": "Tasa de asimilación", "m2": "Oxígeno por día", "m3": "Glucosa por día", "m4": "Eficiencia del factor limitante", "r1": "Eficiencia de la luz", "r2": "Eficiencia del CO2", "r3": "Eficiencia de la temperatura", "r4": "Eficiencia del agua", "r5": "Factor limitante", "light": "luz", "co2": "CO2", "temperature": "temperatura", "water": "agua"}}

func printSummary(s Summary, lang string) {
	lab := labels[lang]
	if lab == nil {
		lab = labels["en"]
		lang = "en"
	}
	fmt.Println(titles[lang])
	for _, m := range s.Metrics {
		fmt.Printf("- %-28s %g %s\n", lab[m.ID], m.Value, m.Unit)
	}
	for _, r := range s.Rows {
		value := r.Value
		if r.ValueKey != "" {
			value = lab[r.ValueKey]
		}
		note := ""
		if r.NoteID != "" {
			note = " — " + lab[r.NoteID]
		}
		fmt.Printf("  %-28s %v %s%s\n", lab[r.ID], value, r.Unit, note)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1624 1.0.0")
	case "demo":
		s, err := Analyze(DemoInput())
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "analyze", "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1624 analyze exemplo/folha.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var inp Input
		if err := json.Unmarshal(raw, &inp); err != nil {
			fail(err)
		}
		s, err := Analyze(inp)
		if err != nil {
			fail(err)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, err := Analyze(DemoInput())
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
