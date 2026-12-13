package bot

import (
	"os"
	"testing"

	"q2coopbot/internal/quake"
)

func TestWarehouseRelaySurvivesRepeatedSnapshotAndResume(t *testing.T) {
	const root = "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/ware1.aas"); err != nil {
		t.Skip("requires local ware1 BSP")
	}
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	g, err := quake.LoadMap(root, "ware1")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{campaignDestination: "bunk1", World: World{Map: "ware1", Geometry: &g}}
	p.ware1Cubes.fusePicked = true
	on := quake.Snapshot{Map: "ware1", Frame: 4563, DeltaFrame: -1, Self: quake.Vec3{-444, -648, 88}}
	for i, o := range g.StaticLethalLaserOrigins() {
		on.Beams = append(on.Beams, quake.BeamObservation{ID: i + 100, Origin: o})
	}
	off := on
	off.Frame++
	off.Self[1] -= 30
	off.Beams = nil
	p.observeLasers(quake.Snapshot{}, on)
	p.observeLasers(on, off)
	if !p.ware1FuseConfirmed() {
		t.Fatal("missing eight removals")
	}
	p.observeLasers(off, off)
	next := off
	next.Frame++
	p.observeLasers(off, next)
	if !p.ware1FuseConfirmed() || len(p.laserOffOrigins(next.Frame)) != 8 {
		t.Fatal("lost relay on repeated snapshot")
	}
	state := p.captureTraversal("ware1")
	if err := state.validate("ware1", "bunk1"); err != nil || !state.Ware1.FuseRelayConfirmed {
		t.Fatal("bad checkpoint", err)
	}
	q := Planner{World: World{Map: "ware1", Geometry: &g}}
	off.Frame = 1
	q.restoreTraversal(state, off)
	q.observeLasers(off, off)
	if !q.ware1FuseConfirmed() {
		t.Fatal("restore lost fuse")
	}
	q.observeLasers(off, on)
	if len(q.laserOffOrigins(on.Frame)) != 0 {
		t.Fatal("fresh beam must revoke evidence")
	}
	q = Planner{World: World{Map: "ware1", Geometry: &g}}
	q.restoreTraversal(state, on)
	if q.ware1FuseConfirmed() {
		t.Fatal("accepted conflicting fresh observation")
	}
	p.observeLasers(next, off)
	if p.ware1FuseConfirmed() {
		t.Fatal("frame reversal kept old relay memory")
	}
}

func TestLaserRemovalRequiresStableViewAndExpires(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base3.bsp"); err != nil {
		t.Skip("local base3 assets unavailable")
	}
	geometry, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	origins := geometry.StaticLethalLaserOrigins()
	if len(origins) != 2 {
		t.Fatalf("want two emitters, got %d", len(origins))
	}
	p := &Planner{World: World{Map: "base3", Geometry: &geometry}}
	self := quake.Vec3{-730, -455, -279.875}
	active := quake.Snapshot{Map: "base3", Frame: 130, Self: self,
		Beams: []quake.BeamObservation{{ID: 109, Origin: origins[0]}, {ID: 110, Origin: origins[1]}}}
	p.observeLasers(quake.Snapshot{}, active)
	if len(p.laserOffOrigins(130)) != 0 {
		t.Fatal("active beam considered off")
	}
	removed := quake.Snapshot{Map: "base3", Frame: 131, Self: self, RemovedEntities: []int{109, 110}}
	p.observeLasers(active, removed)
	if len(p.laserOffOrigins(131)) != 0 {
		t.Fatal("one removal frame is insufficient")
	}
	confirmed := quake.Snapshot{Map: "base3", Frame: 132, Self: self}
	p.observeLasers(removed, confirmed)
	if len(p.laserOffOrigins(132)) != 2 {
		t.Fatal("stable removal was not recognized")
	}
	from, to := quake.Vec3{-730, -455, -279.875}, quake.Vec3{-730, -410, -279.875}
	if !geometry.LaserMoveHazard(from, to) || geometry.LaserMoveHazardExcept(from, to, p.laserOffOrigins(132)) {
		t.Fatal("off evidence did not release static laser guard")
	}
	active.Frame = 133
	p.observeLasers(confirmed, active)
	if len(p.laserOffOrigins(133)) != 0 {
		t.Fatal("reappearing beam did not revoke off evidence")
	}
	removed.Frame, confirmed.Frame = 134, 135
	p.observeLasers(active, removed)
	p.observeLasers(removed, confirmed)
	gap := quake.Snapshot{Map: "base3", Frame: 137, Self: self}
	p.observeLasers(confirmed, gap)
	if len(p.laserOffOrigins(137)) != 0 {
		t.Fatal("frame gap must revoke off evidence immediately")
	}
	if len(p.laserOffOrigins(142)) != 0 {
		t.Fatal("stale off evidence survived")
	}
}

func TestBase3GunnerDeathKeepsConfirmedPairOff(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base3.aas"); err != nil {
		t.Skip("local base3 assets unavailable")
	}
	g, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	p := Planner{World: World{Geometry: &g}}
	self := quake.Vec3{-392.375, -416.125, -271.875}
	on := quake.Snapshot{Map: "base3", Frame: 184, Self: self,
		Beams: []quake.BeamObservation{{ID: 113, Origin: base3KeyLaserOrigins[0]}, {ID: 114, Origin: base3KeyLaserOrigins[1]}}}
	p.observeLasers(quake.Snapshot{}, on)
	removed := quake.Snapshot{Map: "base3", Frame: 185, Self: self, RemovedEntities: []int{113, 114}}
	p.observeLasers(on, removed)
	confirmed := quake.Snapshot{Map: "base3", Frame: 186, Self: self,
		Defeated: []quake.Object{{ID: 248, Class: "monster_gunner", Origin: quake.Vec3{-455, -435, -271.875}}}}
	p.observeLasers(removed, confirmed)
	later := quake.Snapshot{Map: "base3", Frame: 240, Self: quake.Vec3{-390, -380, -263.875}}
	p.observeLasers(confirmed, later)
	if len(p.laserOffOrigins(later.Frame)) != 2 {
		t.Fatal("lost the confirmed gunner-linked pair after advancing")
	}
	on.Frame = 241
	p.observeLasers(later, on)
	if len(p.laserOffOrigins(on.Frame)) != 0 {
		t.Fatal("fresh beam observations did not override the gunner result")
	}
}

func TestBase3GunnerDeathConfirmsBeamRemovalWhileMoving(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base3.aas"); err != nil {
		t.Skip("local base3 assets unavailable")
	}
	g, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	gunner := quake.Object{ID: 248, Class: "monster_gunner", Origin: quake.Vec3{-443.875, -859.375, -279.875}}
	on := quake.Snapshot{Map: "base3", Frame: 5444, Self: quake.Vec3{-383, -937.25, -279.875},
		Enemies: []quake.Object{gunner},
		Beams:   []quake.BeamObservation{{ID: 113, Origin: base3KeyLaserOrigins[0]}, {ID: 114, Origin: base3KeyLaserOrigins[1]}}}
	off := quake.Snapshot{Map: "base3", Frame: 5445, DeltaFrame: 5444, Self: quake.Vec3{-373.375, -934.125, -279.875},
		Defeated: []quake.Object{gunner}}
	p := Planner{World: World{Geometry: &g}}
	p.observeLasers(quake.Snapshot{}, on)
	p.observeLasers(on, off)
	if len(p.laserOffOrigins(off.Frame)) != 0 {
		t.Fatal("accepted a moving loss of sight without the two removal IDs")
	}
	off.RemovedEntities = []int{113, 114}
	p.observeLasers(on, off)
	if len(p.laserOffOrigins(off.Frame)) != 2 {
		t.Fatal("lost the explicit beam removals during the moving gunner kill")
	}
	p.laserEvidence = nil
	p.observeLasers(quake.Snapshot{}, on)
	off.DeltaFrame, off.RemovedEntities = -1, nil
	p.observeLasers(on, off)
	if len(p.laserOffOrigins(off.Frame)) != 2 {
		t.Fatal("lost the beam removals in the complete snapshots used by the campaign runner")
	}

	// In the stock base3 entrance trial the gunner chased U1 south of the corridor.
	gunner.Origin = quake.Vec3{-138.625, -1108.375, -279.875}
	on.Frame, on.Self, on.Enemies = 4584, quake.Vec3{-110.5, -1044.125, -279.875}, []quake.Object{gunner}
	off.Frame, off.Self, off.Defeated = 4585, on.Self, []quake.Object{gunner}
	p.laserEvidence = nil
	p.observeLasers(quake.Snapshot{}, on)
	p.observeLasers(on, off)
	if len(p.laserOffOrigins(off.Frame)) != 2 {
		t.Fatal("lost the simultaneous beam removals after the gunner left the key corridor")
	}

	p = Planner{World: World{Geometry: &g}}
	gunner.Origin = quake.Vec3{-516.875, -480, -279.875}
	spawn := quake.Snapshot{Map: "base3", Frame: 3204, Enemies: []quake.Object{gunner}}
	p.observeLasers(quake.Snapshot{}, spawn)
	unrelated := gunner
	unrelated.ID++
	unrelated.Origin = quake.Vec3{834.5, 149, -231.875}
	death := quake.Snapshot{Map: "base3", Frame: 4605, Defeated: []quake.Object{unrelated}}
	p.observeLasers(spawn, death)
	if len(p.laserOffOrigins(death.Frame)) != 0 {
		t.Fatal("another gunner's death cleared the laser pair")
	}
	gunner.Origin = unrelated.Origin
	observed := death
	observed.Frame, observed.Defeated = 4606, []quake.Object{gunner}
	p.observeLasers(death, observed)
	if len(p.laserOffOrigins(observed.Frame)) != 2 {
		t.Fatal("lost the tracked gunner's death outside view of the lasers")
	}
}

func TestLaserDisappearanceWithoutRemovalStaysHazardous(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base3.bsp"); err != nil {
		t.Skip("local base3 assets unavailable")
	}
	geometry, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	origin := geometry.StaticLethalLaserOrigins()[0]
	base := quake.Snapshot{Map: "base3", Frame: 130, Self: quake.Vec3{-730, -455, -280},
		Beams: []quake.BeamObservation{{ID: 109, Origin: origin}}}
	for _, tc := range []struct {
		name   string
		change func(*quake.Snapshot)
	}{
		{"no_remove", func(*quake.Snapshot) {}},
		{"moving_view", func(s *quake.Snapshot) { s.RemovedEntities = []int{109}; s.Self[0] += 20 }},
		{"suppressed", func(s *quake.Snapshot) { s.RemovedEntities = []int{109}; s.Suppressed = 1 }},
		{"mover_changed", func(s *quake.Snapshot) {
			s.RemovedEntities = []int{109}
			s.Movers = []quake.Mover{{ID: 7, Model: 2, Origin: s.Self}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &Planner{World: World{Map: "base3", Geometry: &geometry}}
			p.observeLasers(quake.Snapshot{}, base)
			missing := quake.Snapshot{Map: "base3", Frame: 131, DeltaFrame: 130, Self: base.Self}
			tc.change(&missing)
			p.observeLasers(base, missing)
			stillMissing := quake.Snapshot{Map: "base3", Frame: 132, Self: missing.Self}
			p.observeLasers(missing, stillMissing)
			if len(p.laserOffOrigins(132)) != 0 {
				t.Fatal("ambiguous disappearance released guard")
			}
		})
	}
}

func TestFullFrameOmissionCanConfirmLaserOff(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(root + "/maps/base3.bsp"); err != nil {
		t.Skip("local base3 assets unavailable")
	}
	geometry, err := quake.LoadMap(root, "base3")
	if err != nil {
		t.Fatal(err)
	}
	origin := geometry.StaticLethalLaserOrigins()[0]
	p := &Planner{World: World{Map: "base3", Geometry: &geometry}}
	base := quake.Snapshot{Map: "base3", Frame: 130, Self: quake.Vec3{-730, -455, -280}, Beams: []quake.BeamObservation{{ID: 109, Origin: origin}}}
	missing := quake.Snapshot{Map: "base3", Frame: 131, DeltaFrame: -1, Self: base.Self} // Complete entity list in protocol 34.
	confirmed := quake.Snapshot{Map: "base3", Frame: 132, DeltaFrame: -1, Self: base.Self}
	p.observeLasers(quake.Snapshot{}, base)
	p.observeLasers(base, missing)
	if len(p.laserOffOrigins(131)) != 0 {
		t.Fatal("one full-frame omission is insufficient")
	}
	p.observeLasers(missing, confirmed)
	if len(p.laserOffOrigins(132)) != 1 {
		t.Fatal("two stable complete observations should confirm omission")
	}
}

func TestWare1FuseRelayConfirmsLaserShutdown(t *testing.T) {
	t.Setenv("Q2_WARE1_POWER_CUBE_ROUTE", "1")
	root := "../../workspace/runtime/q2go/baseq2"
	g, err := quake.LoadMap(root, "ware1")
	if os.IsNotExist(err) {
		t.Skip("local ware1 assets unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
	active := quake.Snapshot{Map: "ware1", Frame: 444, Self: quake.Vec3{-448, -664, 88}}
	for i, origin := range g.StaticLethalLaserOrigins() {
		active.Beams = append(active.Beams, quake.BeamObservation{ID: i + 1, Origin: origin})
	}
	if len(active.Beams) != 8 {
		t.Fatalf("want eight authored beams, got %d", len(active.Beams))
	}
	off := quake.Snapshot{Map: "ware1", Frame: 445, DeltaFrame: -1, Self: quake.Vec3{-448, -689, 88}}
	p := &Planner{World: World{Geometry: &g}}
	p.observeLasers(active, off)
	if len(p.laserOffOrigins(off.Frame)) != 0 {
		t.Fatal("omission without the fuse released the guard")
	}
	p.ware1Cubes.fusePicked = true
	p.observeLasers(active, off)
	later := off
	later.Frame += 50
	p.observeLasers(off, later)
	if got := len(p.laserOffOrigins(later.Frame)); got != len(active.Beams) {
		t.Fatalf("want confirmed shutdown after movement and a frame gap, got %d beams", got)
	}
	reappeared := later
	reappeared.Frame++
	reappeared.Beams = active.Beams[:1]
	p.observeLasers(later, reappeared)
	for _, origin := range p.laserOffOrigins(reappeared.Frame) {
		if origin == reappeared.Beams[0].Origin {
			t.Fatal("live beam did not revoke the shutdown")
		}
	}
}
