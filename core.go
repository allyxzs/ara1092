package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Neighborhood is one mapped place in the sanitation atlas. Percentages are
// shares of households (0–100); LossPct is distribution water loss.
type Neighborhood struct {
	Name       string  `json:"name"`
	Households int     `json:"households"`
	WaterPct   float64 `json:"water_coverage_pct"`
	SewagePct  float64 `json:"sewage_coverage_pct"`
	LossPct    float64 `json:"loss_pct"`
	SepticPct  float64 `json:"septic_tank_pct"`
}

type PlaceReport struct {
	Name           string  `json:"name"`
	Households     int     `json:"households"`
	WaterPct       float64 `json:"water_coverage_pct"`
	SewagePct      float64 `json:"sewage_coverage_pct"`
	LossPct        float64 `json:"loss_pct"`
	SepticPct      float64 `json:"septic_tank_pct"`
	WaterGapHomes  int     `json:"water_gap_households"`
	SewageGapHomes int     `json:"sewage_gap_households"`
	PriorityScore  float64 `json:"priority_score"`
	Status         string  `json:"status"` // consolidated|improving|attention|critical
}

type Summary struct {
	Agent             string        `json:"agent"`
	Date              string        `json:"date"`
	Count             int           `json:"count"`
	TotalHouseholds   int           `json:"total_households"`
	WaterCoveragePct  float64       `json:"water_coverage_pct"`
	SewageCoveragePct float64       `json:"sewage_coverage_pct"`
	MeanLossPct       float64       `json:"mean_loss_pct"`
	WaterGapHomes     int           `json:"water_gap_households"`
	SewageGapHomes    int           `json:"sewage_gap_households"`
	WorstPlace        string        `json:"worst_place"`
	Gaps              []PlaceReport `json:"gaps"`
	Reports           []PlaceReport `json:"reports"`
}

// PriorityScore weights the sewage gap most, then water gap, then losses.
// Range 0 (full coverage, no loss) to 100 (no coverage, total loss).
func PriorityScore(water, sewage, loss float64) float64 {
	return round2(0.45*(100-sewage) + 0.35*(100-water) + 0.20*loss)
}

func StatusFor(score float64) string {
	switch {
	case score >= 40:
		return "critical"
	case score >= 25:
		return "attention"
	case score >= 12:
		return "improving"
	default:
		return "consolidated"
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func gapHomes(households int, coveragePct float64) int {
	return int(math.Round(float64(households) * (100 - coveragePct) / 100))
}

// MapAtlas validates neighborhoods and builds the weighted atlas summary,
// ranking places by priority score (largest sanitation gap first).
func MapAtlas(places []Neighborhood) (Summary, error) {
	if len(places) == 0 {
		return Summary{}, fmt.Errorf("no neighborhoods")
	}
	s := Summary{Agent: "ara1092", Date: "2026-12-17", Count: len(places), Gaps: []PlaceReport{}}
	seen := map[string]bool{}
	var waterW, sewageW, lossW float64
	for _, p := range places {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			return Summary{}, fmt.Errorf("neighborhood without name")
		}
		if seen[strings.ToLower(name)] {
			return Summary{}, fmt.Errorf("duplicate neighborhood %s", name)
		}
		seen[strings.ToLower(name)] = true
		if p.Households <= 0 {
			return Summary{}, fmt.Errorf("households must be positive in %s", name)
		}
		for label, v := range map[string]float64{
			"water_coverage_pct": p.WaterPct, "sewage_coverage_pct": p.SewagePct,
			"loss_pct": p.LossPct, "septic_tank_pct": p.SepticPct,
		} {
			if v < 0 || v > 100 || math.IsNaN(v) {
				return Summary{}, fmt.Errorf("%s out of range 0-100 in %s", label, name)
			}
		}
		score := PriorityScore(p.WaterPct, p.SewagePct, p.LossPct)
		rep := PlaceReport{
			Name: name, Households: p.Households, WaterPct: p.WaterPct,
			SewagePct: p.SewagePct, LossPct: p.LossPct, SepticPct: p.SepticPct,
			WaterGapHomes:  gapHomes(p.Households, p.WaterPct),
			SewageGapHomes: gapHomes(p.Households, p.SewagePct),
			PriorityScore:  score, Status: StatusFor(score),
		}
		s.Reports = append(s.Reports, rep)
		if rep.Status == "attention" || rep.Status == "critical" {
			s.Gaps = append(s.Gaps, rep)
		}
		s.TotalHouseholds += p.Households
		s.WaterGapHomes += rep.WaterGapHomes
		s.SewageGapHomes += rep.SewageGapHomes
		waterW += float64(p.Households) * p.WaterPct
		sewageW += float64(p.Households) * p.SewagePct
		lossW += float64(p.Households) * p.LossPct
	}
	total := float64(s.TotalHouseholds)
	s.WaterCoveragePct = round2(waterW / total)
	s.SewageCoveragePct = round2(sewageW / total)
	s.MeanLossPct = round2(lossW / total)
	sort.SliceStable(s.Reports, func(i, j int) bool {
		if s.Reports[i].PriorityScore != s.Reports[j].PriorityScore {
			return s.Reports[i].PriorityScore > s.Reports[j].PriorityScore
		}
		return s.Reports[i].Name < s.Reports[j].Name
	})
	sort.SliceStable(s.Gaps, func(i, j int) bool {
		return s.Gaps[i].PriorityScore > s.Gaps[j].PriorityScore
	})
	s.WorstPlace = s.Reports[0].Name
	return s, nil
}

// DemoNeighborhoods is fictional, fixed demo data (reference date 2026-12-17).
func DemoNeighborhoods() []Neighborhood {
	return []Neighborhood{
		{"Centro Alto", 4200, 98, 94, 12, 2},
		{"Vila Ribeira", 3100, 86, 58, 31, 24},
		{"Jardim Norte", 2650, 92, 77, 22, 11},
		{"Porto Velho", 1980, 74, 41, 38, 33},
		{"Serra Clara", 1540, 88, 66, 27, 19},
		{"Lagoa Seca", 1120, 63, 29, 44, 41},
	}
}
