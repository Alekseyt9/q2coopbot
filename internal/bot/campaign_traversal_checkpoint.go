package bot

import (
	"fmt"
	"sort"

	"q2coopbot/internal/quake"
)

// Only durable observations belong here. Replan local steering, active
// dependencies, jump timing, moving lifts and combat from native observations.
// Old planner v1 sidecars without this extension remain valid.
type CampaignTraversalCheckpoint struct {
	CellBlockOpen     bool                 `json:"cell_block_open,omitempty"`
	Jail5WallPending  bool                 `json:"jail5_wall_pending,omitempty"`
	Pumps             *PumpEvidence        `json:"pumps,omitempty"`
	Palace            *campaignPalace      `json:"palace,omitempty"`
	Version           int                  `json:"version"`
	Map               string               `json:"map"`
	Doors             []quake.Mover        `json:"permanent_doors,omitempty"`
	Bunk1             *Bunk1Checkpoint     `json:"bunk1,omitempty"`
	Ware1             *Ware1Checkpoint     `json:"ware1,omitempty"`
	Ware2             *Ware2Checkpoint     `json:"ware2,omitempty"`
	Warehouse         *WarehouseCheckpoint `json:"warehouse_return,omitempty"`
	Jail1             *Jail1Checkpoint     `json:"jail1,omitempty"`
	YellowLaserSwitch bool                 `json:"jail2_yellow_switch,omitempty"`
	LabPanels         *labPanelState       `json:"lab_panels,omitempty"`
}

type WarehouseCheckpoint struct {
	Cubes       int  `json:"cubes,omitempty"`
	Powered     bool `json:"powered,omitempty"`
	LiftRunning bool `json:"lift_running,omitempty"`
	LiftExited  bool `json:"lift_exited,omitempty"`
}

type Jail1Checkpoint struct {
	Alarm          bool `json:"alarm,omitempty"`
	GateRequired   bool `json:"gate_required,omitempty"`
	GateActivated  bool `json:"gate_activated,omitempty"`
	FuseSeen       bool `json:"fuse_seen,omitempty"`
	TurbineStopped bool `json:"turbine_stopped,omitempty"`
}

type Ware1Checkpoint struct {
	CubeCount            int  `json:"cube_count,omitempty"`
	FusePicked           bool `json:"fuse_picked,omitempty"`
	FuseRelayConfirmed   bool `json:"fuse_relay_confirmed,omitempty"`
	FlagPicked           bool `json:"flag_picked,omitempty"`
	FloorDoorActivated   bool `json:"floor_door_activated,omitempty"`
	TrainBankReached     bool `json:"train_bank_reached,omitempty"`
	TrainActivated       bool `json:"train_activated,omitempty"`
	SecondCubeRaised     bool `json:"second_cube_raised,omitempty"`
	SecondCubePicked     bool `json:"second_cube_picked,omitempty"`
	TrackLadderClimbed   bool `json:"track_ladder_climbed,omitempty"`
	ThirdCubePicked      bool `json:"third_cube_picked,omitempty"`
	StorageHoistsStarted bool `json:"storage_hoists_started,omitempty"`
	StorageHoistExited   bool `json:"storage_hoist_exited,omitempty"`
	Reentering           bool `json:"reentering,omitempty"`
}

type Ware2Checkpoint struct {
	Cubes           int  `json:"cubes,omitempty"`
	Powered         bool `json:"powered,omitempty"`
	Unlocked        bool `json:"unlocked,omitempty"`
	ExitOpened      bool `json:"exit_opened,omitempty"`
	ConveyorReached bool `json:"conveyor_reached,omitempty"`
}

type Bunk1Checkpoint struct {
	AvoidLift          bool `json:"avoid_lift,omitempty"`
	ExplosiveCleared   bool `json:"explosive_cleared,omitempty"`
	ForcefieldCleared  bool `json:"forcefield_cleared,omitempty"`
	ForcefieldCrossed  bool `json:"forcefield_crossed,omitempty"`
	ForcefieldEgressed bool `json:"forcefield_egressed,omitempty"`
	CrateLaneReached   bool `json:"crate_lane_reached,omitempty"`
	SupplyFrames       int  `json:"supply_frames,omitempty"`
	CrateRoomReached   bool `json:"crate_room_reached,omitempty"`
	CrateLiftOpened    bool `json:"crate_lift_opened,omitempty"`
	DescentDoorOpened  bool `json:"descent_door_opened,omitempty"`
	DescentLanded      bool `json:"descent_landed,omitempty"`
	LavaBridgeCrossed  bool `json:"lava_bridge_crossed,omitempty"`
	PoolButtonPressed  bool `json:"pool_button_pressed,omitempty"`
	PoolLiftLanded     bool `json:"pool_lift_landed,omitempty"`
}

func (p *Planner) captureTraversal(name string) *CampaignTraversalCheckpoint {
	t := &CampaignTraversalCheckpoint{Version: 1, Map: name}
	for _, m := range p.campaignOpenedDoors {
		t.Doors = append(t.Doors, m)
	}
	sort.Slice(t.Doors, func(i, j int) bool { return t.Doors[i].Model < t.Doors[j].Model })
	if name == "bunk1" && p.campaignDestination == "ware1" {
		t.Bunk1 = &Bunk1Checkpoint{
			AvoidLift: p.bunk1AvoidLift, ExplosiveCleared: p.bunk1ExplosiveCleared,
			ForcefieldCleared: p.bunk1ForcefieldCleared, ForcefieldCrossed: p.bunk1ForcefieldCrossed,
			ForcefieldEgressed: p.bunk1ForcefieldEgressed, CrateRoomReached: p.bunk1CrateRoomReached,
			CrateLaneReached: p.bunk1CrateLaneReached,
			SupplyFrames:     max(0, p.bunk1SupplyUntil-p.World.Snapshot.Frame),
			CrateLiftOpened:  p.bunk1CrateLiftOpened, DescentDoorOpened: p.bunk1DescentDoorOpened,
			DescentLanded: p.bunk1DescentLanded, LavaBridgeCrossed: p.bunk1LavaBridgeCrossed,
			PoolButtonPressed: p.bunk1PoolButtonPressed, PoolLiftLanded: p.bunk1PoolLiftLanded,
		}
	}
	if name == "ware1" && p.campaignDestination == "bunk1" {
		t.Ware1 = &Ware1Checkpoint{
			CubeCount:            p.ware1Cubes.cubeCount,
			FusePicked:           p.ware1Cubes.fusePicked,
			FuseRelayConfirmed:   p.ware1FuseConfirmed(),
			FlagPicked:           p.ware1Cubes.flagPicked,
			FloorDoorActivated:   p.ware1Cubes.floorDoorActivated,
			TrainBankReached:     p.ware1Cubes.trainBankReached,
			TrainActivated:       p.ware1Cubes.trainActivated,
			SecondCubeRaised:     p.ware1Cubes.secondCubeRaised,
			SecondCubePicked:     p.ware1Cubes.secondCubePicked,
			TrackLadderClimbed:   p.ware1Cubes.trackLadderClimbed,
			ThirdCubePicked:      p.ware1Cubes.thirdCubePicked,
			StorageHoistsStarted: p.ware1Cubes.storageHoistsStarted,
			StorageHoistExited:   p.ware1Cubes.storageHoistExited,
			Reentering:           p.ware1Cubes.reentering,
		}
	}
	if name == "ware2" && p.campaignDestination == "jail1" {
		t.Ware2 = &Ware2Checkpoint{
			Cubes:           p.ware2Power.cubes,
			Powered:         p.ware2Power.powered,
			Unlocked:        p.ware2Power.unlocked,
			ExitOpened:      p.ware2Power.exitOpened,
			ConveyorReached: p.ware2Power.conveyorReached,
		}
	}
	if name == "bunk1" && p.campaignDestination == "ware2" {
		w := p.bunk1Warehouse
		t.Warehouse = &WarehouseCheckpoint{Cubes: w.cubes, Powered: w.powered, LiftRunning: w.liftRunning, LiftExited: w.liftExited}
	}
	if name == "jail1" && p.campaignDestination == "jail2" {
		t.Jail1 = &Jail1Checkpoint{Alarm: p.jail1Alarm, GateRequired: p.jail1Gate.required, GateActivated: p.jail1Gate.activated, FuseSeen: p.jail1Turbine.fuseSeen, TurbineStopped: p.jail1Turbine.stopped}
	}
	t.YellowLaserSwitch = p.jail2YellowSwitchPressed && (name == "jail2" || name == "jail3" || name == "jail4" || name == "jail5")
	if name == "lab" && p.campaignDestination == "hangar1" && p.labPanels != (labPanelState{}) {
		panels := p.labPanels
		t.LabPanels = &panels
	}
	if p.palace != (campaignPalace{}) && (name == "biggun" || name == "strike" || name == "city1" || name == "city2" || name == "city3") {
		v := p.palace
		t.Palace = &v
	}
	if p.pumps != (PumpEvidence{}) && p.pumps.valid(name, p.campaignDestination) {
		v := p.pumps
		t.Pumps = &v
	}
	t.CellBlockOpen = name == "jail4" && p.campaignDestination == "jail3" && p.cellBlockOpen
	t.Jail5WallPending = name == "jail5" && p.campaignDestination == "jail3" && p.jail5WallPending
	if len(t.Doors) == 0 && t.Bunk1 == nil && t.Ware1 == nil && t.Ware2 == nil && t.Warehouse == nil && t.Jail1 == nil && !t.YellowLaserSwitch && t.LabPanels == nil && t.Palace == nil && t.Pumps == nil && !t.CellBlockOpen && !t.Jail5WallPending {
		return nil
	}
	return t
}

func (t *CampaignTraversalCheckpoint) validate(name, destination string) error {
	if t == nil {
		return nil
	}
	if t.Version != 1 || t.Map != name || len(t.Doors) > 255 ||
		t.CellBlockOpen && (name != "jail4" || destination != "jail3") ||
		t.Jail5WallPending && (name != "jail5" || destination != "jail3") ||
		t.Palace != nil && !t.Palace.valid(name, destination) ||
		t.Pumps != nil && !t.Pumps.valid(name, destination) ||
		t.LabPanels != nil && (name != "lab" || destination != "hangar1") ||
		t.YellowLaserSwitch && name != "jail2" && name != "jail3" && name != "jail4" && name != "jail5" ||
		t.Ware1 != nil && (name != "ware1" || destination != "bunk1" || t.Ware1.CubeCount < 0 || t.Ware1.CubeCount > 255 ||
			t.Ware1.FuseRelayConfirmed && !t.Ware1.FusePicked) ||
		t.Ware2 != nil && (name != "ware2" || destination != "jail1" || t.Ware2.Cubes < 0 || t.Ware2.Cubes > 255) ||
		t.Warehouse != nil && (name != "bunk1" || destination != "ware2" || t.Warehouse.Cubes < 0 || t.Warehouse.Cubes > 255) ||
		t.Jail1 != nil && (name != "jail1" || destination != "jail2" || t.Jail1.TurbineStopped && !t.Jail1.FuseSeen) ||
		t.Bunk1 != nil && (name != "bunk1" || destination != "ware1" || t.Bunk1.SupplyFrames < 0 || t.Bunk1.SupplyFrames > bunk1SupplyWindow) {
		return fmt.Errorf("campaign traversal checkpoint identity mismatch")
	}
	seen := map[int]bool{}
	for _, m := range t.Doors {
		if m.Model <= 0 || m.Model > 255 || m.ID <= 0 || seen[m.Model] ||
			!checkpointPointValid(m.Origin) || !checkpointPointValid(m.Angles) {
			return fmt.Errorf("invalid permanent door observation")
		}
		seen[m.Model] = true
	}
	return nil
}

func (p *Planner) restoreTraversal(t *CampaignTraversalCheckpoint, s quake.Snapshot) {
	if t == nil {
		return
	}
	for _, m := range t.Doors {
		// Check against this map's BSP. A fresh observation always overrides memory.
		p.rememberCampaignDoor(m)
	}
	p.campaignDoorMovers(s)
	p.cellBlockOpen = t.CellBlockOpen
	p.jail5WallPending = t.Jail5WallPending
	if t.Palace != nil {
		p.palace = *t.Palace
	}
	if t.Pumps != nil {
		p.pumps = *t.Pumps
	}
	if t.LabPanels != nil && s.Map == "lab" {
		p.labPanels = *t.LabPanels
		p.observeLabPanels(s)
	}
	if t.YellowLaserSwitch {
		p.jail2YellowSwitchPressed = true
	}
	if w := t.Warehouse; w != nil {
		p.bunk1Warehouse = bunk1WarehouseProgress{cubes: w.Cubes, powered: w.Powered, liftRunning: w.LiftRunning, liftExited: w.LiftExited}
	}
	if j := t.Jail1; j != nil {
		p.jail1Gate = jail1GateProgress{required: j.GateRequired, activated: j.GateActivated}
		p.jail1Turbine = jail1TurbineProgress{fuseSeen: j.FuseSeen, stopped: j.TurbineStopped}
		if j.Alarm && !p.jail1Alarm && p.Nav != nil && s.Map == "jail1" {
			p.blockJail1Alarm()
		}
	}
	if w := t.Ware1; w != nil {
		p.ware1Cubes.cubeCount = w.CubeCount
		p.ware1Cubes.fusePicked = w.FusePicked
		if w.FuseRelayConfirmed {
			p.restoreWare1Fuse(s)
		}
		p.ware1Cubes.flagPicked = w.FlagPicked
		p.ware1Cubes.floorDoorActivated = w.FloorDoorActivated
		p.ware1Cubes.trainBankReached = w.TrainBankReached
		p.ware1Cubes.trainActivated = w.TrainActivated
		p.ware1Cubes.secondCubeRaised = w.SecondCubeRaised
		p.ware1Cubes.secondCubePicked = w.SecondCubePicked
		p.ware1Cubes.trackLadderClimbed = w.TrackLadderClimbed
		p.ware1Cubes.thirdCubePicked = w.ThirdCubePicked
		p.ware1Cubes.storageHoistsStarted = w.StorageHoistsStarted
		p.ware1Cubes.storageHoistExited = w.StorageHoistExited
		p.ware1Cubes.reentering = w.Reentering
	}
	if w := t.Ware2; w != nil {
		p.ware2Power.cubes = w.Cubes
		p.ware2Power.powered = w.Powered
		p.ware2Power.unlocked = w.Unlocked
		p.ware2Power.exitOpened = w.ExitOpened
		p.ware2Power.conveyorReached = w.ConveyorReached
	}
	if b := t.Bunk1; b != nil {
		p.bunk1AvoidLift, p.bunk1ExplosiveCleared = b.AvoidLift, b.ExplosiveCleared
		p.bunk1ForcefieldCleared, p.bunk1ForcefieldCrossed = b.ForcefieldCleared, b.ForcefieldCrossed
		p.bunk1ForcefieldEgressed, p.bunk1CrateRoomReached = b.ForcefieldEgressed, b.CrateRoomReached
		p.bunk1CrateLaneReached = b.CrateLaneReached
		p.bunk1SupplyUntil = 0
		if b.SupplyFrames > 0 {
			p.bunk1SupplyUntil = s.Frame + b.SupplyFrames
		}
		p.bunk1CrateLiftOpened, p.bunk1DescentDoorOpened = b.CrateLiftOpened, b.DescentDoorOpened
		p.bunk1DescentLanded, p.bunk1LavaBridgeCrossed = b.DescentLanded, b.LavaBridgeCrossed
		p.bunk1PoolButtonPressed, p.bunk1PoolLiftLanded = b.PoolButtonPressed, b.PoolLiftLanded
	}
}
