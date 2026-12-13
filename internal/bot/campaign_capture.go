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
		s.Frame < w.MinFrame || s.Health <= 0 || !s.OnGround || len(s.Projectiles) != 0 ||
		p.jump != nil || p.elevator != nil || p.campaignDependency != nil && p.campaignDependency.Parent != nil ||
		w.Center != nil && quake.Distance(*w.Center, s.Self) > w.Radius {
		return false
	}
	switch w.Milestone {
	case "bunk1_descent":
		return p.bunk1DescentLanded && !p.bunk1LavaBridgeCrossed
	case "bunk1_bridge":
		return p.bunk1LavaBridgeCrossed && !p.bunk1PoolButtonPressed
	case "bunk1_pool_button":
		return p.bunk1PoolButtonPressed && p.bunk1LavaBridgeCrossed
	default:
		return w.Milestone == ""
	}
}
