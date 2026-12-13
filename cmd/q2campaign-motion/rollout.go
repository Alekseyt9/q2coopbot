package main

import "q2coopbot/internal/quake"

// Score disjoint windows using only the initial snapshot and eight issued
// commands. The intermediate observations serve as labels and eligibility
// checks. Every horizon is scored on the same set of complete windows.
type rolloutReport struct {
	Windows  int             `json:"complete_windows"`
	Excluded map[string]int  `json:"excluded_windows"`
	Horizons map[int]*bucket `json:"by_command_count"`
	start    *observation
	state    quake.Snapshot
	history  [8]quake.Vec3
	actual   [8]*observation
	seconds  [8]float64
	count    int
}

func newRolloutReport() *rolloutReport {
	return &rolloutReport{Horizons: map[int]*bucket{1: {}, 2: {}, 4: {}, 8: {}}, Excluded: map[string]int{}}
}
func (r *rolloutReport) observe(g *quake.MapInfo, a, b *observation, reason string) {
	if reason == "" && a.DeltaAngles != b.DeltaAngles {
		reason = "changed_angles"
	}
	if reason == "" && (!a.PMStateKnown || !b.PMStateKnown || (b.PMFlags&56 != 0 && b.PMTime > 0)) {
		reason = "timed_or_unknown"
	}
	if reason != "" {
		if r.count > 0 {
			r.Excluded[reason]++
		}
		r.count = 0
		return
	}
	k := r.count
	if k == 0 {
		r.start = a
		r.state = a.Snapshot
	}
	next, err := g.ForecastPlayerStep(r.state, *a.Command)
	if err != "" {
		r.Excluded[err]++
		r.count = 0
		return
	}
	r.state = next
	r.history[k] = next.Self
	r.actual[k] = b
	r.seconds[k] = float64(a.Command.Msec) / 1000
	if k > 0 {
		r.seconds[k] += r.seconds[k-1]
	}
	r.count++
	if r.count == len(r.history) {
		for h, bucket := range r.Horizons {
			pos := r.history[h-1]
			bucket.addInterval(r.start, r.actual[h-1], quake.PlayerForecast{Position: pos, FixedPosition: pos}, r.seconds[h-1])
		}
		r.Windows++
		r.count = 0
	}
}
func (r *rolloutReport) finish() {
	if r.count > 0 {
		r.Excluded["short_tail"]++
	}
	for _, b := range r.Horizons {
		b.finish()
	}
}
