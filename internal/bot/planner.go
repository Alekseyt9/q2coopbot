package bot

import (
	"fmt"
	"log"
	"math"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"q2coopbot/internal/quake"
)

type World struct {
	Campaign          *CampaignDecision  `json:"campaign,omitempty"`
	GrenadePrediction *GrenadePrediction `json:"grenade_prediction,omitempty"`
	ResourceYield     *ResourceYield     `json:"resource_yield,omitempty"`
	ResourceRisk      *ResourceRisk      `json:"resource_risk,omitempty"`
	Pickup            *PickupAttempt     `json:"pickup,omitempty"`
	SearchRoute       *SearchRouteCheck  `json:"search_route,omitempty"`
	Map               string             `json:"map"`
	Geometry          *quake.MapInfo     `json:"geometry,omitempty"`
	AASLoaded         bool               `json:"aas_loaded"`
	Areas             int                `json:"areas"`
	Reachabilities    int                `json:"reachabilities"`
	Navigation        string             `json:"navigation"`
	GeometryStatus    string             `json:"geometry_status"`
	Goal              string             `json:"goal"`
	SearchTarget      *quake.Vec3        `json:"search_target,omitempty"`
	SearchAttempt     *SearchAttempt     `json:"search_attempt,omitempty"`
	TeammateSound     *TeammateSoundCue  `json:"teammate_sound,omitempty"`
	TeammateMotion    *TeammateMotion    `json:"teammate_motion,omitempty"`
	TeammateEvidence  *TeammateEvidence  `json:"teammate_evidence,omitempty"`
	Strategy          *StrategyDecision  `json:"strategy,omitempty"`
	Tactic            *TacticalDecision  `json:"tactic,omitempty"`
	Route             []quake.Waypoint   `json:"route,omitempty"`
	Jump              *JumpTrace         `json:"jump_plan,omitempty"`
	Elevator          string             `json:"elevator,omitempty"`
	Command           CommandDecision    `json:"command"`
	LaserEvidence     []LaserEvidence    `json:"laser_evidence,omitempty"`
	Snapshot          quake.Snapshot     `json:"snapshot"`
	Updated           time.Time          `json:"updated"`
}
type Planner struct {
	failedWalks                 *campaignWalkMemory
	cornerDetourRetry           int
	cover                       *coverCycle
	coverRetry                  int
	circleTarget                int
	circleDirection             float64
	exitPreparation             *ExitPreparation
	campaignMap                 string
	campaignDestination         string
	campaignTransition          string
	campaignFinalBoss           campaignFinalBoss
	boss2Cover                  *boss2CoverRun
	boss2CoverRetry             int
	boss2RailDodge              boss2RailDodge
	boss2RiderUntil             int
	boss2RiderSeen              bool
	Campaign                    bool
	CampaignNextMap             string
	CampaignLeader              bool
	CampaignRoute               []string
	CampaignUnitMaps            []string
	campaignRouteIndex          int
	campaignDependency          *CampaignDependency
	ware1Cubes                  ware1CubeProgress
	bunk1Warehouse              bunk1WarehouseProgress
	ware2Power                  ware2PowerProgress
	jail1Turbine                jail1TurbineProgress
	jail1Gate                   jail1GateProgress
	cellBlockOpen               bool
	jail5WallPending            bool
	jail1Alarm                  bool
	jail2YellowSwitchPressed    bool
	labPanels                   labPanelState
	labReserve                  labReserveSearch
	palace                      campaignPalace
	pumps                       PumpEvidence
	mintroStairsClimbed         bool
	mine2Switches               [2]bool
	boss1Switches               [2]bool
	boss1UpperSwitches          [4]bool
	mine2LiftExited             bool
	cool1Pumps                  [2]bool
	mine3BridgeLowered          bool
	mine3FuseGateOpen           bool
	mine3DrillTriggered         bool
	mine3DrillObservedAt        int
	mine4RailStarted            bool
	mine4CartID                 int
	mine4CartConfirmedAt        int
	mine4DrillStartedAt         int
	mine4DrillCleared           bool
	fact2MachineryStopped       bool
	fact2EntryLasersDisabled    bool
	fact2EntryLiftRidden        bool
	fact2EntryButtons           uint16
	fact2FirstMachinePressedAt  int
	fact1LasersDisabled         bool
	fact1PipeOpened             bool
	fact1PipeDescended          bool
	fact1LavaBridgeCalledAt     int
	fact1LavaBridgeCrossed      bool
	fact1LavaDrained            bool
	fact1LadderOpened           bool
	fact1GalleryPlatformsCalled bool
	fact1GalleryReached         bool
	fact1ExitBridgeApproached   bool
	fact1ExitVatCrossed         bool
	fact1BridgeAlignedAt        int
	fact1BridgeSawUnaligned     bool
	fact1PipeSubmergedAt        int
	mine1OperationsStarted      bool
	mine1BridgeDetour           *quake.Navigator
	bunk1AvoidLift              bool
	bunk1ExplosiveCleared       bool
	bunk1ForcefieldCleared      bool
	bunk1ForcefieldCrossed      bool
	bunk1ForcefieldEgressed     bool
	bunk1CrateLaneReached       bool
	bunk1SupplyUntil            int
	bunk1CrateRoomReached       bool
	bunk1CrateLiftOpened        bool
	bunk1DescentDoorOpened      bool
	bunk1DescentLanded          bool
	bunk1LavaBridgeCrossed      bool
	bunk1PoolButtonPressed      bool
	bunk1PoolSubmergedAt        int
	airRecovery                 campaignAirRecovery
	shoreExit                   *campaignShoreExit
	bunk1PoolLiftLanded         bool
	testCampaignGoals           []quake.Vec3
	testCampaignGoalIndex       int
	campaignOpenedDoors         map[int]quake.Mover
	campaignUnitTrip            *CampaignUnitTrip
	campaignDependencyRetry     int
	campaignAssetRoot           string
	campaignExitOverride        int
	campaignExitBlock           *CampaignDependency
	grenadeThrow                *grenadeThrow
	grenadeRequestFrame         int
	grenadeRequestMap           string
	TestDisableHandGrenade      bool
	testDoorPassSpeed           float64
	doorPrevious                quake.Snapshot
	TestDisableProjectileLead   bool
	railAim                     railAim
	enemyMotion                 map[int]enemyMotion
	shotTeammateMotion          shotTeammateMotion
	urgentRetreat               urgentRetreat
	cornerEscape                *cornerEscape
	cornerUrgency               urgentRetreat
	resources                   map[int]*ResourceMemory
	healthStarted               int
	pickup                      *pickupTask
	pickupBanned                map[quake.Vec3]int
	pickupNext                  int
	healthActive                bool
	healthSearch                campaignHealthSearch
	dryLanding                  *campaignDryLanding
	healthTarget, healthLast    quake.Vec3
	healthAt                    int
	healthBanned                map[quake.Vec3]healthRetry
	base2GateKitMissing         bool
	deathFrame                  int
	jump                        *jumpFlight
	TestDisableProbe            bool
	testSetupHold               bool
	testCombatOnly              bool
	TestDisableSearch           bool
	Nav                         *quake.Navigator
	AASDir                      string
	GameClock                   bool
	TestNoAAS                   bool
	TestNoBSP                   bool
	TestPartialBSP              bool
	TestHideDoor53              bool
	button                      *buttonTask
	buttonCooldown              int
	buttonEffects               map[buttonEffectKey]*ButtonEffect
	World                       World
	lastSelf                    quake.Vec3
	lastProgress                time.Time
	routeAt                     time.Time
	target                      quake.Vec3
	route                       []quake.Waypoint
	routeIndex                  int
	routeKnown                  bool
	routeOK                     bool
	lastObserved                quake.Vec3
	observed                    bool
	detourUntil                 time.Time
	detourSide                  int16
	failures                    int
	goalPoint                   quake.Vec3
	hasGoal                     bool
	decision                    *StrategyDecision
	tactic                      *TacticalDecision
	elevator                    *elevatorRide
	bridgeLink                  *bridgeLink
	probeTarget                 *quake.Vec3
	searchAttempt               *SearchAttempt
	probeAttempted              bool
	probeProgressFrame          int
	probeLastSelf               quake.Vec3
	lastSeenSelf                quake.Vec3
	lastSeenSelfKnown           bool
	searchApproachStarted       bool
	longSearch                  bool
	teammateSoundCue            *TeammateSoundCue
	teammateEvidence            *TeammateEvidence
	respawnRegroup              *respawnRegroup
	deathPoint                  *quake.Vec3
	machinegunBurst             machinegunBurst
	laserEvidence               map[quake.Vec3]*laserMemory
	base3KeyGunnerID            int
	cornerHistory               []quake.Vec3
	cornerEscapeTarget          quake.Vec3
	cornerEscapeStart           quake.Vec3
	cornerEscapeUntil           int
	cornerDetour                []quake.Vec3
	cornerDetourGoal            quake.Vec3
	cornerDetourUntil           int
	cornerDetourRoute           []quake.Waypoint
}

// setTestGroundEdgeGoal bypasses route selection only for the live edge fixture.
// The normal command path still decides whether the proposed step is safe.
func (p *Planner) setTestGroundEdgeGoal() {
	s := p.World.Snapshot
	if p.World.Map != "base1" || !s.OnGround || math.Abs(s.Self[0]+88) > 8 || math.Abs(s.Self[1]-40) > 8 {
		return
	}
	p.World.Goal = "follow_teammate"
	p.World.Navigation = "direct_clear"
	p.World.Route = nil
	p.goalPoint = quake.Vec3{s.Self[0], s.Self[1] - 200, s.Self[2]}
	p.hasGoal = true
	p.detourUntil = time.Time{}
}

// setTestDoorGoal exercises the normal command guard with a direct door approach.
func (p *Planner) setTestDoorGoal() {
	s := p.World.Snapshot
	if p.World.Map != "base2" || !s.OnGround || math.Abs(s.Self[0]-96) > 8 || math.Abs(s.Self[1]+300) > 8 {
		return
	}
	p.World.Goal = "follow_teammate"
	p.World.Navigation = "direct_clear"
	p.World.Route = nil
	p.goalPoint = quake.Vec3{96, -160, s.Self[2]}
	p.hasGoal = true
	p.detourUntil = time.Time{}
}

func (p *Planner) setTestDoorPassGoal() {
	s := p.World.Snapshot
	if p.World.Map != "base2" || !s.OnGround {
		return
	}
	p.World.Goal = "follow_teammate"
	p.World.Navigation = "direct_clear"
	p.World.Route = nil
	p.goalPoint = quake.Vec3{112, -800, s.Self[2]}
	p.hasGoal = true
	p.detourUntil = time.Time{}
}

// setTestButtonGoal exercises a touch-operated button through ordinary movement.
func (p *Planner) setTestButtonGoal() {
	s := p.World.Snapshot
	if p.World.Map != "base2" || !s.OnGround {
		return
	}
	button, action, ok := p.World.Geometry.ButtonForDoor(33)
	if !ok || action != "touch" {
		return
	}
	model, ok := p.World.Geometry.Model(button.Model)
	if !ok {
		return
	}
	p.World.Goal = "touch_button"
	p.World.Navigation = "direct_clear"
	p.World.Route = nil
	p.goalPoint = quake.Vec3{(model.Min[0] + model.Max[0]) / 2, model.Max[1] + 28, s.Self[2]}
	p.hasGoal = true
	p.detourUntil = time.Time{}
}

func (p *Planner) navigationNow(frame int) time.Time {
	if p.GameClock {
		return time.Unix(0, int64(frame)*int64(100*time.Millisecond))
	}
	return time.Now()
}

func (p *Planner) applyDecision(d StrategyDecision) {
	p.decision = &d
	log.Printf("system2 choice=%s latency=%dms reason=%q", d.Choice, d.LatencyMS, d.Reason)
}
func (p *Planner) applyTactic(d TacticalDecision) {
	p.tactic = &d
	log.Printf("system1 action=%s latency=%dms", d.Action, d.LatencyMS)
}

func (p *Planner) setMap(name, root string) {
	p.campaignAssetRoot = root
	if p.World.Map == name {
		return
	}
	p.World = World{Map: name, Navigation: "aas_missing", GeometryStatus: "unavailable"}
	p.laserEvidence = nil
	p.base3KeyGunnerID = 0
	p.campaignFinalBoss = campaignFinalBoss{}
	p.boss2Cover, p.boss2CoverRetry = nil, 0
	p.boss2RailDodge = boss2RailDodge{}
	p.boss2RiderUntil, p.boss2RiderSeen = 0, false
	p.Nav = nil
	p.cover = nil
	p.coverRetry = 0
	p.circleTarget, p.circleDirection = 0, 0
	p.button = nil
	p.deathFrame = 0
	p.healthActive = false
	p.exitPreparation = nil
	p.campaignDependency = nil
	p.ware1Cubes = ware1CubeProgress{}
	p.bunk1Warehouse = bunk1WarehouseProgress{}
	p.ware2Power = ware2PowerProgress{}
	p.jail1Turbine = jail1TurbineProgress{}
	p.jail1Gate = jail1GateProgress{}
	p.cellBlockOpen = false
	p.jail5WallPending = false
	p.jail1Alarm = false
	p.labPanels = labPanelState{}
	p.labReserve = labReserveSearch{}
	p.palace = campaignPalace{}
	p.pumps = PumpEvidence{}
	if name != "" && name != "jail2" && name != "jail3" && name != "jail4" && name != "jail5" {
		p.jail2YellowSwitchPressed = false
	}
	p.mintroStairsClimbed = false
	p.mine2Switches = [2]bool{}
	p.boss1Switches = [2]bool{}
	p.boss1UpperSwitches = [4]bool{}
	p.mine2LiftExited = false
	p.cool1Pumps = [2]bool{}
	p.mine3DrillTriggered = false
	p.mine3DrillObservedAt = 0
	p.mine4RailStarted = false
	p.mine4CartID, p.mine4CartConfirmedAt = 0, 0
	p.mine4DrillStartedAt, p.mine4DrillCleared = 0, false
	if name != "mine2" && name != "mine3" && name != "mine4" {
		p.mine3BridgeLowered = false
		p.mine3FuseGateOpen = false
	}
	p.fact2MachineryStopped = false
	p.fact2EntryLasersDisabled = false
	p.fact2EntryLiftRidden = false
	p.fact2EntryButtons = 0
	p.fact2FirstMachinePressedAt = 0
	p.fact1LasersDisabled = false
	p.fact1PipeOpened = false
	p.fact1PipeDescended = false
	p.fact1LavaBridgeCalledAt = 0
	p.fact1LavaBridgeCrossed = false
	p.fact1LavaDrained = false
	p.fact1LadderOpened = false
	p.fact1GalleryPlatformsCalled = false
	p.fact1GalleryReached = false
	p.fact1ExitBridgeApproached = false
	p.fact1ExitVatCrossed = false
	p.fact1BridgeAlignedAt = 0
	p.fact1BridgeSawUnaligned = false
	p.fact1PipeSubmergedAt = 0
	p.mine1OperationsStarted = false
	p.mine1BridgeDetour = nil
	p.bunk1AvoidLift = false
	p.bunk1ExplosiveCleared = false
	p.bunk1ForcefieldCleared = false
	p.bunk1PoolButtonPressed = false
	p.bunk1PoolSubmergedAt = 0
	p.bunk1SupplyUntil = 0
	p.airRecovery = campaignAirRecovery{}
	p.shoreExit = nil
	p.resetBunk1Ware1Traversal()
	p.campaignOpenedDoors = nil
	p.failedWalks = nil
	p.campaignDependencyRetry = 0
	p.campaignExitOverride, p.campaignExitBlock = 0, nil
	p.healthBanned = nil
	p.healthSearch = campaignHealthSearch{}
	p.dryLanding = nil
	p.base2GateKitMissing = false
	p.resources = nil
	p.pickup, p.pickupBanned, p.pickupNext = nil, nil, 0
	p.jump = nil
	p.cornerHistory = nil
	p.cornerEscapeUntil = 0
	p.cornerDetour = nil
	p.buttonCooldown = 0
	p.buttonEffects = nil
	p.failures = 0
	p.decision = nil
	p.tactic = nil
	p.route = nil
	p.routeIndex = 0
	p.routeKnown = false
	p.elevator = nil
	p.bridgeLink = nil
	p.respawnRegroup = nil
	p.deathPoint = nil
	p.probeTarget = nil
	p.searchAttempt = nil
	p.probeAttempted = false
	p.probeProgressFrame = 0
	p.lastSeenSelfKnown = false
	p.searchApproachStarted = false
	p.longSearch = false
	p.teammateSoundCue = nil
	p.teammateEvidence = nil
	p.observed = false
	p.lastProgress = time.Time{}
	p.detourUntil = time.Time{}
	p.detourSide = 200
	if name == "" {
		return
	}
	if !p.TestNoBSP {
		if info, e := quake.LoadMap(root, name); e == nil {
			if p.TestPartialBSP {
				info.Models = nil
			}
			p.World.Geometry = &info
			if info.MovementComplete() {
				p.World.GeometryStatus = "ready"
			} else {
				p.World.GeometryStatus = "incomplete"
			}
			log.Printf("map=%s BSP status=%s entities=%d brushes=%d", name, p.World.GeometryStatus, len(info.Entities), info.Brushes)
		} else {
			log.Printf("map=%s BSP unavailable: %v", name, e)
		}
	} else {
		log.Printf("map=%s BSP disabled by test fixture", name)
	}
	if p.TestNoAAS {
		log.Printf("map=%s AAS disabled by test fixture", name)
		return
	}
	paths := []string{filepath.Join(p.AASDir, name+".aas"), filepath.Join(root, "maps", name+".aas")}
	var n *quake.Navigator
	var e error
	for _, path := range paths {
		candidate, loadErr := quake.LoadAAS(path)
		if loadErr != nil {
			e = loadErr
			continue
		}
		edges := 0
		for _, list := range candidate.Edges {
			edges += len(list)
		}
		if edges == 0 {
			e = fmt.Errorf("AAS contains no traversable reaches: %s", path)
			continue
		}
		n = candidate
		break
	}
	if n == nil {
		log.Printf("map=%s AAS unavailable: %v", name, e)
		return
	}
	if p.Campaign && name == "base2" {
		removeBase2UnsupportedLedgeReaches(n, p.World.Geometry)
	}
	if p.Campaign && name == "power1" {
		removePower1BlockedKeyReach(n, p.World.Geometry)
	}
	if p.Campaign && name == "power2" {
		removePower2SealedPipeReaches(n, p.World.Geometry)
	}
	if p.Campaign && name == "bunk1" {
		removeBunk1BlockedWallReaches(n, p.World.Geometry)
	}
	if p.Campaign && name == "jail1" {
		removeJail1SealedPassage(n, p.World.Geometry)
	}
	p.Nav = n
	p.World.AASLoaded = true
	p.World.Areas = len(n.Areas)
	for _, edges := range n.Edges {
		p.World.Reachabilities += len(edges)
	}
	p.World.Navigation = "ready"
	log.Printf("map=%s AAS areas=%d reachabilities=%d", name, p.World.Areas, p.World.Reachabilities)
}
func (p *Planner) update(s quake.Snapshot, root string) {
	p.setMap(s.Map, root)
	p.observeCampaignHealthSearch(s)
	if p.campaignActive(s) {
		// Insane prisoners use monster models but the game treats them as
		// noncombatants. Their collision bodies still constrain movement.
		isPrisoner := func(e quake.Object) bool { return e.Class == "monster_insane" }
		if slices.ContainsFunc(s.Enemies, isPrisoner) {
			s.Enemies = slices.DeleteFunc(slices.Clone(s.Enemies), isPrisoner)
		}
	}
	p.World.ResourceYield = nil
	p.World.ResourceRisk = nil
	p.observeResources(s)
	if p.TestHideDoor53 && s.Map == "base2" {
		visible := make([]quake.Mover, 0, len(s.Movers))
		for _, mover := range s.Movers {
			if mover.Model != 53 {
				visible = append(visible, mover)
			}
		}
		s.Movers = visible
	}
	now := p.navigationNow(s.Frame)
	if p.testSetupHold {
		// Setup may place the actor/bot or move doors. Start release with a
		// route from the observed placement, without an artificial stuck jump.
		p.routeKnown = false
		p.lastSelf = s.Self
		p.lastProgress = now
		p.detourUntil = time.Time{}
		p.failures = 0
	}
	if p.World.Geometry.HasCollision() {
		for i := range s.Enemies {
			from, to := s.EyePoint(), s.Enemies[i].AimPoint()
			clear := p.World.Geometry.ClearShot(from, to) &&
				!p.World.Geometry.DoorShotBlocked(s.Movers, from, to) &&
				!p.World.Geometry.ObservedMoverShotBlocked(s.Movers, from, to)
			s.Enemies[i].ClearShot = &clear
		}
	}
	p.observeEnemyMotion(s)
	p.observeShotTeammateMotion(s)
	p.observeUrgentRetreat(s)
	previous := p.World.Snapshot
	p.observeLasers(previous, s)
	p.observeJail1Alarm(s)
	p.observeRespawnRegroup(previous, s)
	p.doorPrevious = previous
	if previous.Frame > 0 && !previous.OnGround && s.OnGround && p.elevator == nil && !p.routeOK {
		// AAS may have no route from an airborne area. Refresh it as soon
		// as a supported landing gives us a valid starting area again.
		p.routeKnown = false
	}
	if previous.Frame > 0 && previous.Health <= 0 && s.Health > 0 {
		p.bunk1StartSupplyWindow(s)
		p.fact2EntryLiftRidden = false
		p.fact1GalleryReached = false
		p.fact1ExitBridgeApproached = false
		p.fact1ExitVatCrossed = false
		p.mintroStairsClimbed = false
		p.mine2LiftExited = false
		if s.Map == "fact1" && !p.fact1LasersDisabled && s.Self[2] > -255 && s.Self[1] < 680 {
			// The upper doors stay closed until the laser switch is pressed
			// from inside. Re-enter through the pipe even if the lava is drained.
			p.fact1PipeDescended = false
			p.fact1LavaBridgeCalledAt = 0
			p.fact1LavaBridgeCrossed = false
			p.fact1BridgeAlignedAt = 0
			p.fact1BridgeSawUnaligned = false
			p.fact1PipeSubmergedAt = 0
		}
		p.deathFrame = 0
		p.bridgeLink = nil
		p.routeKnown = false
		p.jump = nil
		p.elevator = nil
		p.button = nil
		p.lastProgress = time.Time{}
		if p.Campaign && ware1CubeTrial(s) && p.ware1Cubes.fusePicked && !p.ware1Cubes.flagPicked {
			p.ware1Cubes.reentering = s.Self[0] < -1100 && s.Self[1] > -1120
			p.ware1Cubes.cubeContactKnown = false
			p.ware1Cubes.trainBankReached = false
			p.ware1Cubes.trackLadderClimbed = false
			p.ware1Cubes.storageHoistExited = false
			p.campaignDependency, p.campaignDependencyRetry = nil, 0
		}
		if s.Map == "bunk1" && p.campaignDestination == "ware1" && bunk1ReturnEnabled() && (p.bunk1CrateRoomReached || p.bunk1CrateLaneReached) {
			p.resetBunk1Ware1Traversal()
			p.campaignDependency, p.campaignDependencyRetry = nil, 0
		}
		if s.Map == "bunk1" && p.campaignDestination == "ware2" {
			p.bunk1Warehouse.liftExited = false
		}
		if s.Map == "ware2" {
			p.ware2Power.conveyorReached = false
		}
	}
	p.World.Snapshot = s
	s.Pickups = append([]quake.Object(nil), s.Pickups...)
	sort.Slice(s.Pickups, func(i, j int) bool {
		a, b := quake.Distance(s.Self, s.Pickups[i].Origin), quake.Distance(s.Self, s.Pickups[j].Origin)
		if a == b {
			return s.Pickups[i].ID < s.Pickups[j].ID
		}
		return a < b
	})
	// Drop the interaction before any early return from hidden-player search.
	p.validateButtonOwner(s)
	p.updateTeammateSoundCue(s)
	p.updateTeammateMotion(s)
	p.updateTeammateEvidence(previous, s)
	p.World.Updated = time.Now()
	if p.decision != nil && time.Since(p.decision.At) < 8*time.Second {
		p.World.Strategy = p.decision
	} else {
		p.World.Strategy = nil
	}
	if p.tactic != nil && time.Since(p.tactic.At) < 3*time.Second && p.tactic.current(s) {
		p.World.Tactic = p.tactic
	} else {
		p.World.Tactic = nil
	}
	previousGoal := p.World.Goal
	p.World.Goal = "wait_for_teammate"
	p.World.SearchTarget = nil
	p.World.SearchAttempt = nil
	p.World.SearchRoute = nil
	p.World.Route = nil
	p.World.Elevator = ""
	p.hasGoal = false
	searching := false
	regrouping := false
	standalonePickup := false
	campaign := p.campaignActive(s)
	p.World.Campaign = nil
	if p.testCombatOnly {
		// Isolated combat recipes have no level-exit objective. Retain all
		// observed geometry/enemies/items, but avoid full-map route searches
		// during setup, combat, and diagnostic frames after a first-life end.
		p.World.Goal = "combat_fixture"
		p.World.Navigation = "combat_fixture"
		p.routeKnown = false
		return
	}
	goal := quake.Vec3{}
	if campaign {
		var ok bool
		goal, ok = p.campaignGoal(s)
		if !ok {
			p.World.Goal = "wait_for_campaign_goal"
			p.routeKnown = false
			return
		}
		p.World.Goal = "reach_level_exit"
	} else if s.Teammate == nil {
		searchGoal, ok := p.respawnRegroupGoal(s)
		searchKind := "regroup_after_respawn"
		regrouping = ok
		if !ok {
			p.elevator = nil
			searchGoal, searchKind, ok = p.hiddenTeammateGoal(s)
		}
		p.World.SearchAttempt = p.searchAttempt
		if !ok {
			searchGoal, ok = p.pickupGoal(s)
			if !ok {
				p.routeKnown = false
				return
			}
			standalonePickup = true
			searchKind = "collect_item"
		}
		searching = !standalonePickup
		goal = searchGoal
		p.World.Goal = searchKind
		if searching {
			p.World.SearchTarget = &searchGoal
		}
		if previousGoal != searchKind {
			p.routeKnown = false
		}
	} else {
		if p.searchAttempt != nil && p.searchAttempt.State == "completed" && p.searchAttempt.EndFrame < s.Frame {
			p.searchAttempt = nil
		}
		p.finishSearchAttempt(s.Frame, "reacquired")
		p.World.SearchAttempt = p.searchAttempt
		p.probeTarget = nil
		p.probeAttempted = false
		p.searchApproachStarted = false
		p.longSearch = false
		p.lastSeenSelf = s.Self
		p.lastSeenSelfKnown = true
		if previousGoal == "search_last_seen" || previousGoal == "probe_last_seen" || previousGoal == "wait_for_teammate" || previousGoal == "regroup_after_respawn" {
			p.routeKnown = false
		}
	}
	if s.Teammate != nil && !campaign {
		goal = *s.Teammate
	}
	campaignPoint := goal
	p.hasGoal = true
	finalEscape := campaign && p.World.Campaign != nil && p.World.Campaign.State == "boss2_escape_pod" && len(s.Enemies) == 0
	// The gate cab departs automatically and has no call button above.
	// Resume the health search after the return ride.
	gateRide := campaign && s.Map == "jail1" && p.World.Campaign != nil && p.World.Campaign.State == "descend_jail1_gate_lift"
	deferPickups := finalEscape || gateRide || campaign && p.ware2LowerExitButtonBeforePickups(s)
	seekHealth := s.Health < 45 || p.preparingForExit(s)
	continueHealth := campaign && p.healthActive && s.Health > 0 && s.Health < 75 && s.Teammate == nil &&
		!p.exitPreparationDone() && !campaignConfirmedThreat(s)
	if !deferPickups && !searching && (seekHealth || continueHealth) {
		// The exit radius starts an attempt. Do not cancel the accepted
		// kit every time a step toward it crosses that radius. The usual
		// progress budget still expires and no new kit is acquired outside.
		if health, ok := p.healthGoal(s); ok && (seekHealth || health == p.healthTarget) {
			goal = health
			p.World.Goal = "recover_health"
		}
	}
	if searching { /* the last known point is a search target, not a visible teammate */
	} else if p.World.Goal == "recover_health" || standalonePickup || campaign { /* keep resource/campaign objective */
	} else if quake.Horizontal(s.Self, goal) < followStandOff && math.Abs(s.Self[2]-goal[2]) < 40 && !p.bridgeNeedsApproach(goal) && !p.bridgeLinkNeedsExit() {
		p.World.Goal = "cover_teammate"
	} else {
		p.World.Goal = "follow_teammate"
	}
	if !searching && !standalonePickup && !campaign && p.World.Strategy != nil {
		switch p.World.Strategy.Choice {
		case "recover":
			if health, ok := p.healthGoal(s); ok {
				goal = health
				p.World.Goal = "recover_health"
			}
		case "engage":
			for _, enemy := range s.Enemies {
				if enemy.ClearShot != nil && *enemy.ClearShot {
					p.World.Goal = "engage_enemy"
					break
				}
			}
		case "reposition":
			if p.World.Goal != "recover_health" {
				p.World.Goal = "follow_teammate"
			}
		}
	}
	if !deferPickups && !searching && !standalonePickup && p.World.Tactic != nil && p.World.Tactic.Action == "recover" {
		if health, ok := p.healthGoal(s); ok {
			goal = health
			p.World.Goal = "recover_health"
		}
	}
	if !deferPickups {
		goal = p.budgetHealthGoal(s, goal)
	}
	if point, ok := p.bunk1PitExitGoal(s, goal, campaignPoint); ok {
		goal = point
	}
	if !deferPickups {
		if item, ok := p.pickupGoal(s); ok {
			goal = item
			p.World.Goal = "collect_item"
		}
	}
	if campaign && p.exitPreparation != nil && p.exitPreparation.State == "collecting" && p.World.Goal == "reach_level_exit" {
		p.exitPreparation.State = "no_safe_resources"
	}
	if previousGoal != p.World.Goal {
		// A stalled health/search task is not evidence that the new follow
		// route is stuck. Inheriting that timer immediately launches a detour
		// jump, which can throw the bot off the stairs before it tries the route.
		p.lastProgress = now
		p.lastSelf = s.Self
		p.detourUntil = time.Time{}
		p.failures = 0
	}
	if point, ok := p.bunk1SupershotgunGoal(s); ok {
		goal = point
	}
	if point, ok := p.bunk1CrateRoomGoal(s); ok {
		goal = point
	}
	p.goalPoint = goal
	p.refreshFailedWalks(s, goal)
	// A button is a subtask of following this player, not an override for a
	// newly selected health objective or an already restored close contact.
	if p.World.Goal != "follow_teammate" && p.World.Goal != "reach_level_exit" {
		p.cancelButtonTask(s.Frame)
		if p.bridgeLink != nil {
			p.bridgeLink = nil
			p.routeKnown = false
		}
	}
	if p.Nav == nil {
		if p.World.Geometry.HasCollision() && quake.Horizontal(s.Self, goal) < 256 && math.Abs(s.Self[2]-goal[2]) < 40 {
			from, to := s.Self, goal
			from[2] += 18
			to[2] += 18
			if p.World.Geometry.ClearShot(from, to) {
				p.World.Navigation = "direct_clear"
			}
		}
		return
	}
	teleported := p.observed && quake.Horizontal(s.Self, p.lastObserved) > 256
	if teleported {
		p.bridgeLink = nil
		p.routeKnown = false
	}
	p.lastObserved = s.Self
	p.observed = true
	if campaign && p.World.Goal == "reach_level_exit" && p.elevator != nil {
		if route, landed := p.securityUpperLiftLandingRoute(s, p.elevator); landed {
			p.completeElevator(quake.UserCmd{}, p.elevator, s)
			p.route, p.routeOK, p.routeIndex = route, true, 0
			p.routeAt = now
		}
	}
	goalChanged := p.elevator == nil && (quake.Horizontal(goal, p.target) > 80 || math.Abs(goal[2]-p.target[2]) > 32)
	if p.elevator != nil && teleported {
		p.elevator = nil
		p.routeKnown = false
	}
	if p.elevator != nil && s.Frame%10 == 0 && p.mayLeaveElevatorForBridge() {
		if r, _, ok := p.deployedBridgeRoute(); ok && routeLength(s.Self, r, goal) < routeLength(s.Self, p.route[p.routeIndex:], goal) {
			p.routeKnown = false
		}
	}
	if !p.routeKnown || goalChanged && p.bridgeLink == nil || p.elevator == nil && p.bridgeLink == nil && now.Sub(p.routeAt) > 4*time.Second || teleported || campaign && !p.routeOK && s.OnGround && s.Frame%10 == 0 {
		// A ride owns the board/exit pair of this route. A replacement route
		// must not inherit its state or suppress subsequent route refreshes.
		p.elevator = nil
		p.routeAt = now
		p.target = goal
		p.routeIndex = 0
		if searching && !regrouping {
			p.route, p.routeOK = p.Nav.SearchRoute(s.Self, goal)
			if !p.routeOK {
				// Retain diagnostics for a graph path requiring forbidden travel;
				// the search-policy check below still prevents its execution.
				p.route, p.routeOK = p.Nav.Route(s.Self, goal)
			}
		} else if campaign && p.campaignUnitTrip != nil {
			p.route, p.routeOK = p.campaignDependencyNavigator(s).Route(s.Self, goal)
		} else if campaign && p.campaignDependency != nil {
			p.route, p.routeOK = p.campaignDependencyRoute(s, goal)
		} else if campaign && p.campaignExitOverride != 0 {
			nav := p.campaignDependencyNavigator(s)
			p.route, p.routeOK = p.campaignWalkRoute(nav, s, goal)
			if !p.routeOK && s.OnGround {
				// A respawn can start outside the connected AAS. Rejoin
				// using the same closed-door filter as the exit route.
				probe := *p
				probe.Nav = nav
				p.route, p.routeOK = probe.regroupEntryRoute(s, goal)
			}
		} else if campaign && s.Map == "city2" && (goal == computerGreenPanel || goal == computerFieldPanel) && p.World.Goal == "reach_level_exit" && !p.palace.GreenOpened {
			// The shortest way to the panel goes through its own closed door.
			blockers := []quake.Mover{{Model: 93}, {Model: 94}}
			if goal == computerFieldPanel {
				for _, id := range []int{32, 106, 132} {
					blockers = append(blockers, quake.Mover{Model: id})
				}
			}
			nav := p.campaignNavigatorAvoiding(blockers, 0)
			p.route, p.routeOK = p.campaignWalkRoute(nav, s, goal)
		} else if campaign && s.Map == "fact1" && p.campaignDestination == "fact2" && p.World.Goal == "reach_level_exit" {
			p.route, p.routeOK = p.fact1HazardDetour(s, goal)
		} else if campaign && s.Map == "mine1" && p.World.Goal == "reach_level_exit" {
			p.route, p.routeOK = p.mine1BridgeNavigator(s).Route(s.Self, goal)
		} else {
			p.route, p.routeOK = p.campaignOpenedRoute(s, goal)
			if !p.routeOK {
				p.route, p.routeOK = p.directCrouchRoute(s, goal)
			}
			if !p.routeOK {
				p.route, p.routeOK = p.bridgeRoute()
			}
			if !p.routeOK {
				p.route, p.routeOK = p.ware1CubeRoute(s, goal)
			}
			if !p.routeOK {
				p.route, p.routeOK = p.campaignWalkRoute(p.Nav, s, goal)
			}
			// A visible player can take priority immediately after spawning,
			// while the spawn area still lacks outgoing AAS links.
			if !p.routeOK && (regrouping || p.World.Goal == "follow_teammate" || campaign) {
				p.route, p.routeOK = p.regroupEntryRoute(s, goal)
			}
			if !p.routeOK {
				p.route, p.routeOK = p.localFlatRoute(s, goal)
			}
		}
		p.routeKnown = true
		p.bridgeLink = nil
		if r, task, ok := p.deployedBridgeRoute(); ok && (!p.routeOK || routeLength(s.Self, r, goal) < routeLength(s.Self, p.route, goal)) {
			p.route, p.routeOK, p.bridgeLink = r, true, task
		}
		if p.routeOK && p.bridgeLink == nil && p.campaignDependency == nil {
			if route, ok := p.bunk1RouteAroundClosedHatch(s, goal, p.route, p.Nav); ok {
				p.route = route
			}
		}
	}
	if p.routeOK {
		for p.routeIndex < len(p.route) && p.route[p.routeIndex].Kind != 11 && quake.Horizontal(s.Self, p.route[p.routeIndex].Position) <= 10 {
			if p.bunk1BypassJump(p.route[p.routeIndex:]) {
				break
			}
			// Keep the walk-off entry/landing pair until the descent happens.
			// Consuming the entry by XY alone prevents the drop skill from
			// validating its landing and leaves a lone lower waypoint.
			if p.route[p.routeIndex].Kind == 7 && p.routeIndex+1 < len(p.route) && p.route[p.routeIndex+1].Kind == 7 && s.Self[2]-p.route[p.routeIndex+1].Position[2] > 24 {
				break
			}
			// Walking reaches can climb successive 16-unit steps. Being
			// horizontally close does not mean the bot has climbed one.
			// On a descent the bot may already be supported above the AAS
			// sample by a lift, so retain the wider downward tolerance.
			if p.route[p.routeIndex].Kind == 2 && p.route[p.routeIndex].Position[2]-s.Self[2] > 2 ||
				math.Abs(s.Self[2]-p.route[p.routeIndex].Position[2]) > 64 {
				break
			}
			p.routeIndex++
		}
	}
	routeOK := p.routeOK
	if searching && !regrouping {
		maxTravel := 640.0
		if p.World.Goal == "probe_last_seen" {
			maxTravel = 320
		} else if p.longSearch {
			maxTravel = 1400
		}
		check := &SearchRouteCheck{FromArea: p.Nav.AreaFor(s.Self), ToArea: p.Nav.AreaFor(goal), GraphRouteFound: p.routeOK, Limit: maxTravel, Reason: "route_missing"}
		if p.routeOK {
			travel, reason := checkSearchRoute(p.route[p.routeIndex:], s.Self, goal, maxTravel)
			if p.longSearch && reason == "ready" {
				for _, wp := range p.route[p.routeIndex:] {
					if wp.Kind != 2 && wp.Kind != 3 {
						reason = "requires_nonwalking_transition"
						break
					}
				}
			}
			check.Travel, check.Reason = &travel, reason
			routeOK = reason == "ready"
		}
		p.World.SearchRoute = check
	}
	if searching && p.World.Goal == "probe_last_seen" && !routeOK {
		p.finishSearchAttempt(s.Frame, "route_unavailable")
		p.probeTarget = nil
		p.World.SearchAttempt = p.searchAttempt
		p.World.SearchTarget = nil
		p.World.Goal = "wait_for_teammate"
		p.World.Navigation = "unreachable"
		p.hasGoal = false
		return
	}
	if routeOK {
		p.World.Route = p.route[p.routeIndex:]
		p.World.Navigation = "ready"
	} else {
		p.World.Navigation = "unreachable"
	}
	if p.elevator != nil {
		p.World.Elevator = p.elevator.stage
	}
	if quake.Horizontal(s.Self, p.lastSelf) > 12 {
		p.lastProgress = now
		p.lastSelf = s.Self
		p.failures = 0
	} else if p.lastProgress.IsZero() {
		p.lastProgress = now
		p.lastSelf = s.Self
	}
	if p.elevator == nil && p.button == nil && p.World.Goal == "follow_teammate" && now.Sub(p.lastProgress) > 2500*time.Millisecond && now.After(p.detourUntil) {
		p.failures++
		p.detourSide = -p.detourSide
		p.detourUntil = now.Add(800 * time.Millisecond)
		p.lastProgress = now
		p.routeKnown = false
		log.Printf("navigation stuck map=%s self=%v failures=%d", s.Map, s.Self, p.failures)
	}
	if !searching && p.World.Navigation == "unreachable" && p.World.Geometry.HasCollision() && quake.Horizontal(s.Self, goal) < 256 && math.Abs(s.Self[2]-goal[2]) < 40 {
		from, to := s.Self, goal
		from[2] += 18
		to[2] += 18
		if p.World.Geometry.ClearShot(from, to) {
			p.World.Navigation = "direct_clear"
		}
	}
}
func (p *Planner) command(prev quake.UserCmd) quake.UserCmd {
	return p.commandAt(prev, time.Now())
}

func (p *Planner) commandAt(prev quake.UserCmd, now time.Time) (result quake.UserCmd) {
	cmd := quake.UserCmd{Yaw: prev.Yaw, Msec: 50}
	p.World.Command = CommandDecision{MoveSource: "none", AimSource: "none"}
	p.World.Jump = nil
	s := p.World.Snapshot
	defer func() {
		p.World.Command.proposedCommand = result
		result = p.guardBoltTeammate(s, p.guardBarrelShot(s, p.guardHandGrenade(s, p.limitMachinegunBurst(s, p.limitLaserMovement(s, result)))))
	}()
	if !isRailgun(s.Weapon) || s.Health <= 0 {
		p.railAim = railAim{}
	}
	if p.World.Map == "" || s.Frame == 0 {
		p.World.Command.LimitReason = "no_frame"
		return cmd
	}
	if p.World.Updated.IsZero() || now.Sub(p.World.Updated) > 300*time.Millisecond {
		p.World.Command.LimitReason = "stale_observation"
		return cmd
	}
	if s.Health <= 0 {
		p.jump = nil
		if p.deathFrame == 0 || s.Frame < p.deathFrame {
			p.deathFrame = s.Frame
		}
		p.World.Command.LimitReason = "respawn_wait"
		if age := s.Frame - p.deathFrame; age >= 10 && age%5 == 0 {
			cmd.Buttons = 1
			p.World.Command.LimitReason = "respawn_request"
		}
		return cmd
	}
	if p.World.GeometryStatus == "unavailable" || p.World.GeometryStatus == "incomplete" {
		p.World.Command.LimitReason = "bsp_" + p.World.GeometryStatus
		p.World.Command.MoveLimitReason = p.World.Command.LimitReason
		return cmd
	}
	if move, active := p.bunk1HealthLedgeRejoin(s, cmd); active {
		return move
	}
	if p.World.Goal == "recover_health" {
		if move, active := p.bunk1WallCrateBypass(s, cmd); active {
			return move
		}
	}
	if move, active := p.bunk1SpawnLiftRejoin(s, cmd); active {
		return move
	}
	if s.Map == "hangar1" || s.Map == "lab" {
		if move, active := p.hangarTravelMove(s, cmd); active {
			return move
		}
	}
	if move, active := p.prisonReaderMove(s, cmd); active {
		return move
	}
	if move, active := p.campaignFinalPanelMove(s, cmd); active {
		return move
	}
	if move, active := p.campaignPumpPanelMove(s, cmd); active {
		return move
	}
	if move, active := p.power1StairMove(s, cmd); active {
		return move
	}
	if move, active := p.power1RedKeyGateApproach(s, cmd); active {
		return move
	}
	if move, active := p.power2CoolingStairMove(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1ReturnLiftCommand(s, cmd); active {
		return move
	}
	if move, active := p.bunk1PitShelfDescent(s, cmd); active {
		return move
	}
	if move, active := p.bunk1MainLiftRejoin(s, cmd, false); active {
		return move
	}
	if p.elevator == nil {
		if move, active := p.bunk1MainLiftLowerApproach(s, cmd, false); active {
			return move
		}
	}
	if move, active := p.bunk1SideHallRejoin(s, cmd); active {
		return move
	}
	if move, active := p.bunk1UpperKitJump(s, cmd); active {
		return move
	}
	if move, active := p.bunk1BridgeLipRejoin(s, cmd); active {
		return move
	}
	if move, active := p.bunk1BridgeEntryCommand(s, cmd); active {
		return move
	}
	if move, active := p.bunk1BridgeEdgeRejoin(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1BridgeTraverse(s, cmd); active {
		return move
	}
	if move, active := p.bunk1ForcefieldCross(s, cmd); active {
		return move
	}
	if move, active := p.bunk1RejoinCrateLane(s, cmd); active {
		return move
	}
	if move, active := p.bunk1CrateWalkDown(s, cmd); active {
		return move
	}
	if move, active := p.bunk1BoardCrateLiftFromRecess(s, cmd); active {
		return move
	}
	if move, active := p.bunk1DescentCommand(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1LavaBridgeCommand(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1LeaveDescentGallery(s, cmd); active {
		return move
	}
	if move, active := p.bunk1RejoinPoolHall(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1PoolApproachLedgeJump(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1PoolApproachRampRejoin(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1PoolLandingEgress(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1PoolCrateCommand(s, cmd); active {
		return move
	}
	if move, active := p.bunk1PoolBreathe(s, cmd); active {
		return move
	}
	if move, active := p.bunk1PoolRimEntry(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1PoolSwimCommand(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1PoolNorthShelfJump(s, cmd); active {
		return move
	}
	if move, active := p.bunk1PoolShelfRejoin(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1PoolUpperShelfRejoin(s, cmd); active {
		return move
	}
	if move, active := p.bunk1PoolStepCommand(s, cmd, false); active {
		return move
	}
	if move, active := p.bunk1PoolLiftCommand(s, cmd, false); active {
		return move
	}
	if move, active := p.ware1TrackJumpCommand(s, cmd); active {
		return move
	}
	if move, active := p.ware2CargoStairWalk(s, cmd); active {
		return move
	}
	if move, active := p.bunk1EastShelfApproach(s, cmd); active {
		return move
	}
	p.planBunk1EastShelfWalkOff(s)
	p.planBunk1NorthLiftDescent(s)
	p.planBunk1CrateDeckRejoin(s)
	p.planBase3SouthDeckDescent(s)
	p.planPower1ReactorShaft()
	if move, ok := p.ware1StoragePitRimDrop(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1GalleryRampWalk(s, cmd); ok {
		return move
	}
	if flight, active := p.jumpCommand(cmd); active {
		return flight
	}
	if probe, active := p.campaignUnitProbeCommand(s, cmd); active {
		return probe
	}
	if move, ok := p.bunk1LeaveCrateLift(s, cmd, false); ok {
		return move
	}
	if p.elevator != nil && p.routeIndex < len(p.route) && p.route[p.routeIndex].ElevatorPhase == "board" {
		cmd = p.elevatorCommand(cmd, p.route[p.routeIndex])
		p.World.Command = CommandDecision{MoveSource: "elevator", AimSource: "elevator", Skill: "elevator", LimitReason: p.World.Elevator}
		return cmd
	}
	tactic := ""
	if p.World.Tactic != nil {
		tactic = p.World.Tactic.Action
	}
	intent := combatIntent(p.World)
	p.World.Command.CombatIntent = intent
	if intent != nil && intent.Action == "engage" && (tactic == "follow" || tactic == "recover") {
		// A route decision made before this threat/resource change is no
		// longer permission to turn away from the current visible enemy.
		tactic = ""
	}
	if intent != nil && intent.Action == "recover" {
		tactic = "recover" // Resource travel outranks an older stationary attack.
	}
	if tactic == "hold" {
		p.World.Command.LimitReason = "tactic_hold"
		return cmd
	}
	if p.button == nil {
		p.button = p.bunk1ForcefieldButton(s)
	}
	if s.Map == "mintro" {
		if p.button != nil && p.button.buttonModel == 33 && mintroStairsReady(s) {
			p.button = nil
		}
		if p.button == nil {
			p.button = p.mintroStairButton(s)
		}
	}
	p.applyButtonTask(s)
	if shot, active := p.buttonShotCommand(s, prev, cmd); active {
		return shot
	}
	var enemy *quake.Object
	best := math.Inf(1)
	for i := range s.Enemies {
		// Rank only confirmed lines of fire. A nearer enemy behind a wall
		// must not hide a farther visible target from combat arbitration.
		if s.Enemies[i].ClearShot == nil || !*s.Enemies[i].ClearShot {
			continue
		}
		d := quake.Distance(s.Self, s.Enemies[i].Origin)
		if d < best {
			best = d
			enemy = &s.Enemies[i]
		}
	}
	combatRange := 650.0
	if isRailgun(s.Weapon) {
		combatRange = 1000
	}
	routeFire := intent != nil && intent.Action == "recover"
	if p.World.Goal != "search_last_seen" && p.World.Goal != "probe_last_seen" && p.World.Goal != "touch_button" && p.World.Goal != "approach_button" && (tactic != "follow" && tactic != "recover" || routeFire) && enemy != nil && best < combatRange && (s.Ammo > 0 || strings.Contains(strings.ToLower(s.Weapon), "blast")) && enemy.ClearShot != nil && *enemy.ClearShot {
		from, to := s.EyePoint(), enemy.AimPoint()
		to, leadSeconds := p.projectileAim(s, *enemy)
		p.World.Command.AimPoint = &to
		p.World.Command.AimEntity = enemy.ID
		p.World.Command.LeadSeconds = leadSeconds
		safetyEnd := to
		if isRailgun(s.Weapon) {
			safetyEnd = railEnd(from, to)
		}
		if s.Teammate != nil && teammateBlocksShot(from, safetyEnd, *s.Teammate) {
			p.World.Command.LimitReason = "friendly_line_of_fire"
			p.railAim = railAim{}
		} else if p.teammateEntersProjectile(s, from, to) {
			p.World.Command.LimitReason = "friendly_projectile_crossing"
		} else {
			cmd.Yaw = quake.YawTo(from, to, s.DeltaAngles[1])
			cmd.Pitch = quake.PitchTo(from, to, s.DeltaAngles[0])
			p.World.Command.AimSource = "enemy"
			ready := true
			if isRailgun(s.Weapon) {
				cmd, ready = p.railCommand(s, *enemy, prev, cmd)
				if !ready {
					p.World.Command.LimitReason = "rail_aim_settling"
				}
			}
			if ready {
				cmd.Buttons = 1
			}
		}
	}
	if yield, ok := p.playerYieldCommand(s, cmd); ok {
		return yield
	}
	profile := combatSpacing(s)
	if evaded, ok := p.combatGrenadeEvade(cmd, profile, p.World.Command.AimSource == "enemy"); ok {
		return evaded
	}
	if covered, ok := p.combatCoverCommand(s, cmd, tactic); ok {
		return covered
	}
	p.World.Command.CombatSpacing = profile
	if p.cornerEscape != nil && p.cornerEscape.threatFloors != nil && p.jump == nil && p.elevator == nil && p.button == nil {
		found := false
		for _, observed := range s.Enemies {
			if observed.ID == p.cornerEscape.target && observed.Class == "monster_parasite" && observed.ClearShot != nil && *observed.ClearShot {
				found = true
				if escaped, ok := p.continueCornerEscape(cmd, profile, observed); ok {
					return escaped
				}
				break
			}
		}
		if !found {
			p.cornerEscape = nil
		}
	}
	if tactic == "circle" {
		return p.combatCircle(cmd)
	}
	// An isolated fixture suppresses level-exit route searches, not short
	// observed combat spacing. Otherwise its rules teacher silently stands
	// through close threats despite the ordinary retreat controller being ready.
	spacingGoal := s.Teammate != nil && (p.World.Goal == "cover_teammate" || p.World.Goal == "follow_teammate") && quake.Distance(s.Self, *s.Teammate) <= combatLeash(profile) || p.campaignActive(s) && p.World.Goal == "reach_level_exit" || p.testCombatOnly && p.World.Goal == "combat_fixture"
	if spacingGoal && profile != nil && profile.Distance < profile.Minimum+32 && (tactic == "" || tactic == "attack" || tactic == "retreat") {
		if profile.NeedSpace {
			return p.combatRetreat(cmd, profile)
		}
		p.World.Command.MoveLimitReason = "combat_spacing_hold"
		return cmd
	}
	if tactic == "attack" {
		if p.World.Command.LimitReason == "" {
			p.World.Command.LimitReason = "tactic_" + tactic + "_stationary"
		}
		return cmd
	}
	if intent != nil && intent.Action == "engage" {
		// Keep firing while the model is pending or its combat target was
		// lost. A current replacement threat still interrupts exit travel.
		// Close-range spacing/retreat and verified cover/circle ran above.
		p.World.Command.MoveLimitReason = "campaign_combat_hold"
		return cmd
	}
	if exit, active := p.platformExitCommand(cmd); active {
		return exit
	}
	if bridge, active := p.bridgeCommand(cmd); active {
		return bridge
	}
	if bridge, active := p.bridgeLinkCommand(cmd); active {
		return bridge
	}
	if move, ok := p.mintroSouthLedgeDescent(s, cmd); ok {
		return move
	}
	if move, ok := p.mintroUpperGalleryDescent(s, cmd); ok {
		return move
	}
	if move, ok := p.mintroExitRamp(s, cmd); ok {
		return move
	}
	if move, ok := p.mine1OperationsDetourRamp(s, cmd); ok {
		return move
	}
	if move, ok := p.mine1ExitApproach(s, cmd); ok {
		return move
	}
	if move, ok := p.mine2EntryLedge(s, cmd); ok {
		return move
	}
	if move, ok := p.mine2EastGalleryStairs(s, cmd); ok {
		return move
	}
	if move, ok := p.mine2LowerGalleryLip(s, cmd); ok {
		return move
	}
	if move, ok := p.mine2GalleryRampDescent(s, cmd); ok {
		return move
	}
	if move, ok := p.mine3EntryLip(s, cmd); ok {
		return move
	}
	if move, ok := p.mine3BridgeStairDescent(s, cmd); ok {
		return move
	}
	if detour, ok := p.cornerDetourCommand(s, cmd); ok {
		return detour
	}
	if move, ok := p.base3KeyHallCorner(s, cmd); ok {
		return move
	}
	if move, ok := p.base3KeyShallowWater(s, cmd); ok {
		return move
	}
	if move, ok := p.rejoinBase3UnderStairs(s, cmd); ok {
		return move
	}
	if move, ok := p.rejoinBase3KeyDeck(s, cmd); ok {
		return move
	}
	if move, ok := p.rejoinBase3EastKeyShelf(s, cmd); ok {
		return move
	}
	if move, ok := p.leaveBase3KeyPlatform(s, cmd); ok {
		return move
	}
	if move, ok := p.leaveBase3ReturnLift(s, cmd); ok {
		return move
	}
	if move, ok := p.rejoinBase3KeyGateRamp(s, cmd); ok {
		return move
	}
	if move, ok := p.base3KeyGateDescent(s, cmd); ok {
		return move
	}
	if move, ok := p.base3GateGalleryRejoin(s, cmd); ok {
		return move
	}
	if move, ok := p.base3KeyGalleryWallStep(s, cmd); ok {
		return move
	}
	if move, ok := p.rejoinBase3ExitLedge(s, cmd); ok {
		return move
	}
	if move, ok := p.skirtBase3ExitCrate(s, cmd); ok {
		return move
	}
	if move, ok := p.base2ShuttleStep(s, cmd); ok {
		return move
	}
	if move, ok := p.base2LeaveWestJumpLedge(s, cmd); ok {
		return move
	}
	if move, ok := p.bunk1WestCrateBypass(s, cmd, false); ok {
		return move
	}
	if move, ok := p.bunk1WestLedgeStep(s, cmd); ok {
		return move
	}
	if move, ok := p.stepBase2ExitFlap(s, cmd); ok {
		return move
	}
	if move, ok := p.jail1StepOverEntryDoor(s, cmd); ok {
		return move
	}
	if move, ok := p.jail2RedReturnCorner(s, cmd); ok {
		return move
	}
	if move, ok := p.jail2BlueKeyRamp(s, cmd, false); ok {
		return move
	}
	if move, ok := p.jail3GalleryCorner(s, cmd); ok {
		return move
	}
	if move, ok := p.jail3BypassInmate(s, cmd); ok {
		return move
	}
	if move, ok := p.securityReacquireSupertank(s, cmd); ok {
		return move
	}
	if move, ok := p.securityDescendHatchLadder(s, cmd); ok {
		return move
	}
	if move, ok := p.securityExitDeckWalk(s, cmd); ok {
		return move
	}
	if move, ok := p.base3KeyLedgeRejoin(s, cmd); ok {
		return move
	}
	if move, ok := p.mintroSouthCorridorMove(s, cmd); ok {
		return move
	}
	if move, ok := p.mintroGalleryDoorCorner(s, cmd); ok {
		return move
	}
	if move, ok := p.mintroStairWalk(s, cmd); ok {
		return move
	}
	if move, ok := p.boss1HangarMove(s, cmd); ok {
		return move
	}
	if move, ok := p.boss2RejoinArena(s, cmd, false); ok {
		return move
	}
	if move, ok := p.boss2RiderTransition(s, cmd); ok {
		return move
	}
	if move, ok := p.city1RejoinStreet(s, cmd, false); ok {
		return move
	}
	if move, ok := p.city1LeaveTrapLedge(s, cmd); ok {
		return move
	}
	if move, ok := p.mine2TouchMachinerySwitch(s, cmd); ok {
		return move
	}
	if move, ok := p.mine2RejoinFromLift(s, cmd); ok {
		return move
	}
	if move, ok := p.mine2LiftMove(s, cmd); ok {
		return move
	}
	if move, ok := p.mine3BridgeSlopeMove(s, cmd); ok {
		return move
	}
	if move, ok := p.mine3TouchFactoryButton(s, cmd); ok {
		return move
	}
	if move, ok := p.factoryExitButtonMove(s, cmd); ok {
		return move
	}
	if move, ok := p.fact2RideEntryLift(s, cmd); ok {
		return move
	}
	if move, ok := p.fact2LeaveFirstMachine(s, cmd); ok {
		return move
	}
	if move, ok := p.fact2CrossConveyor(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1ReturnWalkway(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1CrossUpperLaserDeck(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1CrossExitVat(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1LowerGalleryRejoin(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1GalleryPlatformRide(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1GalleryShelfDrop(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1GalleryWestBridge(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1GalleryCatwalk(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1EnterPipe(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1PipeShelfRejoin(s, cmd); ok {
		return move
	}
	if move, ok := p.fact1BridgeRampStep(s, cmd); ok {
		return move
	}
	if move, ok := p.mine1OperationsMove(s, cmd); ok {
		return move
	}
	if move, ok := p.base1ExitCrouchedTread(s, cmd); ok {
		return move
	}
	if move, ok := p.rejoinBase2LowerExit(s, cmd); ok {
		return move
	}
	if move, ok := p.rejoinBase2PoolHall(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1LeaveShortcutLift(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1CallLiftCorridor(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1FuseRampFoot(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1ClimbButtonCrateNose(s, cmd); ok {
		return move
	}
	if move, ok := p.touchWare1Fuse(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1BridgeButton(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1CubeConsoleCommand(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1RaisedCubeCommand(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1LeaveRaisedCube(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1TrackDrop(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1TrackNorthLip(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1TrackUnderpass(s, cmd, false); ok {
		return move
	}
	if move, ok := p.ware1LeaveTrackLadder(s, cmd, false); ok {
		return move
	}
	if move, ok := p.ware1TrackLadder(s, cmd, false); ok {
		return move
	}
	if move, ok := p.ware1TouchThirdCube(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1CubeVent(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1VentGrill(s, cmd, false); ok {
		return move
	}
	if move, ok := p.ware1StorageHatchButton(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1StorageHoistStair(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1StairDescent(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1StorageLowerLift(s, cmd, false); ok {
		return move
	}
	if move, ok := p.ware1StorageHoistButton(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1StorageCargoHoist(s, cmd, false); ok {
		return move
	}
	if move, ok := p.ware1ReturnStairs(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1CubeServiceStairs(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1ReturnDoorApproach(s, cmd); ok {
		return move
	}
	if move, ok := p.ware2NorthStairsMove(s, cmd, false); ok {
		return move
	}
	if move, ok := p.ware2LeaveUpperPowerLift(s, cmd); ok {
		return move
	}
	if move, ok := p.ware2DetentionLiftMove(s, cmd); ok {
		return move
	}
	if move, ok := p.ware2SouthRampMove(s, cmd, false); ok {
		return move
	}
	if move, ok := p.ware2ExitStairsMove(s, cmd); ok {
		return move
	}
	if p.planWare2ExitRampRiser(s) {
		move, _ := p.jumpCommand(cmd)
		return move
	}
	if shot, ok := p.ware2ShootExitCharge(s, cmd); ok {
		return shot
	}
	if move, ok := p.ware2VerifyWallApproach(s, cmd); ok {
		return move
	}
	if shot, ok := p.ware2BreakJumpApproach(s, prev, cmd); ok {
		return shot
	}
	if move, ok := p.ware2GapMove(s, cmd); ok {
		return move
	}
	if move, ok := p.ware2CargoDescent(s, cmd); ok {
		return move
	}
	if move, ok := p.ware2PowerConsoleMove(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1LeaveReturnAirlock(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1EastTrackStairRejoin(s, cmd); ok {
		return move
	}
	if move, ok := p.bunk1WarehouseLiftMove(s, cmd, false); ok {
		return move
	}
	if move, ok := p.bunk1TrainDismount(s, cmd); ok {
		return move
	}
	if move, ok := p.bunk1CrateDismount(s, cmd); ok {
		return move
	}
	if p.World.Goal == "reach_level_exit" && p.campaignDependency == nil {
		if d := p.ware1EastTrackDoorDependency(s); d != nil {
			p.campaignDependency = d
			p.routeKnown = false
			p.World.Command.LimitReason = "ware1_east_hatch_await_activation"
			return cmd
		}
	}
	if move, ok := p.fact1LiftGalleryJump(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1LowerDoorHop(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1ShaftHop(s, cmd); ok {
		return move
	}
	// On the short sill the AAS still points back to the corridor.
	// Do not arm a drop away from the cab while boarding or riding.
	if p.Campaign && s.Map == "lab" && p.World.Campaign != nil &&
		(p.World.Campaign.State == "ascend_lab_freight" || p.World.Campaign.State == "descend_lab_freight") {
		probe := cmd
		probe.Msec = 100
		if move, ok := p.labFreightMove(s, probe); ok {
			move.Msec = cmd.Msec
			return move
		}
	}
	if p.planBase2PoolWalkOff(s) || p.planFact1BridgeCrestDrop(s) || p.planFact1LaserLedgeDrop(s) || p.planBunk1WestCorridorRise(s) || p.planBunk1UpperKitReturn(s) || p.planBunk1SouthShelfJump(s) || p.planWare1CubeCrateDrop(s) ||
		p.planWare1WestPlatformExit(s) || p.planWare1BarrelDismount(s) || p.planWalkOff() ||
		p.planBunk1GalleryWalkOff(s) || p.planNearbyWalkOff() {
		flight, _ := p.jumpCommand(quake.UserCmd{Yaw: cmd.Yaw})
		return flight
	}
	if p.World.Goal != "reach_level_exit" && p.World.Goal != "follow_teammate" && p.World.Goal != "collect_item" && p.World.Goal != "recover_health" && p.World.Goal != "touch_button" && p.World.Goal != "approach_button" && p.World.Goal != "search_last_seen" && p.World.Goal != "probe_last_seen" && p.World.Goal != "regroup_after_respawn" || p.World.Navigation != "ready" && p.World.Navigation != "direct_clear" || !p.hasGoal {
		if p.World.Command.LimitReason == "" {
			p.World.Command.LimitReason = "no_movement_goal"
		}
		return cmd
	}
	if p.routeIndex < len(p.route) && p.route[p.routeIndex].ElevatorPhase == "board" {
		cmd = p.elevatorCommand(cmd, p.route[p.routeIndex])
		p.World.Command = CommandDecision{MoveSource: "elevator", AimSource: "elevator", Skill: "elevator", LimitReason: p.World.Elevator}
		return cmd
	}
	if move, ok := p.ware1ButtonLedgeRejoin(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1TrackLipRejoin(s, cmd); ok {
		return move
	}
	if move, ok := p.ware1ReleaseCrateJump(s, cmd); ok {
		return move
	}
	if move, ok := p.bunk1BypassJumpCommand(s, cmd); ok {
		return move
	}
	if s.Map == "base2" && (p.campaignDestination == "base3" || p.campaignDestination == "bunk1") &&
		p.planBase2ShuttleWestLedgeJump(s) {
		flight, _ := p.jumpCommand(cmd)
		return flight
	}
	target := p.goalPoint
	jump := false
	for _, wp := range p.World.Route {
		if quake.Horizontal(s.Self, wp.Position) > 10 || wp.Kind == 2 && wp.Position[2]-s.Self[2] > 2 || math.Abs(s.Self[2]-wp.Position[2]) > 64 {
			target = wp.Position
			jump = wp.Jump
			break
		}
	}
	if escape, ok := p.regroupCornerEscape(s); ok {
		target = escape
		jump = false
		p.World.Command.Skill = "route_corner_escape"
	}
	if move, ok := p.bunk1ClosedHatchRejoin(s, cmd); ok {
		return move
	}
	contactButton := p.button != nil && p.button.campaign && p.button.phase == "touch"
	if !contactButton && p.planBase3EntryWalkOff(s) {
		flight, _ := p.jumpCommand(cmd)
		return flight
	}
	if !contactButton && s.OnGround && len(p.World.Route) > 0 && p.World.Route[0].Kind == 7 && quake.Horizontal(s.Self, p.World.Route[0].Position) < 10 && p.planWalkOff() {
		flight, _ := p.jumpCommand(cmd)
		return flight
	}
	if !contactButton && quake.Horizontal(s.Self, target) < waypointArrivalRadius && target[2]-s.Self[2] <= 2 {
		if p.World.Command.LimitReason == "" {
			p.World.Command.LimitReason = "at_waypoint"
		}
		return cmd
	}
	moveSpeedLimit := 400.0
	if p.button != nil && p.button.campaign {
		moveSpeedLimit = 120
		if contactButton {
			moveSpeedLimit = 40
		}
	}
	// Brake before turns leading into a walk-off reach. The movement guard
	// checks the requested direction, but momentum survives a sharp turn.
	for i, wp := range p.World.Route {
		if wp.Kind == 11 {
			break
		}
		// A gap-jump approach can also contain kind 7. Brake only for
		// a paired downward reach; reducing jump run-up speed causes falls.
		if wp.Kind == 7 && i+1 < len(p.World.Route) && p.World.Route[i+1].Kind == 7 && wp.ToArea == p.World.Route[i+1].ToArea && wp.Position[2]-p.World.Route[i+1].Position[2] >= 24 && quake.Horizontal(s.Self, wp.Position) < 256 && math.Abs(s.Self[2]-wp.Position[2]) < 32 {
			moveSpeedLimit = 120
			break
		}
	}
	dx, dy := target[0]-s.Self[0], target[1]-s.Self[1]
	// Preserve a nearby rise until the native standing hull has climbed it.
	// A short checked step avoids skipping an 8-unit stair before a turn.
	if s.OnGround && len(p.World.Route) > 0 && p.World.Route[0].Kind == 2 &&
		target[2]-s.Self[2] > 2 && target[2]-s.Self[2] <= 18 &&
		quake.Horizontal(s.Self, target) <= 10 &&
		p.World.Geometry.GroundMoveHazardStep(p.Nav, s.Self, target[0]-s.Self[0], target[1]-s.Self[1], 8) == "" {
		moveSpeedLimit = 80
	}
	probeDistance := moveSpeedLimit / 10
	if moveSpeedLimit < 400 {
		probeDistance = math.Min(probeDistance, math.Hypot(dx, dy))
	}
	hazard := p.World.Geometry.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, probeDistance)
	if hazard == "no_ground_support" && p.campaignButtonStep(s, dx, dy, probeDistance) {
		hazard = ""
	}
	if hazard == "static_hull_blocked" && base3KeyRouteActive(p.World) && s.OnGround && len(p.World.Route) > 0 &&
		p.World.Route[0].ToArea == 490 && p.World.Route[0].Kind == 2 &&
		s.Self[0] > 1420 && s.Self[0] < 1490 && s.Self[1] > 1290 && s.Self[1] < 1370 && math.Abs(s.Self[2]+839.875) < 3 {
		move := worldMove(cmd, s, dx, dy, 80, cmd.Buttons&1 != 0)
		move.Up = -200
		probe := move
		probe.Msec = max(100, move.Msec)
		if p.ware1GroundMoveClear(s, probe, s.Movers) {
			p.World.Command.MoveSource = "base3_key_entry_crouch"
			return move
		}
	}
	if hazard == "static_hull_blocked" && s.Map == "base1" && p.campaignDestination == "base2" && s.OnGround &&
		len(p.World.Route) > 0 && p.World.Route[0].ToArea == 3053 && p.World.Route[0].Kind == 2 &&
		s.Self[0] >= -436 && s.Self[0] <= -416 && s.Self[1] > 8 && s.Self[1] <= 76 && math.Abs(s.Self[2]+15.875) < 2 {
		// Follow the low wall toward its opening before turning west.
		move := worldMove(cmd, s, 0, -1, 100, cmd.Buttons&1 != 0)
		probe := move
		probe.Msec = max(100, move.Msec)
		if p.ware1GroundMoveClear(s, probe, s.Movers) {
			p.World.Command.MoveSource = "base1_wall_exit_step"
			return move
		}
	}
	if hazard == "no_ground_support" && s.Map == "base2" && p.campaignDestination == "base3" && s.OnGround &&
		len(p.World.Route) > 0 && p.World.Route[0].ToArea == 1373 && p.World.Route[0].Kind == 2 &&
		s.Self[0] >= 144 && s.Self[0] <= 160 && s.Self[1] >= 174 && dy > 4 && dy <= 32 &&
		math.Abs(s.Self[2]-24.125) < 2 && p.World.Geometry.GroundMoveHazardStep(p.Nav, s.Self, 0, dy, 8) == "" {
		// Follow the supporting strip to the corner before turning west.
		dx, moveSpeedLimit, probeDistance, hazard = 0, 80, 8, ""
	}
	base2StairCorner := math.Abs(s.Self[0]+240) < 1 && s.Self[1] >= 558 && s.Self[1] <= 561 &&
		math.Abs(s.Self[2]+147.875) < 1 && dy > 0
	if (hazard == "static_hull_blocked" || base2StairCorner) && s.Map == "base2" &&
		(p.campaignDestination == "base3" || p.campaignDestination == "bunk1") && s.OnGround &&
		len(p.World.Route) > 0 && p.World.Route[0].ToArea == 1630 && p.World.Route[0].Kind == 2 &&
		quake.Horizontal(s.Self, target) < 32 && target[2]-s.Self[2] > 1 && target[2]-s.Self[2] <= 18 {
		move := worldMove(cmd, s, dx, dy, 80, cmd.Buttons&1 != 0)
		probe := move
		probe.Msec = max(100, move.Msec)
		clear := p.ware1StepUpClear(s, probe)
		if !clear && base2StairCorner {
			// A straight input is blocked at the end of the lower riser.
			// Approach the upper tread diagonally from its west side.
			move = worldMove(cmd, s, -dy, dy, 80, cmd.Buttons&1 != 0)
			probe = move
			probe.Msec = max(100, move.Msec)
			clear = p.ware1StepUpClear(s, probe)
		}
		if clear {
			p.World.Command.MoveSource = "base2_ramp_step"
			return move
		}
	}
	// At the measured base1 second rise, a full-speed tick skips beyond a
	// nearby grounded AAS walking reach. Other ramps must keep their existing
	// jump planning; taking short steps there can spoil a safe run-up.
	if s.OnGround && s.Map == "base1" && (hazard == "no_ground_support" || hazard == "static_hull_blocked") && len(p.World.Route) > 0 &&
		p.World.Route[0].Kind == 2 && (p.World.Route[0].ToArea == 2452 || p.World.Route[0].ToArea == 2453) &&
		target[2]-s.Self[2] > 0 && target[2]-s.Self[2] <= 18 &&
		quake.Horizontal(s.Self, target) <= 24 &&
		p.World.Geometry.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, 8) == "" {
		moveSpeedLimit, probeDistance = 80, 8
		hazard = ""
	}
	if s.OnGround && (hazard == "no_ground_support" || hazard == "static_hull_blocked" && (p.blockedDropApproach() || p.blockedRiseApproach())) {
		if move, ok := p.mine1ConveyorDescent(s, cmd, target); ok {
			return move
		}
		verified := p.planWalkOff()
		if !verified && hazard == "no_ground_support" && !p.lastProgress.IsZero() && now.Sub(p.lastProgress) >= 700*time.Millisecond && math.Hypot(s.SelfVelocity[0], s.SelfVelocity[1]) < 80 {
			// A controlled short descent is a recovery option after the
			// normal lift approach has genuinely stopped making progress.
			verified = p.planShortWalkDown()
		}
		if !verified && p.blockedRiseApproach() {
			verified = p.planRampJump()
		} else if !verified {
			verified = p.planGapJump()
		}
		if verified {
			flight, _ := p.jumpCommand(cmd)
			return flight
		}
		if hazard == "no_ground_support" {
			if move, ok := p.jail3SupportedStairStep(s, cmd, target); ok {
				return move
			}
			if move, ok := p.base2ExitStairStep(s, cmd); ok {
				return move
			}
			if move, ok := p.bunk1NorthRampStep(s, cmd, target); ok {
				return move
			}
			if move, ok := p.bunk1WestStairStep(s, cmd, target); ok {
				return move
			}
			if move, ok := p.mine1EntrySlope(s, cmd); ok {
				return move
			}
			p.World.Command.MoveLimitReason = "no_verified_landing"
			p.World.Command.LimitReason = "no_verified_landing"
			return cmd
		}
	}
	p.World.Command.MoveSource = "route"
	if jump || target[2]-s.Self[2] > 32 {
		if s.OnGround && s.PMStateKnown && s.PMFlags&2 != 0 {
			// Native Pmove needs a released jump command before the
			// next takeoff. Repeating Up on the floor cannot retrigger it.
			cmd.Forward, cmd.Side, cmd.Up = 0, 0, 0
			p.World.Command.LimitReason = "release_route_jump"
			return cmd
		}
		cmd.Up = 200
	}
	if p.navigationNow(s.Frame).Before(p.detourUntil) {
		cmd.Up = 200
		distance := math.Hypot(dx, dy)
		if distance > 0 {
			ux, uy := dx/distance, dy/distance
			dx = ux + uy*float64(p.detourSide)/400
			dy = uy - ux*float64(p.detourSide)/400
			p.World.Command.MoveSource = "detour"
		}
	}
	if cmd.Up == 0 {
		if ax, ay, ok := p.resourceObstacleStep(s, dx, dy); ok {
			dx, dy = ax, ay
			moveSpeedLimit, probeDistance = 80, 16
			p.World.Command.MoveSource = "resource_obstacle_avoid"
			p.World.Command.MoveLimitReason = "resource_obstacle_avoid"
			p.routeKnown = false
		}
	}
	if s.OnGround && cmd.Up == 0 && !contactButton {
		// A short verified ducked sweep can pass a low static ceiling.
		// Keep the standing-hull door guard below: ducking must not bypass doors.
		if math.Abs(target[2]-s.Self[2]) <= 2 &&
			p.World.Geometry.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, 16) == "static_hull_blocked" &&
			p.World.Geometry.CrouchStepClear(s.Self, dx, dy, 16) {
			cmd.Up = -200
			moveSpeedLimit = math.Min(moveSpeedLimit, 80)
			p.World.Command.Skill = "crouch_passage"
		}
	}
	if s.OnGround && cmd.Up == 0 {
		probeStep := probeDistance
		if p.World.Goal == "touch_button" {
			probeStep = 8
			if contactButton {
				probeStep = math.Min(probeStep, math.Hypot(dx, dy))
			}
		} else if p.World.Goal == "probe_last_seen" {
			probeStep = 16
		}
		hazard := p.World.Geometry.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, probeStep)
		if hazard == "no_ground_support" && p.campaignButtonStep(s, dx, dy, probeStep) {
			hazard = ""
		}
		// A full tick may span two stair risers. Slow down only when a
		// shorter, fully checked ground step is available.
		if hazard == "static_hull_blocked" && probeStep > 16 && p.World.Geometry.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, 16) == "" {
			hazard = ""
			moveSpeedLimit = 160
		}
		if hazard == "static_hull_blocked" && probeStep > 8 {
			if move, ok := p.base3GateApproachStep(s, cmd, target); ok {
				return move
			}
		}
		if hazard != "" {
			if hazard == "static_hull_blocked" {
				if p.planCornerDetour(s) {
					if detour, ok := p.cornerDetourCommand(s, cmd); ok {
						return detour
					}
				}
				if sx, sy, ok := p.regroupCornerStep(s, target); ok {
					p.routeKnown = false
					p.World.Command.MoveSource = "route_corner_bypass"
					p.World.Command.Skill = "route_corner_bypass"
					p.World.Command.LimitReason = "verified_corner_step"
					cornerSpeed := 80.0
					for _, mover := range s.Movers {
						if !p.World.Geometry.MoverHullClear(mover, s.Self, s.Self) {
							// Complete the checked 16-unit escape in one 100 ms
							// tick; half a step can remain native allsolid.
							cornerSpeed = 160
							break
						}
					}
					return worldMove(cmd, s, sx, sy, cornerSpeed, false)
				}
			}
			p.World.Command.MoveSource = "none"
			p.World.Command.MoveLimitReason = hazard
			if p.World.Command.LimitReason == "" {
				p.World.Command.LimitReason = hazard
			}
			return cmd
		}
	}
	if s.OnGround {
		if p.bunk1ExplosiveBlock(s, dx, dy) != 0 {
			p.discoverCampaignDependency(s, dx, dy)
			cmd.Up = 0
			p.World.Command.MoveSource = "none"
			p.World.Command.LimitReason = "campaign_explosive_wall"
			return cmd
		}
		doorMovers := p.campaignDoorMovers(s)
		hazard := p.World.Geometry.DoorMoveHazard(doorMovers, s.Self, dx, dy)
		if contactButton {
			// Contact runs at 40 units/s. A full-speed door probe can
			// extend through the selected button into a wall/door behind it.
			_, hazard = p.World.Geometry.DoorMoveBlockStep(doorMovers, s.Self, dx, dy, probeDistance)
		}
		// A clear short approach need not clear an entire full-speed tick.
		// Recheck static and dynamic hulls every tick, and request only half
		// the checked distance in 100 ms, even for a distant waypoint.
		if hazard != "" && cmd.Up == 0 && p.World.Command.MoveSource == "route" && p.World.Geometry.GroundMoveHazardStep(p.Nav, s.Self, dx, dy, 16) == "" {
			if _, shortHazard := p.World.Geometry.DoorMoveBlockStep(doorMovers, s.Self, dx, dy, 16); shortHazard == "" {
				hazard = ""
				moveSpeedLimit = math.Min(moveSpeedLimit, 80)
				p.World.Command.MoveLimitReason = "door_short_approach"
			}
		}
		if hazard != "" {
			cmd.Up = 0
			if hazard == "dynamic_door_blocked" {
				p.discoverCampaignDependency(s, dx, dy)
				if bypass, ok := p.doorRouteBypass(s); ok {
					p.World.Command.MoveSource = "door_route_bypass"
					p.World.Command.Skill = "door_route_bypass"
					p.World.Command.MoveLimitReason = "verified_door_route_bypass"
					return worldMove(cmd, s, bypass[0]-s.Self[0], bypass[1]-s.Self[1], 80, p.World.Command.AimSource == "enemy")
				}
			}
			p.World.Command.MoveSource = "none"
			p.World.Command.MoveLimitReason = hazard
			if p.World.Command.LimitReason == "" {
				p.World.Command.LimitReason = hazard
			}
			return cmd
		}
	}
	speed := 400.0
	if p.testDoorPassSpeed > 0 {
		speed = math.Min(speed, p.testDoorPassSpeed)
	}
	if !jump && cmd.Up == 0 {
		speed = math.Min(speed, math.Hypot(dx, dy)*10)
	}
	if p.World.Goal == "touch_button" {
		speed = 80
	} else if p.World.Goal == "probe_last_seen" {
		speed = 160
	}
	cmd = worldMove(cmd, s, dx, dy, math.Min(speed, moveSpeedLimit), p.World.Command.AimSource == "enemy")
	if p.World.Command.AimSource != "enemy" {
		p.World.Command.AimSource = "route"
	}
	return cmd
}
