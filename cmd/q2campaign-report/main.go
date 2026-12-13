// q2campaign-report joins the local client trace and native damage log of
// one isolated campaign. It never credits a prepared start as a full run.
package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"q2coopbot/internal/bot"
	"q2coopbot/internal/learningenv"
	"q2coopbot/internal/quake"
)

type control struct {
	Selection struct {
		Owner         string `json:"owner"`
		Fallback      string `json:"fallback"`
		Interventions []struct {
			Component string `json:"component"`
		} `json:"interventions"`
	} `json:"selection"`
	Changed bool `json:"command_changed"`
}

type row struct {
	Map       string                `json:"map"`
	Spawn     int                   `json:"spawncount"`
	Frame     int                   `json:"frame"`
	Episode   int                   `json:"episode_frame"`
	Entity    int                   `json:"self_entity"`
	HP        int                   `json:"health"`
	Armor     int                   `json:"armor"`
	Weapon    string                `json:"weapon"`
	Known     bool                  `json:"inventory_known"`
	Self      quake.Vec3            `json:"self"`
	Goal      string                `json:"goal"`
	Inventory []quake.InventoryItem `json:"inventory"`
	Movers    []quake.Mover         `json:"movers"`
	Nav       string                `json:"navigation"`
	Elevator  string                `json:"elevator"`
	Campaign  *struct {
		Index int    `json:"route_index"`
		State string `json:"state"`
	} `json:"campaign"`
	Arbitration struct {
		Source string `json:"move_source"`
		Aim    string `json:"aim_source"`
		Limit  string `json:"move_limit_reason"`
		Reason string `json:"limit_reason"`
	} `json:"arbitration"`
	Command *quake.UserCmd `json:"sent_command"`
	Full    *control       `json:"combat_policy"`
	Compact *control       `json:"campaign_control"`
	Stall   *struct {
		Kind      string `json:"kind"`
		Threshold int    `json:"threshold_frames"`
		Reason    string `json:"move_limit_reason"`
	} `json:"campaign_stall"`
}

type sample struct {
	Frame      int           `json:"frame"`
	Health     int           `json:"health"`
	Self       quake.Vec3    `json:"self"`
	Goal       string        `json:"goal"`
	Move       string        `json:"move_source"`
	Aim        string        `json:"aim_source"`
	Limit      string        `json:"limit,omitempty"`
	Owner      string        `json:"owner"`
	Fallback   string        `json:"fallback,omitempty"`
	Changed    bool          `json:"command_changed"`
	Intervened bool          `json:"movement_intervention"`
	Command    quake.UserCmd `json:"sent_command"`
}

func (r row) decision() sample {
	a := r.Arbitration
	c := r.Compact
	if c == nil {
		c = r.Full
	}
	s := sample{Frame: r.Frame, Health: r.HP, Self: r.Self, Goal: r.Goal, Move: a.Source, Aim: a.Aim, Limit: a.Limit, Owner: "unknown", Command: *r.Command}
	if s.Limit == "" {
		s.Limit = a.Reason
	}
	if c != nil {
		if c.Selection.Owner != "" {
			s.Owner = c.Selection.Owner
		}
		s.Fallback, s.Changed = c.Selection.Fallback, c.Changed
		for _, v := range c.Selection.Interventions {
			if v.Component == "movement" {
				s.Intervened = true
			}
		}
	}
	return s
}

type fatality struct {
	Frame   int                      `json:"observed_frame"`
	Self    quake.Vec3               `json:"self"`
	Cause   string                   `json:"cause"`
	Event   *learningenv.DamageEvent `json:"event,omitempty"`
	History []sample                 `json:"preceding_commands,omitempty"`
}

type visit struct {
	Pumps                    *bot.PumpEvidence         `json:"observed_pump_controls,omitempty"`
	WeaponKills              int                       `json:"weapon_kills"`
	Telefrags                int                       `json:"telefrags"`
	OtherKills               int                       `json:"other_credited_kills"`
	BossFinishes             []learningenv.DamageEvent `json:"boss_finishes,omitempty"`
	Items                    map[string]*objectiveItem `json:"objective_items,omitempty"`
	ArenaBossDefeated        bool                      `json:"arena_boss_defeated,omitempty"`
	FirstKnownInventoryFrame int                       `json:"first_known_inventory_frame,omitempty"`
	KnownInventory           []quake.InventoryItem     `json:"first_known_inventory,omitempty"`
	CommanderHead            bool                      `json:"observed_commander_head,omitempty"`
	RedKey                   bool                      `json:"observed_red_key,omitempty"`
	PyramidKey               bool                      `json:"observed_pyramid_key,omitempty"`
	YellowSwitch             bool                      `json:"observed_yellow_switch,omitempty"`
	Objective                string                    `json:"checked_objective,omitempty"`
	ObjectiveConfirmed       bool                      `json:"objective_confirmed,omitempty"`
	RepeatedFrames           int                       `json:"repeated_frames,omitempty"`
	Map                      string                    `json:"map"`
	Spawn                    int                       `json:"spawncount"`
	RouteIndex               int                       `json:"route_index"`
	Confirmed                bool                      `json:"route_index_verified"`
	Actor                    int                       `json:"actor"`
	First                    int                       `json:"first_frame"`
	Start                    quake.Vec3                `json:"start_position"`
	InitialHealth            int                       `json:"start_health"`
	InitialArmor             int                       `json:"start_armor"`
	InitialWeapon            string                    `json:"start_weapon"`
	InventoryKnown           bool                      `json:"start_inventory_known"`
	InitialInventory         []quake.InventoryItem     `json:"start_inventory,omitempty"`
	Last                     int                       `json:"last_frame"`
	Observations             int                       `json:"observations"`
	Gaps                     int                       `json:"frame_gaps"`
	MaxCubes                 int                       `json:"max_power_cubes"`
	Kills                    int                       `json:"monster_kills"`
	Damage                   int                       `json:"damage_received"`
	DamageBy                 map[string]int            `json:"damage_by_attacker"`
	Deaths                   []fatality                `json:"deaths"`
	UnknownDeaths            int                       `json:"unknown_deaths"`
	UnmatchedFatalEvents     int                       `json:"unmatched_fatal_events"`
	Policy                   int                       `json:"provider_commands"`
	Changed                  int                       `json:"changed_commands"`
	Interventions            int                       `json:"movement_interventions"`
	Sources                  map[string]int            `json:"movement_sources"`
	States                   map[string]int            `json:"states"`
	Stalls                   map[string]int            `json:"stall_thresholds"`
	LastState                string                    `json:"last_state"`
	LastNav                  string                    `json:"last_nav"`
	LastCommand              sample                    `json:"last_command"`
	history                  []sample
	events                   []learningenv.DamageEvent
	invalidIndex             bool
}

type report struct {
	PreStartDamageEvents int      `json:"pre_start_damage_events,omitempty"`
	ServerFrames         int      `json:"server_intervals"`
	ObjectiveWarnings    []string `json:"objective_warnings,omitempty"`
	Version              int      `json:"version"`
	Telemetry            bool     `json:"damage_telemetry_valid"`
	Warning              string   `json:"damage_warning,omitempty"`
	Matched              int      `json:"verified_visits"`
	Deaths               int      `json:"deaths"`
	Unknown              int      `json:"unknown_deaths"`
	Mismatch             string   `json:"route_mismatch,omitempty"`
	Victory              bool     `json:"boss2_victory_screen"`
	Visits               []*visit `json:"visits"`
	LastEpisode          int      `json:"last_episode_frame"`
}

func (v *visit) add(r row) error {
	if v.Actor != r.Entity || r.Frame < v.Last {
		return fmt.Errorf("actor changed or frame decreased at %s/%d", r.Map, r.Frame)
	}
	if r.Campaign != nil {
		d := r.Campaign
		if d.State == "unexpected_map_change" || d.State == "invalid_campaign_progress" {
			v.invalidIndex = true
		}
		if d.Index == v.RouteIndex && d.State != "" && !v.invalidIndex {
			v.Confirmed = true
		}
		if v.invalidIndex {
			v.Confirmed = false
		}
		v.LastState = d.State
		v.States[d.State]++
	}
	if r.Stall != nil {
		k := fmt.Sprintf("%s/%s/%d", r.Stall.Kind, r.Stall.Reason, r.Stall.Threshold)
		v.Stalls[k]++
	}
	v.observeObjectiveItems(r)
	switch v.Map {
	case "waste1", "waste2", "waste3", "cool1":
		if v.Pumps == nil {
			v.Pumps = &bot.PumpEvidence{}
		}
		v.Pumps.Observe(r.Map, r.Movers)
	}
	if r.Known {
		if v.FirstKnownInventoryFrame == 0 {
			v.FirstKnownInventoryFrame = r.Frame
			v.KnownInventory = append([]quake.InventoryItem(nil), r.Inventory...)
		}
		for _, it := range r.Inventory {
			switch it.Name {
			case "Power Cube":
				v.MaxCubes = max(v.MaxCubes, int(it.Count))
			case "Commander's Head":
				v.CommanderHead = v.CommanderHead || it.Count > 0
			case "Red Key":
				v.RedKey = v.RedKey || it.Count > 0
			case "Pyramid Key":
				v.PyramidKey = v.PyramidKey || it.Count > 0
			}
		}
	}
	if v.Map == "jail2" && !v.YellowSwitch {
		for _, m := range r.Movers {
			if m.Model == 73 && m.SolidKnown && m.Frame == 1 && m.Origin == (quake.Vec3{0, -10, 0}) {
				v.YellowSwitch = true
			}
		}
	}
	s := r.decision()
	if s.Owner == "provider" {
		v.Policy++
	}
	if s.Changed {
		v.Changed++
	}
	if s.Intervened {
		v.Interventions++
	}
	v.Sources[s.Move]++
	for len(v.history) > 0 && r.Frame-v.history[0].Frame > 20 {
		v.history = v.history[1:]
	}
	if v.Observations > 0 {
		if r.Frame == v.Last {
			v.RepeatedFrames++
		}
		v.Gaps += max(0, r.Frame-v.Last-1)
		if r.HP <= 0 && v.LastCommand.Health > 0 {
			death := fatality{Frame: r.Frame, Self: r.Self, Cause: "unknown", History: append([]sample(nil), v.history...)}
			// Only a unique fatal player event in (previous, current] confirms
			// the cause. Never ascribe a delayed effect to the last command.
			for i := range v.events {
				e := &v.events[i]
				if e.Target != r.Entity || e.TargetClass != "player" || e.Frame <= v.Last || e.Frame > r.Frame || e.HealthBefore <= 0 || e.HealthAfter > 0 {
					continue
				}
				if death.Event != nil {
					death.Event = nil
					break
				}
				death.Event = e
			}
			if e := death.Event; e != nil {
				switch {
				case e.Attacker == r.Entity:
					death.Cause = "self"
				case strings.HasPrefix(e.AttackerClass, "monster_"):
					death.Cause = e.AttackerClass
				case e.AttackerClass == "worldspawn":
					death.Cause = "world"
				case e.AttackerClass != "" && e.AttackerClass != "unknown":
					death.Cause = e.AttackerClass
				}
				v.UnmatchedFatalEvents--
			}
			if death.Cause == "unknown" {
				v.UnknownDeaths++
			}
			v.Deaths = append(v.Deaths, death)
			v.history = nil
		}
	}
	if r.HP > 0 {
		for len(v.history) > 0 && (r.Frame-v.history[0].Frame >= 20 || len(v.history) >= 20) {
			v.history = v.history[1:]
		}
		v.history = append(v.history, s)
	}
	v.Last, v.LastCommand, v.LastNav = r.Frame, s, r.Nav
	v.Observations++
	return nil
}

func newVisit(r row, index int, events []learningenv.DamageEvent) *visit {
	v := &visit{Map: r.Map, Spawn: r.Spawn, Actor: r.Entity, First: r.Frame, RouteIndex: index, Sources: map[string]int{}, States: map[string]int{}, DamageBy: map[string]int{}, Stalls: map[string]int{}, Deaths: []fatality{}}
	v.Start, v.InitialHealth, v.InitialArmor, v.InitialWeapon = r.Self, r.HP, r.Armor, r.Weapon
	v.InventoryKnown, v.InitialInventory = r.Known, r.Inventory
	for _, e := range events {
		if e.Map != r.Map || e.Spawncount != r.Spawn {
			continue
		}
		if e.Target == r.Entity && e.TargetClass == "player" && e.HealthBefore > 0 {
			v.Damage += e.Take
			v.DamageBy[e.AttackerClass] += e.Take
			if e.HealthAfter <= 0 {
				v.events = append(v.events, e)
				v.UnmatchedFatalEvents++
			}
		}
		if e.Attacker == r.Entity && strings.HasPrefix(e.TargetClass, "monster_") && e.HealthBefore > 0 && e.HealthAfter <= 0 {
			v.Kills++
			// Preserve all server credit and distinguish native MOD_TELEFRAG
			// and scripted effects (e.g. arena demolition) from attacks.
			switch {
			case e.Mod == 21:
				v.Telefrags++
			case e.Mod >= 1 && e.Mod <= 16 || e.Mod == 24:
				v.WeaponKills++
			default:
				v.OtherKills++
			}
		}
		if e.HealthBefore > 0 && e.HealthAfter <= 0 {
			switch e.TargetClass {
			case "monster_boss2", "monster_jorg", "monster_makron", "monster_supertank":
				v.BossFinishes = append(v.BossFinishes, e)
			}
		}
		if r.Map == "biggun" && e.TargetClass == "monster_boss2" && e.HealthBefore > 0 && e.HealthAfter <= 0 {
			v.ArenaBossDefeated = true
		}
	}
	return v
}

func analyze(in io.Reader, route []string, events []learningenv.DamageEvent) (report, error) {
	out := report{Version: 1}
	scan := bufio.NewScanner(in)
	scan.Buffer(make([]byte, 128*1024), 32<<20)
	var current *visit
	for scan.Scan() {
		var r row
		if err := json.Unmarshal(scan.Bytes(), &r); err != nil {
			return out, err
		}
		if r.Map == "" || r.Frame < 1 || r.Entity <= 0 || r.Command == nil {
			return out, fmt.Errorf("incomplete campaign observation after %d", out.LastEpisode)
		}
		if current == nil || current.Map != r.Map || current.Spawn != r.Spawn {
			current = newVisit(r, len(out.Visits), events)
			out.Visits = append(out.Visits, current)
		}
		if err := current.add(r); err != nil {
			return out, err
		}
		out.LastEpisode = r.Episode
	}
	if err := scan.Err(); err != nil {
		return out, err
	}
	if len(out.Visits) == 0 {
		return out, fmt.Errorf("empty trace")
	}
	if len(route) == 0 && out.Visits[0].Map == "boss2" {
		route = []string{"boss2"} // one-map boss evaluation
	}
	seen := map[int]bool{}
	for i, v := range out.Visits {
		out.ServerFrames += v.Last - v.First
		out.Deaths += len(v.Deaths)
		out.Unknown += v.UnknownDeaths
		if out.Mismatch != "" {
			continue
		}
		if seen[v.Spawn] {
			out.Mismatch = fmt.Sprintf("visit %d reused spawncount %d", i, v.Spawn)
			continue
		}
		seen[v.Spawn] = true
		if i >= len(route) || v.Map != route[i] || !v.Confirmed {
			out.Mismatch = fmt.Sprintf("visit %d observed %s (index confirmed=%t)", i, v.Map, v.Confirmed)
			continue
		}
		out.Matched++
	}
	// A genuine transition does not establish that the preceding puzzle
	// was completed. Preserve the observed chain but flag early returns.
	for i := 0; i+1 < out.Matched; i++ {
		v, next := out.Visits[i], out.Visits[i+1]
		switch {
		case v.Map == "cool1" && next.Map == "power2":
			v.Objective = "drain_reactor_coolant"
			v.ObjectiveConfirmed = v.Pumps != nil && v.Pumps.CoolingValve && v.Pumps.CoolingPanel
		case v.Map == "waste2" && next.Map == "waste3":
			v.Objective = "pump_one"
			v.ObjectiveConfirmed = v.Pumps != nil && v.Pumps.Station
		case v.Map == "waste3" && next.Map == "waste1":
			v.Objective = "pump_two_and_gate"
			v.ObjectiveConfirmed = v.Pumps != nil && v.Pumps.Station && v.Pumps.BlueGate
		case v.Map == "jail3" && next.Map == "jail2" && i+2 < len(route) && route[i+2] == "jail3":
			v.Objective = "red_key"
			v.ObjectiveConfirmed = v.RedKey || next.RedKey
		case v.Map == "jail2" && next.Map == "jail3" && (i > 0 && out.Visits[i-1].Map == "jail3" || v.States["disable_jail2_yellow_lasers"] > 0 || v.States["unlock_jail2_red_door"] > 0):
			v.Objective = "yellow_laser_switch"
			v.ObjectiveConfirmed = v.YellowSwitch
		case v.Map == "jail5" && next.Map == "jail3":
			v.Objective = "pyramid_key"
			v.ObjectiveConfirmed = v.PyramidKey || next.PyramidKey
		case v.Map == "jail4" && next.Map == "jail3":
			v.Objective = "carry_security_pass"
			v.ObjectiveConfirmed = transferred(v, next, "Security Pass")
		case v.Map == "jail3" && next.Map == "security":
			v.Objective = "use_security_pass"
			v.ObjectiveConfirmed = v.Items["Security Pass"].removed()
		case v.Map == "lab" && next.Map == "hangar1":
			v.Objective = "commander_head"
			v.ObjectiveConfirmed = v.CommanderHead || next.CommanderHead
		case v.Map == "hangar1" && next.Map == "hangar2":
			v.Objective = "use_commander_head"
			v.ObjectiveConfirmed = v.Items["Commander's Head"].removed()
		case v.Map == "biggun" && next.Map == "hangar1":
			v.Objective = "defeat_arena_boss"
			v.ObjectiveConfirmed = v.ArenaBossDefeated
		case v.Map == "strike" && next.Map == "city1":
			v.Objective = "place_airstrike_marker"
			v.ObjectiveConfirmed = v.Items["Airstrike Marker"].removed()
		case v.Map == "city1" && next.Map == "city2":
			v.Objective = "carry_original_spinner"
			v.ObjectiveConfirmed = transferred(v, next, "Data Spinner")
		case v.Map == "city3" && next.Map == "city2":
			v.Objective = "carry_data_cd"
			v.ObjectiveConfirmed = transferred(v, next, "Data CD")
		case v.Map == "city2" && next.Map == "city3" && (i > 0 && out.Visits[i-1].Map == "city3" || i+2 < len(route) && route[i+2] == "boss1"):
			v.Objective = "reprogram_spinner"
			spinner := v.Items["Data Spinner"]
			cd := v.Items["Data CD"]
			v.ObjectiveConfirmed = cd.removed() && spinner.removed() && spinner.Reacquired > max(cd.Removed, spinner.Removed) && transferred(v, next, "Data Spinner")
		case v.Map == "city2" && next.Map == "city3" && i+2 < len(route) && route[i+2] == "city2":
			v.Objective = "retain_original_spinner"
			v.ObjectiveConfirmed = transferred(v, next, "Data Spinner")
		case v.Map == "city3" && next.Map == "boss1":
			v.Objective = "use_programmed_spinner"
			v.ObjectiveConfirmed = v.Items["Data Spinner"].removed()
		case v.Map == "ware1" && next.Map == "bunk1":
			v.Objective = "four_power_cubes"
			v.ObjectiveConfirmed = v.MaxCubes >= 4 || next.MaxCubes >= 4
		case v.Map == "bunk1" && next.Map == "ware2":
			v.Objective = "carry_three_power_cubes"
			v.ObjectiveConfirmed = next.MaxCubes >= 3
		}
		if v.Objective != "" && !v.ObjectiveConfirmed {
			out.ObjectiveWarnings = append(out.ObjectiveWarnings, fmt.Sprintf("visit %d %s -> %s: %s unconfirmed", i, v.Map, next.Map, v.Objective))
		}
	}
	return out, nil
}

var victory = regexp.MustCompile(`(?m)(?:^|[ \t])campaign_victory map=boss2 cinematic=end\.cin screen=victory\.pcx spawncount=(-?[0-9]+)\r?$`)

func verifiedVictory(stderr []byte, last *visit) bool {
	if last.Map != "boss2" {
		return false
	}
	for _, m := range victory.FindAllSubmatch(stderr, -1) {
		generation, err := strconv.Atoi(string(m[1]))
		if err == nil && generation == last.Spawn {
			return true
		}
	}
	return false
}

func run(dir string, dst io.Writer) error {
	var cfg struct {
		Run struct {
			Route []string `json:"campaign_route"`
		} `json:"run"`
	}
	config, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return err
	}
	if err = json.Unmarshal(config, &cfg); err != nil {
		return err
	}
	log, err := os.Open(filepath.Join(dir, "server.log"))
	if err != nil {
		return err
	}
	events, preStart, diagnostic := learningenv.ReadCampaignDamageEvents(log)
	_ = log.Close()
	f, err := os.Open(filepath.Join(dir, "bot.jsonl.gz"))
	if err != nil {
		return err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer z.Close()
	r, err := analyze(z, cfg.Run.Route, events)
	if err != nil {
		return err
	}
	r.Telemetry = diagnostic == nil
	r.PreStartDamageEvents = preStart
	if diagnostic != nil {
		r.Warning = diagnostic.Error()
	}
	stderr, err := os.ReadFile(filepath.Join(dir, "bot.err"))
	if err != nil {
		return err
	}
	r.Victory = verifiedVictory(stderr, r.Visits[len(r.Visits)-1])
	enc := json.NewEncoder(dst)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

func main() {
	dir := flag.String("dir", ".", "trial directory containing config, server log and bot trace")
	flag.Parse()
	if err := run(*dir, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
