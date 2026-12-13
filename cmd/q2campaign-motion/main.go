// q2campaign-motion compares a one-command forecast with the next observed
// player position. No game state, model parameters or input traces are changed.
package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"q2coopbot/internal/quake"
)

type observation struct {
	quake.Snapshot
	Spawn       int            `json:"spawncount"`
	Command     *quake.UserCmd `json:"sent_command"`
	Arbitration struct {
		Source string `json:"move_source"`
	} `json:"arbitration"`
	Compact       json.RawMessage `json:"campaign_control"`
	CompactSolids bool            `json:"compact_solids"`
}
type worst struct {
	Map       string     `json:"map"`
	Spawn     int        `json:"spawncount"`
	Frame     int        `json:"frame"`
	Move      string     `json:"move_source"`
	From      quake.Vec3 `json:"from"`
	Estimated quake.Vec3 `json:"predicted"`
	To        quake.Vec3 `json:"observed"`
}
type bucket struct {
	N         int     `json:"pairs"`
	WithinOne int     `json:"within_one_unit"`
	P50       float64 `json:"median_error"`
	P95       float64 `json:"p95_error"`
	Mean      float64 `json:"mean_error"`
	Fixed     float64 `json:"fixed_mover_mean_error"`
	Baseline  float64 `json:"constant_velocity_mean_error"`
	Max       float64 `json:"max_error"`
	Worst     *worst  `json:"worst_pair,omitempty"`
	errors    []float64
}
type report struct {
	OpenLoop      *rolloutReport     `json:"open_loop,omitempty"`
	Version       int                `json:"version"`
	Rows          int                `json:"observations"`
	Compact       int                `json:"compact_observations"`
	MissingSolids int                `json:"legacy_compact_without_collision_bodies"`
	Warning       string             `json:"warning,omitempty"`
	Pairs         int                `json:"evaluated_pairs"`
	Skipped       map[string]int     `json:"skipped"`
	Groups        map[string]*bucket `json:"groups"`
}

func (b *bucket) add(a, c *observation, f quake.PlayerForecast) {
	b.addInterval(a, c, f, float64(a.Command.Msec)/1000)
}
func (b *bucket) addInterval(a, c *observation, f quake.PlayerForecast, seconds float64) {
	err := quake.Distance(f.Position, c.Self)
	b.N++
	b.errors = append(b.errors, err)
	b.Mean += err
	b.Fixed += quake.Distance(f.FixedPosition, c.Self)
	coasting := a.Self
	for axis := range coasting {
		coasting[axis] += a.SelfVelocity[axis] * seconds
	}
	b.Baseline += quake.Distance(coasting, c.Self)
	if err <= 1 {
		b.WithinOne++
	}
	if err > b.Max {
		b.Max = err
		b.Worst = &worst{a.Map, a.Spawn, a.Frame, a.Arbitration.Source, a.Self, f.Position, c.Self}
	}
}
func (b *bucket) finish() {
	if b.N == 0 {
		return
	}
	n := float64(b.N)
	sort.Float64s(b.errors)
	b.P50 = (b.errors[(b.N-1)/2] + b.errors[b.N/2]) / 2
	b.P95 = b.errors[int(math.Ceil(n*.95))-1]
	b.Mean /= n
	b.Fixed /= n
	b.Baseline /= n
	b.errors = nil
}

type mapLoader func(string) (*quake.MapInfo, error)

func measure(src io.Reader, load mapLoader, byMap bool) (report, error) {
	return measureWithRollout(src, load, byMap, false)
}
func measureWithRollout(src io.Reader, load mapLoader, byMap, rollout bool) (report, error) {
	var previous, current *observation
	var g *quake.MapInfo
	var name string
	out := report{Version: 1, Groups: map[string]*bucket{}, Skipped: map[string]int{}}
	if rollout {
		out.OpenLoop = newRolloutReport()
	}
	rd := bufio.NewScanner(src)
	rd.Buffer(make([]byte, 64*1024), 32<<20)
	for rd.Scan() {
		next := new(observation)
		if e := json.Unmarshal(rd.Bytes(), next); e != nil {
			return out, fmt.Errorf("row %d: %w", out.Rows+1, e)
		}
		out.Rows++
		if next.Map == "" || next.Frame < 0 || strings.ContainsAny(next.Map, "/\\.") {
			return out, fmt.Errorf("invalid map/frame at row %d", out.Rows)
		}
		if next.CompactSolids || len(next.Compact) > 0 {
			out.Compact++
			if !next.CompactSolids {
				out.MissingSolids++
				out.Warning = "Legacy compact observations omit solid entities. Forecast errors may reflect missing collisions."
			}
		}
		if current == nil {
			current = next
			continue
		}
		reason := ""
		switch {
		case current.Map != next.Map || current.Spawn != next.Spawn:
			reason = "new_spawn"
		case next.Frame == current.Frame:
			reason = "duplicate"
		case next.Frame != current.Frame+1:
			reason = "non_adjacent"
		case current.Command == nil:
			reason = "missing_command"
		case current.Health <= 0 || next.Health <= 0 || next.PMType != 0:
			reason = "inactive"
		case current.Health != next.Health || current.Armor != next.Armor:
			reason = "health_or_armor_changed"
		}
		if reason == "" {
			if name != current.Map {
				var err error
				g, err = load(current.Map)
				if err != nil {
					return out, err
				}
				name = current.Map
			}
			var prev *quake.Snapshot
			if previous != nil && previous.Spawn == current.Spawn && previous.Map == current.Map {
				prev = &previous.Snapshot
			}
			f, skip := g.ForecastPlayerMove(prev, current.Snapshot, *current.Command)
			reason = skip
			if skip == "" {
				kind := f.Kind
				if byMap {
					kind = current.Map + "/" + kind
				}
				if out.Groups[kind] == nil {
					out.Groups[kind] = new(bucket)
				}
				out.Groups[kind].add(current, next, f)
				out.Pairs++
			}
		}
		if reason != "" {
			out.Skipped[reason]++
		}
		if out.OpenLoop != nil {
			out.OpenLoop.observe(g, current, next, reason)
		}
		if reason == "duplicate" {
			current = next
			continue
		}
		previous, current = current, next
	}
	if err := rd.Err(); err != nil {
		return out, err
	}
	if out.Rows < 2 {
		return out, fmt.Errorf("need at least two observations")
	}
	for _, b := range out.Groups {
		b.finish()
	}
	if out.OpenLoop != nil {
		out.OpenLoop.finish()
	}
	return out, nil
}
func run(file, root string, byMap, rollout bool, dst io.Writer) error {
	var src io.Reader = os.Stdin
	if file != "-" {
		f, e := os.Open(file)
		if e != nil {
			return e
		}
		defer f.Close()
		src = f
		if strings.HasSuffix(file, ".gz") {
			z, e := gzip.NewReader(f)
			if e != nil {
				return e
			}
			defer z.Close()
			src = z
		}
	}
	r, e := measureWithRollout(src, func(name string) (*quake.MapInfo, error) { m, e := quake.LoadMap(root, name); return &m, e }, byMap, rollout)
	if e != nil {
		return e
	}
	enc := json.NewEncoder(dst)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}
func main() {
	file := flag.String("trace", "-", "campaign JSONL or JSONL.gz, '-' for stdin")
	root := flag.String("root", filepath.FromSlash("workspace/runtime/q2go/baseq2"), "local baseq2 directory")
	byMap := flag.Bool("by-map", false, "separate results for each map")
	rollout := flag.Bool("open-loop", false, "score 1, 2, 4 and 8 commands on the same initial conditions with the world held fixed")
	flag.Parse()
	if err := run(*file, *root, *byMap, *rollout, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
