package bot

import (
	"os"

	"q2coopbot/internal/policy"
	"q2coopbot/internal/quake"
)

const bunk1SupplyWindow = 200

// In co-op the player respawns with the level-entry inventory. A pickup
// made during that visit may be available at the start again. Give each
// new life a limited chance to recover it, without changing inventory.
func (p *Planner) bunk1StartSupplyWindow(s quake.Snapshot) {
	p.bunk1SupplyUntil = 0
	if p.Campaign && s.Map == "bunk1" && p.campaignDestination == "ware1" && s.Teammate == nil &&
		s.Frame > 0 && s.Health > 0 && os.Getenv("Q2_CAMPAIGN_RESPAWN_SUPPLIES") == "1" {
		p.bunk1SupplyUntil = s.Frame + bunk1SupplyWindow
	}
}

func bunk1LiftCombatWeapon(s quake.Snapshot) bool {
	return s.Weapon == "Blaster" || os.Getenv("Q2_BUNK1_SUPERSHOTGUN_LIFTS") == "1" &&
		policy.EquippedWeaponName(s.Weapon) == "Super Shotgun"
}

func (p *Planner) bunk1SupershotgunGoal(s quake.Snapshot) (quake.Vec3, bool) {
	if os.Getenv("Q2_BUNK1_SUPERSHOTGUN_ROUTE") != "1" || !bunk1ReturnEnabled() ||
		s.Map != "bunk1" || s.Teammate != nil || p.campaignDestination != "ware1" ||
		p.World.Campaign == nil || p.World.Goal != "reach_level_exit" || p.campaignDependency != nil ||
		p.campaignUnitTrip != nil || p.Nav == nil || p.World.Geometry == nil ||
		s.Health < 45 || !s.InventoryKnown || s.InventoryAgeFrames > 20 ||
		inventoryCount(s, "Super Shotgun") > 0 ||
		s.Self[0] < 96 || s.Self[0] > 868 || s.Self[1] > -748 || s.Self[2] < -124 {
		return quake.Vec3{}, false
	}
	for _, item := range p.World.Geometry.Entities {
		if item.Class == "weapon_supershotgun" && item.Origin == (quake.Vec3{512, -1152, -112}) &&
			item.TargetName == "" && item.SpawnFlags&0x200 == 0 {
			// Aim for the standing hull center at the item, which is below
			// the authored walk-off reach. The normal route checks the drop.
			at := quake.Vec3{512, -1152, -103.875}
			recovering := s.Frame < p.bunk1SupplyUntil && s.Frame >= p.bunk1SupplyUntil-bunk1SupplyWindow &&
				s.Frame >= p.pickupBanned[at] && quake.Distance(s.Self, at) < 510
			if s.Frame > 480 && !recovering && !p.bunk1LateSupershotgunPickup(s, at) {
				return quake.Vec3{}, false
			}
			p.World.Campaign.State = "collect_bunk1_supershotgun"
			return at, true
		}
	}
	return quake.Vec3{}, false
}

func (p *Planner) bunk1LateSupershotgunPickup(s quake.Snapshot, at quake.Vec3) bool {
	if !s.OnGround || inventoryCount(s, "Shells") < 2 || !pickupExposureAllowed(s) ||
		quake.Distance(s.Self, at) > 256 || s.Frame < p.pickupBanned[at] {
		return false
	}
	for _, item := range s.Pickups {
		if item.Class == "weapon_supershotgun" && quake.Horizontal(item.Origin, at) <= 8 {
			cost, ok := p.resourceWalkingRoute(s.Self, at)
			return ok && cost <= 320
		}
	}
	return false
}

func (p *Planner) bunk1SupershotgunRequest(s quake.Snapshot, request string) (string, bool) {
	if os.Getenv("Q2_BUNK1_SUPERSHOTGUN_RESERVE") != "1" || s.Map != "bunk1" ||
		p.campaignDestination != "ware1" || s.Teammate != nil || s.Health <= 0 ||
		p.button != nil || !s.InventoryKnown || s.InventoryAgeFrames > 20 ||
		inventoryCount(s, "Super Shotgun") == 0 || inventoryCount(s, "Shells") < 2 {
		return request, false
	}
	equipped := policy.EquippedWeaponName(s.Weapon) == "Super Shotgun"
	nearEnemy, bridgeBerserk := false, false
	for _, enemy := range s.Enemies {
		if enemy.ClearShot == nil || !*enemy.ClearShot {
			continue
		}
		distance := quake.Distance(s.Self, enemy.Origin)
		nearEnemy = nearEnemy || distance <= 128
		bridgeBerserk = bridgeBerserk || enemy.Class == "monster_berserk" && distance <= 200
	}
	x, y, z := s.Self[0], s.Self[1], s.Self[2]
	if bridgeBerserk && x >= -560 && x <= -465 && y >= 25 && y <= 565 && z >= 12 && z <= 34 {
		if equipped || s.Frame%6 != 0 {
			return "", false
		}
		return "use Super Shotgun", false
	}
	// Reserve three close-range shots past the starting rooms. Let the
	// combat policy spend them if a monster is already close or health is low.
	if x < -360 || y >= -40 || s.Health < 38 || nearEnemy || inventoryCount(s, "Shells") > 6 {
		return request, false
	}
	if equipped {
		if s.Frame%6 == 0 {
			return "use Blaster", true
		}
		return "", true
	}
	if request == "use Super Shotgun" {
		return "", false
	}
	return request, false
}
