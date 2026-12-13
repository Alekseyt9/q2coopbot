package bot

import (
	"log"
	"math"

	"q2coopbot/internal/quake"
)

// CampaignProgressFrame is the common input for live observation and JSONL replay.
// Only the command that actually reached the wire belongs here.
type CampaignProgressFrame struct {
	quake.Snapshot
	Spawn    int               `json:"spawncount"`
	Goal     string            `json:"goal"`
	Elevator string            `json:"elevator"`
	Campaign *CampaignDecision `json:"campaign"`
	Decision CommandDecision   `json:"arbitration"`
	Command  quake.UserCmd     `json:"sent_command"`
}

type travelKey struct {
	level, state, dependency      string
	spawn, visit, door, openDoors int
	health                        int16
}

func (f *CampaignProgressFrame) travel() (travelKey, bool) {
	d := f.Campaign
	if d == nil || f.Map == "" || f.Goal != "reach_level_exit" || f.Health <= 0 ||
		f.PMType != 0 || f.Teammate != nil || len(f.Enemies) != 0 || len(f.Projectiles) != 0 ||
		f.Elevator != "" || d.Button != nil || f.Command.Buttons != 0 ||
		f.Decision.MoveSource == "policy" || f.Decision.MoveSource == "test_hold" ||
		f.Decision.MoveLimitReason == "dynamic_door_blocked" {
		return travelKey{}, false
	}
	k := travelKey{level: f.Map, state: d.State, spawn: f.Spawn, visit: d.RouteIndex, openDoors: len(d.RememberedOpenDoors), health: f.Health}
	if d.Dependency != nil {
		k.door, k.dependency = d.Dependency.DoorModel, d.Dependency.State
	}
	return k, true
}

// CampaignProgress counts server frames (10 per game second), independent of
// timescale, wall time and how many times a snapshot was logged.
type CampaignProgress struct {
	key                                travelKey
	last, since, moved, returns, stage int
	anchor                             quake.Vec3
	visited                            [64]quake.Vec3
	size, next                         int
}

type CampaignStall struct {
	Map       string     `json:"map"`
	Visit     int        `json:"route_index"`
	State     string     `json:"state"`
	Frame     int        `json:"frame"`
	Self      quake.Vec3 `json:"self"`
	Kind      string     `json:"kind"`
	Frames    int        `json:"frames_without_progress"`
	Threshold int        `json:"threshold_frames"`
	Reason    string     `json:"move_limit_reason,omitempty"`
}

func (w *CampaignProgress) reset() {
	w.key = travelKey{}
	w.size, w.next, w.returns, w.stage = 0, 0, 0, 0
}

func (w *CampaignProgress) Observe(f CampaignProgressFrame) *CampaignStall {
	k, ok := f.travel()
	if !ok {
		w.reset()
		return nil
	}
	if w.key != k || f.Frame < w.last || f.Frame-w.last > 5 {
		w.reset()
		w.key, w.anchor, w.moved, w.since = k, f.Self, f.Frame, f.Frame
		w.visited[0], w.size, w.next = f.Self, 1, 1
	} else if w.last == f.Frame {
		return nil
	}
	w.last = f.Frame
	// Only a new part of the route counts as progress. Crossing the same
	// corridor repeatedly must not keep refreshing the deadline.
	if quake.Distance(f.Self, w.anchor) >= 24 {
		w.anchor, w.moved = f.Self, f.Frame
		seen := false
		for _, point := range w.visited[:w.size] {
			if quake.Distance(f.Self, point) < 20 {
				seen = true
				break
			}
		}
		if seen {
			w.returns++
		} else {
			w.visited[w.next] = f.Self
			w.next = (w.next + 1) % len(w.visited)
			w.size = min(w.size+1, len(w.visited))
			w.since, w.returns, w.stage = f.Frame, 0, 0
		}
	}
	age := f.Frame - w.since
	thresholds := [...]int{30, 80, 150, 300, 600}
	if w.stage >= len(thresholds) || age < thresholds[w.stage] {
		return nil
	}
	kind := "stationary"
	if f.Frame-w.moved < 30 {
		if w.returns < 3 || age < 80 {
			return nil
		}
		kind = "loop"
	} else if age < 150 && (f.Decision.MoveLimitReason == "" || !f.OnGround) {
		// Slow platform approaches and short jump substeps can take
		// several seconds. Require an explicit motor veto for early alerts.
		return nil
	}
	// A moving loop first qualifies at 80 frames, skip the earlier stage.
	for w.stage+1 < len(thresholds) && thresholds[w.stage+1] <= age {
		w.stage++
	}
	threshold := thresholds[w.stage]
	w.stage++
	return &CampaignStall{Map: k.level, Visit: k.visit, State: k.state, Frame: f.Frame, Self: f.Self, Kind: kind, Frames: age, Threshold: threshold, Reason: f.Decision.MoveLimitReason}
}

func (c *Client) progressFrame(cmd quake.UserCmd) CampaignProgressFrame {
	w := &c.planner.World
	return CampaignProgressFrame{Snapshot: w.Snapshot, Spawn: c.spawncount, Goal: w.Goal, Elevator: w.Elevator, Campaign: w.Campaign, Decision: w.Command, Command: cmd}
}

func (c *Client) observeTravel(cmd quake.UserCmd) *CampaignStall {
	e := c.travelProgress.Observe(c.progressFrame(cmd))
	if e != nil {
		log.Printf("campaign_stall map=%s visit=%d state=%s frame=%d kind=%s elapsed_frames=%d threshold=%d self=%v reason=%s", e.Map, e.Visit, e.State, e.Frame, e.Kind, e.Frames, e.Threshold, e.Self, e.Reason)
		if c.travelRecovery && e.Threshold == 80 && (e.Kind == "loop" || e.Reason == "static_hull_blocked") {
			c.planner.routeKnown = false
		}
	}
	return e
}

// Apply the experiment before map-specific movement guards. Never override
// combat, a moving command, a jump, a lift, or an active button operation.
func (c *Client) recoverTravel(cmd quake.UserCmd) quake.UserCmd {
	f := c.progressFrame(cmd)
	k, ok := f.travel()
	w := &c.travelProgress
	if !ok || k != w.key || f.Frame-w.last != 1 || w.last-w.moved < 30 ||
		f.Decision.MoveLimitReason != "static_hull_blocked" || cmd.Forward != 0 || cmd.Side != 0 || cmd.Up != 0 {
		c.travelWall = campaignWallRecovery{}
		return cmd
	}
	if move, ok := c.travelWall.move(c.planner, cmd); ok {
		c.planner.World.Command.MoveSource = "campaign_stall_recovery"
		return move
	}
	if (w.last-w.moved)%10 == 0 {
		if move, ok := c.planner.leaveStaticOverlap(cmd); ok {
			c.planner.World.Command.MoveSource = "campaign_overlap_exit"
			return move
		}
	}
	return cmd
}

// An observed origin can overlap a static brush. In that case the
// ordinary standing sweep rejects every direction. Only allow leaving the
// original contact in one short tick, with a clear, flat landing.
func (p *Planner) leaveStaticOverlap(cmd quake.UserCmd) (quake.UserCmd, bool) {
	s, g, route := p.World.Snapshot, p.World.Geometry, p.World.Route
	if !s.OnGround || s.Ducked || s.SelfVelocity != (quake.Vec3{}) || cmd.Msec != 100 ||
		p.jump != nil || p.button != nil || p.elevator != nil || g == nil || !g.MovementComplete() ||
		len(route) == 0 || route[0].Kind != 2 || !g.TracePlayer(s.Self, s.Self, false).StartSolid {
		return cmd, false
	}
	target := route[0].Position
	heading := math.Atan2(target[1]-s.Self[1], target[0]-s.Self[0])
	for _, turn := range [...]float64{0, -30, 30, -60, 60, -90, 90, -135, 135, 180} {
		a := heading + turn*math.Pi/180
		move := worldMove(cmd, s, math.Cos(a), math.Sin(a), 80, true)
		step := predictCombatGroundStep(s, move)
		if step == nil {
			continue
		}
		dx, dy := step.Displacement[0], step.Displacement[1]
		d := math.Hypot(dx, dy)
		if d < 4 || d > 9 {
			continue
		}
		end := quake.Vec3{s.Self[0] + dx, s.Self[1] + dy, s.Self[2]}
		path := g.TracePlayerWithEntities(s.Self, end, false, s.Movers, s.CollisionBodies)
		if !path.Valid || path.AllSolid || path.Fraction < 1 || g.LaserMoveHazard(s.Self, end) {
			continue
		}
		if _, block := g.DoorMoveBlockStep(s.Movers, s.Self, dx, dy, d); block != "" {
			continue
		}
		clear := true
		for _, distance := range [...]float64{d - 2, d} {
			at := quake.Vec3{s.Self[0] + dx*distance/d, s.Self[1] + dy*distance/d, s.Self[2]}
			below := at
			below[2] -= 2
			floor := g.TracePlayerWithEntities(at, below, false, s.Movers, s.CollisionBodies)
			if !floor.Valid || floor.StartSolid || floor.Fraction >= 1 || floor.Normal[2] < .7 || g.PlayerTouchesHazard(at) {
				clear = false
				break
			}
		}
		if clear {
			return move, true
		}
	}
	return cmd, false
}
