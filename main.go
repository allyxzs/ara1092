package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1092 — Sanitation Atlas (demo, 2026-12-17)",
		"pt": "ARA 1092 — Atlas de Saneamento (demo, 2026-12-17)",
		"es": "ARA 1092 — Atlas de Saneamiento (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, r := range s.Reports {
		fmt.Printf("- %-14s water %5.1f%%  sewage %5.1f%%  loss %5.1f%%  priority %5.2f  %-12s gaps %d/%d homes\n",
			r.Name, r.WaterPct, r.SewagePct, r.LossPct, r.PriorityScore, r.Status, r.WaterGapHomes, r.SewageGapHomes)
	}
	fmt.Printf("weighted coverage water %.2f%% · sewage %.2f%% · mean loss %.2f%% · %d homes without water · %d without sewage · worst %s\n",
		s.WaterCoveragePct, s.SewageCoveragePct, s.MeanLossPct, s.WaterGapHomes, s.SewageGapHomes, s.WorstPlace)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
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
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1092 1.0.0")
	case "demo":
		s, err := MapAtlas(DemoNeighborhoods())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "map", "mapear":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1092 map exemplo/bairros.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req mapRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := MapAtlas(req.Neighborhoods)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoNeighborhoods())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | map <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
