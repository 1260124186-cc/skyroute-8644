package domain

import "time"

type PlanRequest struct {
	NightStart time.Time `json:"night_start"`
	NightEnd   time.Time `json:"night_end"`
	Windows    []Window  `json:"windows"`
}
type Plan struct {
	NightStart time.Time `json:"night_start"`
	NightEnd   time.Time `json:"night_end"`
	Windows    []Window  `json:"windows"`
	Rejected   []string  `json:"rejected,omitempty"`
}
type Summary struct {
	Sites          int      `json:"sites"`
	Observations   int      `json:"observations"`
	PlannedWindows int      `json:"planned_windows"`
	Targets        []string `json:"targets"`
}
