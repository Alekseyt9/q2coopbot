package bot

import (
	"fmt"
	"math"

	"q2coopbot/internal/quake"
)

// CampaignCaptureWindow narrows the source-only hold. The route index is
// relative to the configured route, including repeated visits to a map.
type CampaignCaptureWindow struct {
	RouteIndex int         `json:"route_index"`
	MinFrame   int         `json:"min_frame,omitempty"`
	Center     *quake.Vec3 `json:"center,omitempty"`
	Radius     float64     `json:"radius,omitempty"`
	Milestone  string      `json:"milestone,omitempty"`
}

func (w CampaignCaptureWindow) validate(route []string, name string) error {
	if w.RouteIndex < 0 || w.RouteIndex >= len(route)-1 || route[w.RouteIndex] != name || w.MinFrame < 0 || w.MinFrame > 1000000 {
		return fmt.Errorf("invalid campaign capture visit or frame")
	}
	if w.Center == nil && w.Radius != 0 || w.Center != nil && (!checkpointPointValid(*w.Center) || !(w.Radius > 0 && w.Radius <= 65536)) {
		return fmt.Errorf("campaign capture requires both a valid center and positive radius")
	}
	switch w.Milestone {
	case "":
	case "bunk1_descent", "bunk1_bridge", "bunk1_pool_button":
		if name != "bunk1" || route[w.RouteIndex+1] != "ware1" {
			return fmt.Errorf("bunk1 capture milestone requires the ware1 visit")
		}
	case "ware1_train", "ware1_third_cube", "ware1_hoist":
		if name != "ware1" || route[w.RouteIndex+1] != "bunk1" {
			return fmt.Errorf("ware1 capture milestone requires a return to bunk1")
		}
	case "jail1_turbine":
		if name != "jail1" || route[w.RouteIndex+1] != "jail2" {
			return fmt.Errorf("turbine capture requires jail1 to jail2")
		}
	default:
		return fmt.Errorf("unknown campaign capture milestone")
	}
	return nil
}

func checkpointPointValid(point quake.Vec3) bool {
	for _, v := range point {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 65536 {
			return false
		}
	}
	return true
}

func (c *Client) shouldHoldOnMap() bool {
	p := c.planner
	if c.testHoldPositionMap == "" || p.World.Snapshot.Map != c.testHoldPositionMap {
		return false
	}
	w := c.testCampaignCaptureWindow
	if w == nil {
		return true // legacy, unconditional map hold
	}
	s := p.World.Snapshot
	if p.campaignRouteIndex != w.RouteIndex || p.campaignMap != s.Map || p.campaignUnitTrip != nil ||
		s.Frame < w.MinFrame || s.Health <= 0 || (!s.OnGround && w.Milestone != "jail1_turbine") || len(s.Projectiles) != 0 ||
		p.jump != nil || p.elevator != nil || p.campaignDependency != nil && p.campaignDependency.Parent != nil ||
		w.Center != nil && quake.Distance(*w.Center, s.Self) > w.Radius {
		return false
	}
	switch w.Milestone {
	case "jail1_turbine":
		return p.turbineCheckpointReady(s)
	case "bunk1_descent":
		return p.bunk1DescentLanded && !p.bunk1LavaBridgeCrossed
	case "bunk1_bridge":
		return p.bunk1LavaBridgeCrossed && !p.bunk1PoolButtonPressed
	case "bunk1_pool_button":
		return p.bunk1PoolButtonPressed && p.bunk1LavaBridgeCrossed
	case "ware1_train":
		return p.ware1Cubes.floorDoorActivated && !p.ware1Cubes.trainBankReached && !p.ware1Cubes.secondCubePicked
	case "ware1_third_cube":
		return p.ware1Cubes.thirdCubePicked && !p.ware1Cubes.storageHoistsStarted
	case "ware1_hoist":
		return p.ware1Cubes.thirdCubePicked && p.ware1Cubes.storageHoistsStarted && !p.ware1Cubes.storageHoistExited
	default:
		return w.Milestone == ""
	}
}

// The ordinary grounded checkpoint cannot capture a swimmer in front
// of the fan. Keep the exception local to a fully submerged approach
// with the stopped fan in view. Recheck it after the native restore.
func (p *Planner) turbineCheckpointReady(s quake.Snapshot) bool {
	g := p.World.Geometry
	if !p.Campaign || s.Map != "jail1" || p.campaignMap != s.Map || p.campaignDestination != "jail2" ||
		!p.jail1Turbine.stopped || !p.jail1Turbine.fuseSeen || s.Health <= 0 || s.Teammate != nil ||
		!s.PMStateKnown || s.PMType != 0 || s.PMTime != 0 || s.Gravity != 800 || len(s.Projectiles) > 0 ||
		s.Self[0] < -1730 || s.Self[0] > -1530 || s.Self[1] < -1450 || s.Self[1] > -1300 ||
		s.Self[2] < -419 || s.Self[2] > -284 || !g.MovementComplete() || g.PlayerTouchesHazard(s.Self) {
		return false
	}
	feet := s.Self
	feet[2] -= 23
	for _, at := range []quake.Vec3{feet, s.Self, s.EyePoint()} {
		if c, ok := g.StaticPointContents(at); !ok || c&57 != 32 {
			return false
		}
	}
	for _, m := range s.Movers {
		if m.Model == 26 && m.SolidKnown && m.Solid == 31 {
			return true
		}
	}
	return false
}
