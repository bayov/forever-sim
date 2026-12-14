package tankscore

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// ThreatNeedTable is threat_need.json: the distribution D of what the hungriest DPS members need of
// a tank's threat, in SafeDPS terms, pooled over their fights (tools/threatneed writes it).
type ThreatNeedTable struct {
	// The DPS Report's requests (tools/dps_report/req), the encounters and fights each ran on, and
	// the second their need starts from (core.ThreatNeedFrom).
	Presets    []string `json:"presets"`
	Encounters []string `json:"encounters"`
	Fights     int      `json:"fightsEach"`
	From       float64  `json:"fromSeconds"`
	// D's percentiles 0 to 100: D is linear between them, 1% of the fights in each step.
	Quantiles []float64 `json:"quantiles"`
}

//go:embed threat_need.json
var threatNeedJSON []byte

// ThreatCurve is f(x) = E[min(x, D)]: the threat a SafeDPS of x counts for, the share of the
// hungriest DPS members' need it meets on average (the user's ruling, 2026-12-14, in place of
// diminishing returns). Its slope is P(D > x): 1 below every need, 0 past every one, so f is
// bounded by E[D].
type ThreatCurve struct {
	Table ThreatNeedTable
}

// ThreatNeeds is the curve of threat_need.json, the one source of D (bench_races.py reads the file).
var ThreatNeeds = func() *ThreatCurve {
	c := &ThreatCurve{}
	if err := json.Unmarshal(threatNeedJSON, &c.Table); err != nil {
		panic(fmt.Sprintf("threat_need.json: %v", err))
	}
	if q := c.Table.Quantiles; len(q) < 2 {
		panic("threat_need.json: fewer than 2 quantiles")
	}
	return c
}()

// Value is f(x) = E[min(x, D)], D linear between its percentiles.
func (c *ThreatCurve) Value(x float64) float64 {
	q := c.Table.Quantiles
	step := 1 / float64(len(q)-1)
	sum := 0.0
	for i := 0; i+1 < len(q); i++ {
		a, b := q[i], q[i+1]
		switch {
		case x <= a:
			sum += x
		case x >= b:
			sum += (a + b) / 2
		default:
			// E[min(x, U)] for U uniform on [a, b].
			sum += ((x*x-a*a)/2 + x*(b-x)) / (b - a)
		}
	}
	return sum * step
}

// Slope is f'(x) = P(D > x).
func (c *ThreatCurve) Slope(x float64) float64 {
	q := c.Table.Quantiles
	step := 1 / float64(len(q)-1)
	sum := 0.0
	for i := 0; i+1 < len(q); i++ {
		a, b := q[i], q[i+1]
		switch {
		case x < a:
			sum++
		case x < b:
			sum += (b - x) / (b - a)
		}
	}
	return sum * step
}

// Mean is E[D], the most f can count.
func (c *ThreatCurve) Mean() float64 {
	q := c.Table.Quantiles
	return c.Value(q[len(q)-1])
}
