package quake

import "testing"

func TestLaserEntityAndPlayerHullHazard(t *testing.T) {
	entities := parseMapEntities(`{"classname" "target_laser" "origin" "-266 -400 -280" "angle" "180" "dmg" "100" "spawnflags" "3" "targetname" "t145"}`)
	if len(entities) != 1 || entities[0].Angles[1] != 180 || entities[0].Damage != 100 || entities[0].TargetName != "t145" {
		t.Fatalf("laser metadata missing: %+v", entities)
	}
	m := MapInfo{laserBeams: []laserBeam{{start: Vec3{-266, -400, -280}, end: Vec3{-840, -400, -280}, damage: 100}}}
	if !m.LaserMoveHazard(Vec3{-730, -455, -279.875}, Vec3{-730, -410, -279.875}) {
		t.Fatal("player hull crossed active beam without hazard")
	}
	if m.LaserMoveHazard(Vec3{-730, -455, -279.875}, Vec3{-730, -440, -279.875}) {
		t.Fatal("safe approach blocked too early")
	}
	if m.LaserMoveHazard(Vec3{-730, -455, -180}, Vec3{-730, -410, -180}) {
		t.Fatal("beam at another height blocked movement")
	}
}
func TestLaserEscapeProgressOnlyReducesOverlap(t *testing.T) {
	world := MapInfo{laserBeams: []laserBeam{
		{start: Vec3{0, 0, 0}, end: Vec3{100, 0, 0}},
		{start: Vec3{0, 40, 0}, end: Vec3{100, 40, 0}},
	}}
	start := Vec3{50, 10, 0}
	if gain, ok := world.laserEscapeProgress(start, Vec3{50, 17, 0}, nil); !ok || gain != 7 {
		t.Fatalf("escape gain = %v, allowed = %v", gain, ok)
	}
	for _, end := range []Vec3{{50, 0, 0}, {50, 26, 0}, {75, 10, 0}} {
		if _, ok := world.laserEscapeProgress(start, end, nil); ok {
			t.Fatalf("non-escaping path accepted: %v to %v", start, end)
		}
	}
}

func TestLaserAimedAtPathCorner(t *testing.T) {
	m := MapInfo{collision: &CollisionMap{}, Entities: []MapEntity{
		{Class: "target_laser", Origin: Vec3{0, 0, 24}, Target: "end", Angles: Vec3{0, 90, 0}, SpawnFlags: 1, Damage: 1000},
		{Class: "path_corner", Origin: Vec3{80, 0, 24}, TargetName: "end"},
	}}
	m.initStaticLasers()
	if !m.LaserMoveHazard(Vec3{40, -40, 24}, Vec3{40, 40, 24}) {
		t.Fatal("route through the beam aimed at a stationary path corner was accepted")
	}
	if m.LaserMoveHazard(Vec3{-40, 40, 24}, Vec3{40, 40, 24}) {
		t.Fatal("route bypassing the beam was rejected")
	}
	m.Entities[1].Class = "func_train"
	m.laserBeams = nil
	m.initStaticLasers()
	if m.HasStaticLethalLasers() {
		t.Fatal("moving target should not be treated as a fixed beam endpoint")
	}
}
