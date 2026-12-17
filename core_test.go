package main

import (
	"os"
	"strings"
	"testing"
)

func TestPriorityAndStatus(t *testing.T) {
	if PriorityScore(100, 100, 0) != 0 || StatusFor(0) != "consolidated" {
		t.Fatal("perfect coverage should score 0/consolidated")
	}
	if PriorityScore(0, 0, 100) != 100 || StatusFor(100) != "critical" {
		t.Fatal("no coverage should score 100/critical")
	}
	if StatusFor(12) != "improving" || StatusFor(25) != "attention" || StatusFor(40) != "critical" {
		t.Fatal("status thresholds")
	}
	// sewage gap weighs more than the same water gap
	if PriorityScore(100, 50, 0) <= PriorityScore(50, 100, 0) {
		t.Fatal("sewage weight should dominate")
	}
}

func TestMapDemo(t *testing.T) {
	s, err := MapAtlas(DemoNeighborhoods())
	if err != nil || s.Count != 6 || s.WorstPlace != "Lagoa Seca" {
		t.Fatalf("%+v %v", s, err)
	}
	if s.Reports[0].Status != "critical" || s.Reports[len(s.Reports)-1].Name != "Centro Alto" {
		t.Fatal("reports not ranked by priority")
	}
	if s.WaterCoveragePct <= s.SewageCoveragePct || s.SewageGapHomes <= s.WaterGapHomes {
		t.Fatal("sewage should lag water in demo")
	}
	if len(s.Gaps) == 0 {
		t.Fatal("demo should have gaps")
	}
	for _, g := range s.Gaps {
		if g.Status != "attention" && g.Status != "critical" {
			t.Fatalf("gap with status %s", g.Status)
		}
	}
}

func TestWeightedCoverage(t *testing.T) {
	s, err := MapAtlas([]Neighborhood{
		{"Big", 900, 100, 100, 10, 0},
		{"Small", 100, 0, 0, 50, 80},
	})
	if err != nil {
		t.Fatal(err)
	}
	if s.WaterCoveragePct != 90 || s.SewageCoveragePct != 90 || s.MeanLossPct != 14 {
		t.Fatalf("weighted: %+v", s)
	}
	if s.WaterGapHomes != 100 || s.SewageGapHomes != 100 || s.TotalHouseholds != 1000 {
		t.Fatalf("gaps: %+v", s)
	}
}

func TestMapErrors(t *testing.T) {
	if _, err := MapAtlas(nil); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := MapAtlas([]Neighborhood{{"", 10, 50, 50, 10, 0}}); err == nil {
		t.Fatal("nameless should fail")
	}
	if _, err := MapAtlas([]Neighborhood{{"X", 0, 50, 50, 10, 0}}); err == nil {
		t.Fatal("zero households should fail")
	}
	if _, err := MapAtlas([]Neighborhood{{"X", 10, 101, 50, 10, 0}}); err == nil {
		t.Fatal("coverage >100 should fail")
	}
	if _, err := MapAtlas([]Neighborhood{{"X", 10, 50, 50, -1, 0}}); err == nil {
		t.Fatal("negative loss should fail")
	}
	if _, err := MapAtlas([]Neighborhood{{"X", 10, 50, 50, 10, 0}, {"x", 10, 50, 50, 10, 0}}); err == nil {
		t.Fatal("duplicate should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoNeighborhoods()), ChartSVG(DemoNeighborhoods())
	if a != b || !strings.Contains(a, "Lagoa Seca") || !strings.Contains(a, "#35d3f4") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1092-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, `||"en"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as "key:\""
	keys := []string{"title", "subtitle", "map", "metric_priority", "metric_water", "metric_sewage", "metric_loss",
		"indicators", "places", "watercov", "sewagecov", "meanloss", "gaplist", "water", "sewage", "loss",
		"priority", "homes_without_water", "homes_without_sewage", "worst", "try", "tryhint", "mapbtn",
		"limits", "consolidated", "improving", "attention", "critical", "ok", "err", "legend",
		"selected", "households", "septic"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "10920"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
