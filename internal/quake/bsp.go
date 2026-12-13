package quake

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type MapEntity struct {
	Class      string  `json:"class"`
	Model      int     `json:"model,omitempty"`
	Origin     Vec3    `json:"origin"`
	Angles     Vec3    `json:"angles,omitempty"`
	Damage     int     `json:"damage,omitempty"`
	Target     string  `json:"target,omitempty"`
	TargetName string  `json:"target_name,omitempty"`
	Health     int     `json:"health,omitempty"`
	SpawnFlags int     `json:"spawn_flags,omitempty"`
	Wait       float64 `json:"wait,omitempty"`
	Lip        float64 `json:"lip,omitempty"`
	Height     float64 `json:"height,omitempty"`
	Speed      float64 `json:"speed,omitempty"`
	Accel      float64 `json:"accel,omitempty"`
	Decel      float64 `json:"decel,omitempty"`
	Map        string  `json:"map,omitempty"`
}
type MapInfo struct {
	BSPSHA256     string      `json:"bsp_sha256"`
	Name          string      `json:"name"`
	BSPSource     string      `json:"bsp_source"`
	Planes        int         `json:"planes"`
	Nodes         int         `json:"nodes"`
	Leaves        int         `json:"leaves"`
	Brushes       int         `json:"brushes"`
	Entities      []MapEntity `json:"entities"`
	Models        []BSPModel  `json:"-"`
	collision     *CollisionMap
	visibility    *bspVisibility
	lighting      *bspLight
	LightingError string `json:"lighting_error,omitempty"`
	laserBeams    []laserBeam
}

type BSPModel struct{ Min, Max, Origin Vec3 }

func (m *MapInfo) Model(index int) (BSPModel, bool) {
	if m == nil || index <= 0 || index >= len(m.Models) {
		return BSPModel{}, false
	}
	return m.Models[index], true
}

// Touch triggers can translate an inline brush with an entity origin.
func (m *MapInfo) TouchBounds(entity MapEntity) (BSPModel, bool) {
	b, ok := m.Model(entity.Model)
	if !ok {
		return b, false
	}
	for axis := range b.Min {
		b.Min[axis] += entity.Origin[axis]
		b.Max[axis] += entity.Origin[axis]
	}
	return b, true
}

// ButtonForDoor finds a linked button and the action the Quake II
// game code accepts for it. A remotely named button has no local touch hook.
func (m *MapInfo) ButtonForDoor(doorModel int) (MapEntity, string, bool) {
	if m == nil {
		return MapEntity{}, "", false
	}
	for _, door := range m.Entities {
		if door.Model != doorModel || (door.Class != "func_door" && door.Class != "func_door_rotating") || door.TargetName == "" {
			continue
		}
		for _, button := range m.Entities {
			if button.Class != "func_button" || button.Target == "" {
				continue
			}
			if _, ok := m.targetPath(button.Target, door.TargetName, []MapEntity{button}, map[string]bool{}); !ok {
				continue
			}
			if _, ok := m.Model(button.Model); !ok {
				continue
			}
			if button.Health > 0 {
				return button, "shoot", true
			}
			if button.TargetName == "" {
				return button, "touch", true
			}
		}
	}
	return MapEntity{}, "", false
}

// ButtonDoorChain exposes the bounded, map-local planned link for diagnostics.
// A BSP chain is only a candidate; the actual door effect must be observed.
func (m *MapInfo) ButtonDoorChain(button, doorModel int) []MapEntity {
	if m == nil {
		return nil
	}
	for _, door := range m.Entities {
		if door.Model != doorModel || (door.Class != "func_door" && door.Class != "func_door_rotating") || door.TargetName == "" {
			continue
		}
		for _, source := range m.Entities {
			if source.Model == button && source.Class == "func_button" {
				path, _ := m.targetPath(source.Target, door.TargetName, []MapEntity{source}, map[string]bool{})
				return path
			}
		}
	}
	return nil
}

// ClearShot reports whether the loaded BSP has a clear static line of fire.
func (m *MapInfo) ClearShot(from, to Vec3) bool {
	if m == nil || m.collision == nil {
		return false
	}
	return m.collision.ClearShot(from, to)
}

func (m *MapInfo) HasCollision() bool { return m != nil && m.collision != nil }

// MovementComplete reports whether the static collision and brush-model
// metadata needed by the movement guard are both available.
func (m *MapInfo) MovementComplete() bool {
	if !m.HasCollision() || len(m.Models) == 0 {
		return false
	}
	if len(m.collision.planes) == 0 || len(m.collision.sides) == 0 ||
		len(m.collision.brushes) == 0 || len(m.collision.worldBrushes) == 0 {
		return false
	}
	for _, entity := range m.Entities {
		if entity.Class == "func_door" || entity.Class == "func_plat" {
			if entity.Model <= 0 || entity.Model >= len(m.Models) {
				return false
			}
		}
	}
	return true
}

// PlayerMoveClear tests a 32x32 standing player hull against static world
// brushes. Dynamic doors and platforms are deliberately outside this BSP map.
func (m *MapInfo) PlayerMoveClear(from, to Vec3) bool {
	if !m.HasCollision() {
		return false
	}
	return m.collision.boxClear(from, to, Vec3{-16, -16, -24}, Vec3{16, 16, 32})
}

// CrouchMoveClear uses the protocol 34 pmove ducked hull (top=4).
func (m *MapInfo) CrouchMoveClear(from, to Vec3) bool {
	return m.HasCollision() && m.collision.boxClear(from, to, Vec3{-16, -16, -24}, Vec3{16, 16, 4})
}

// CrouchStepClear deliberately supports only short, flat, static passages.
// Sample support throughout the sweep; AAS alone cannot prove floor safety.
// Moving doors/platforms must still be checked by the caller.
func (m *MapInfo) CrouchStepClear(origin Vec3, dx, dy, step float64) bool {
	distance := math.Hypot(dx, dy)
	if !m.HasCollision() || distance < 0.001 || step <= 0 || step > 16 {
		return false
	}
	next := Vec3{origin[0] + dx/distance*step, origin[1] + dy/distance*step, origin[2]}
	if !m.CrouchMoveClear(origin, next) {
		return false
	}
	for d := 0.0; d <= step; d += step / 4 {
		point := Vec3{origin[0] + dx/distance*d, origin[1] + dy/distance*d, origin[2]}
		if _, ok := m.GroundDrop(point, 2); !ok {
			return false
		}
	}
	return true
}

// GroundDrop reports the vertical distance from the player's current feet to
// the nearest static walkable surface below a proposed origin.
func (m *MapInfo) GroundDrop(origin Vec3, maxDrop float64) (float64, bool) {
	if !m.HasCollision() || maxDrop < 0 {
		return 0, false
	}
	return m.collision.groundDrop(origin, maxDrop)
}

// GroundMoveHazard examines one full-speed tick of ordinary ground movement.
// AAS grounded areas cover floors whose support is absent from the static BSP
// brush view; dynamic movers still require a separate controller.
func (m *MapInfo) GroundMoveHazard(nav *Navigator, origin Vec3, dx, dy float64) string {
	return m.GroundMoveHazardStep(nav, origin, dx, dy, 40)
}

// GroundMoveHazardStep checks the displacement commanded for one game tick.
func (m *MapInfo) GroundMoveHazardStep(nav *Navigator, origin Vec3, dx, dy, step float64) string {
	if !m.HasCollision() {
		return ""
	}
	distance := math.Hypot(dx, dy)
	if distance < 0.001 || step <= 0 {
		return ""
	}
	next := Vec3{origin[0] + dx/distance*step, origin[1] + dy/distance*step, origin[2]}
	if !m.PlayerMoveClear(origin, next) {
		// Quake's ground movement can climb an 18-unit step. Check the
		// entire raised hull sweep, including headroom and the landing.
		raised, landing := origin, next
		raised[2] += 18
		landing[2] += 18
		if !m.PlayerMoveClear(origin, raised) || !m.PlayerMoveClear(raised, landing) {
			return "static_hull_blocked"
		}
		// GroundDrop samples at quarter-unit intervals. Include the
		// standing origin clearance so a supported lip is not rejected.
		drop, ok := m.GroundDrop(landing, 18.5)
		if !ok || drop > 18.5 {
			return "static_hull_blocked"
		}
		return ""
	}
	if _, ok := m.GroundDrop(next, 24); !ok && !nav.GroundedNear(next) {
		return "no_ground_support"
	}
	return ""
}

// DoorMoveHazard checks translating BSP doors. An unobserved door is treated
// as occupying its spawn bounds, so an unknown state cannot clear the passage.
func (m *MapInfo) DoorMoveHazard(movers []Mover, origin Vec3, dx, dy float64) string {
	_, reason := m.DoorMoveBlock(movers, origin, dx, dy)
	return reason
}

// DoorMoveBlock also returns the brush model responsible for the obstruction.
func (m *MapInfo) DoorMoveBlock(movers []Mover, origin Vec3, dx, dy float64) (int, string) {
	return m.DoorMoveBlockStep(movers, origin, dx, dy, 40)
}

// DoorMoveBlockStep checks the whole player hull along a bounded movement.
// Callers using less than a full-speed tick must also limit movement speed.
func (m *MapInfo) DoorMoveBlockStep(movers []Mover, origin Vec3, dx, dy, step float64) (int, string) {
	if m == nil {
		return 0, ""
	}
	distance := math.Hypot(dx, dy)
	if distance < 0.001 || step <= 0 {
		return 0, ""
	}
	next := Vec3{origin[0] + dx/distance*step, origin[1] + dy/distance*step, origin[2]}
	observed := make(map[int]Mover, len(movers))
	for _, mover := range movers {
		observed[mover.Model] = mover
	}
	for _, entity := range m.Entities {
		if entity.Class != "func_door" {
			continue
		}
		model, ok := m.Model(entity.Model)
		if !ok {
			continue
		}
		mover, visible := observed[entity.Model]
		min, max := Vec3{}, Vec3{}
		for axis := 0; axis < 3; axis++ {
			min[axis], max[axis] = model.Min[axis], model.Max[axis]
			if visible {
				min[axis] += mover.Origin[axis]
				max[axis] += mover.Origin[axis]
			} else {
				min[axis] += entity.Origin[axis]
				max[axis] += entity.Origin[axis]
			}
		}
		playerMin, playerMax := Vec3{-16, -16, -24}, Vec3{16, 16, 32}
		// A closing door can overlap the player. Let the server resolve movement
		// out of that overlap instead of pinning the player in place.
		if pointInsideExpandedAABB(origin, min, max, playerMin, playerMax) {
			continue
		}
		if sweptBoxAABB(origin, next, min, max, playerMin, playerMax) {
			// Nonrectangular sliding doors can leave walkable space inside
			// their bounds. Confirm against the observed translated brushes;
			// missing brush data remains conservative.
			if visible && m.MoverHullClear(mover, origin, next) {
				continue
			}
			if visible && m.doorStepClear(movers, origin, next, max[2]) {
				continue
			}
			if !visible {
				return entity.Model, "dynamic_door_unobserved"
			}
			return entity.Model, "dynamic_door_blocked"
		}
	}
	return 0, ""
}

func pointInsideExpandedAABB(point, min, max, hullMin, hullMax Vec3) bool {
	for axis := 0; axis < 3; axis++ {
		if point[axis] < min[axis]-hullMax[axis] || point[axis] > max[axis]-hullMin[axis] {
			return false
		}
	}
	return true
}

// DoorShotBlocked traces observed doors against their brushes and falls back
// to model bounds when the solid state or brush geometry is missing.
func (m *MapInfo) DoorShotBlocked(movers []Mover, from, to Vec3) bool {
	if m == nil {
		return false
	}
	observed := make(map[int]Mover, len(movers))
	for _, mover := range movers {
		observed[mover.Model] = mover
	}
	for _, entity := range m.Entities {
		if entity.Class != "func_door" {
			continue
		}
		model, ok := m.Model(entity.Model)
		if !ok {
			continue
		}
		mover, visible := observed[entity.Model]
		min, max := Vec3{}, Vec3{}
		for axis := 0; axis < 3; axis++ {
			min[axis], max[axis] = model.Min[axis], model.Max[axis]
			if visible {
				min[axis] += mover.Origin[axis]
				max[axis] += mover.Origin[axis]
			}
		}
		if !sweptBoxAABB(from, to, min, max, Vec3{}, Vec3{}) && (!visible || mover.Angles == (Vec3{})) {
			continue
		}
		if visible && mover.SolidKnown {
			if mover.Solid == 0 {
				continue
			}
			hit := m.traceMoverProjectile(from, to, mover)
			if hit.Valid && !hit.StartSolid && hit.Fraction >= 1 {
				continue
			}
		}
		return true
	}
	return false
}

func sweptBoxAABB(from, to, min, max, hullMin, hullMax Vec3) bool {
	enter, leave := 0.0, 1.0
	for axis := 0; axis < 3; axis++ {
		lo, hi := min[axis]-hullMax[axis], max[axis]-hullMin[axis]
		delta := to[axis] - from[axis]
		if math.Abs(delta) < 0.001 {
			if from[axis] < lo || from[axis] > hi {
				return false
			}
			continue
		}
		a, b := (lo-from[axis])/delta, (hi-from[axis])/delta
		if a > b {
			a, b = b, a
		}
		enter = math.Max(enter, a)
		leave = math.Min(leave, b)
		if enter > leave {
			return false
		}
	}
	return enter <= 1 && leave >= 0
}

type bspPlane struct {
	normal Vec3
	dist   float64
}
type bspBrush struct{ first, count, contents int }
type CollisionMap struct {
	modelBrushes [][]int
	planes       []bspPlane
	sides        []uint16
	sideSurfaces []groundSurface
	brushes      []bspBrush
	worldBrushes []int
	grid         *brushGrid
}

func (m *CollisionMap) ClearShot(from, to Vec3) bool {
	if m == nil {
		return false
	}
	for _, index := range m.nearbyBrushes(from, to, Vec3{}, Vec3{}) {
		brush := m.brushes[index]
		if brush.contents&3 == 0 {
			continue
		}
		enter, leave := 0.0, 1.0
		outside := false
		for side := brush.first; side < brush.first+brush.count; side++ {
			plane := m.planes[m.sides[side]]
			d1 := -plane.dist + 1
			d2 := d1
			for axis := 0; axis < 3; axis++ {
				d1 += from[axis] * plane.normal[axis]
				d2 += to[axis] * plane.normal[axis]
			}
			if d1 > 0 && d2 > 0 {
				outside = true
				break
			}
			if d1 <= 0 && d2 <= 0 {
				continue
			}
			fraction := d1 / (d1 - d2)
			if d1 > d2 {
				enter = math.Max(enter, fraction)
			} else {
				leave = math.Min(leave, fraction)
			}
		}
		if !outside && enter < leave && enter < 1 && leave > 0 {
			return false
		}
	}
	return true
}

func (m *CollisionMap) boxClear(from, to, mins, maxs Vec3) bool {
	return m.boxClearLeaving(from, to, mins, maxs, false)
}

// PlayerTouchesHazard checks native BSP lava/slime volumes directly. AAS may
// have no area below part of a fall corridor even when a static floor exists.
func (m *MapInfo) PlayerTouchesHazard(at Vec3) bool {
	if m == nil || !m.HasCollision() {
		return true
	}
	c := m.collision
	for _, index := range c.nearbyBrushes(at, at, Vec3{-16, -16, -24}, Vec3{16, 16, 32}) {
		brush := c.brushes[index]
		if brush.contents&(8|16) == 0 {
			continue
		}
		outside := false
		for side := brush.first; side < brush.first+brush.count; side++ {
			plane := c.planes[c.sides[side]]
			d := -plane.dist
			for axis := 0; axis < 3; axis++ {
				offset := Vec3{-16, -16, -24}[axis]
				if plane.normal[axis] < 0 {
					offset = Vec3{16, 16, 32}[axis]
				}
				d += (at[axis] + offset) * plane.normal[axis]
			}
			if d > 0 {
				outside = true
				break
			}
		}
		if !outside {
			return true
		}
	}
	return false
}

func (m *CollisionMap) boxClearLeaving(from, to, mins, maxs Vec3, allowLeaving bool) bool {
	for _, index := range m.nearbyBrushes(from, to, mins, maxs) {
		brush := m.brushes[index]
		if brush.contents&3 == 0 {
			continue
		}
		enter, leave := 0.0, 1.0
		outside, startOutside, endOutside := false, false, false
		for side := brush.first; side < brush.first+brush.count; side++ {
			plane := m.planes[m.sides[side]]
			minDot := 0.0
			for axis := 0; axis < 3; axis++ {
				if plane.normal[axis] >= 0 {
					minDot += mins[axis] * plane.normal[axis]
				} else {
					minDot += maxs[axis] * plane.normal[axis]
				}
			}
			d1, d2 := minDot-plane.dist+0.125, minDot-plane.dist+0.125
			for axis := 0; axis < 3; axis++ {
				d1 += from[axis] * plane.normal[axis]
				d2 += to[axis] * plane.normal[axis]
			}
			if d1 > 0 {
				startOutside = true
			}
			if d2 > 0 {
				endOutside = true
			}
			if d1 > 0 && d2 > 0 {
				outside = true
				break
			}
			if d1 <= 0 && d2 <= 0 {
				continue
			}
			fraction := d1 / (d1 - d2)
			if d1 > d2 {
				enter = math.Max(enter, fraction)
			} else {
				leave = math.Min(leave, fraction)
			}
		}
		// Native CM_ClipBoxToBrush permits leaving a startsolid brush.
		// Only the explicit mover escape uses this; static sweeps stay strict.
		if allowLeaving && !startOutside && endOutside {
			continue
		}
		if !outside && (!startOutside || enter < leave && enter < 1 && leave > 0) {
			return false
		}
	}
	return true
}

func (m *CollisionMap) groundDrop(origin Vec3, maxDrop float64) (float64, bool) {
	drop, _, _, ok := m.groundContact(origin, maxDrop)
	return drop, ok
}

func (m *CollisionMap) groundContact(origin Vec3, maxDrop float64) (float64, Vec3, groundSurface, bool) {
	return m.groundContactInset(origin, maxDrop, 0.125)
}

func (m *CollisionMap) groundContactInset(origin Vec3, maxDrop, inset float64) (float64, Vec3, groundSurface, bool) {
	feet := origin[2] - 24
	start, end := origin, origin
	end[2] = feet - maxDrop - 2
	best := math.Inf(1)
	var normal Vec3
	var surface groundSurface
	for _, index := range m.nearbyBrushes(start, end, Vec3{}, Vec3{}) {
		brush := m.brushes[index]
		if brush.contents&1 == 0 {
			continue
		}
		enter, leave := 0.0, 1.0
		outside := false
		groundNormal := Vec3{}
		groundSide := -1
		for side := brush.first; side < brush.first+brush.count; side++ {
			plane := m.planes[m.sides[side]]
			d1, d2 := -plane.dist+inset, -plane.dist+inset
			for axis := 0; axis < 3; axis++ {
				d1 += start[axis] * plane.normal[axis]
				d2 += end[axis] * plane.normal[axis]
			}
			if d1 > 0 && d2 > 0 {
				outside = true
				break
			}
			if d1 <= 0 && d2 <= 0 {
				continue
			}
			fraction := d1 / (d1 - d2)
			if d1 > d2 {
				if fraction >= enter {
					enter, groundNormal = fraction, plane.normal
					groundSide = side
				}
			} else {
				leave = math.Min(leave, fraction)
			}
		}
		if !outside && enter < leave && enter >= 0 && enter <= 1 && groundNormal[2] >= 0.7 {
			drop := feet - (origin[2] + enter*(end[2]-origin[2]))
			if drop <= maxDrop+0.125 && drop < best {
				best = math.Max(0, drop)
				normal = groundNormal
				surface = groundSurface{}
				if groundSide >= 0 && groundSide < len(m.sideSurfaces) {
					surface = m.sideSurfaces[groundSide]
				}
			}
		}
	}
	return best, normal, surface, !math.IsInf(best, 1)
}

func readMapAsset(root, name string) ([]byte, string, error) {
	asset := "maps/" + name + ".bsp"
	path := filepath.Join(root, "maps", name+".bsp")
	if data, e := os.ReadFile(path); e == nil {
		return data, path, nil
	}
	for _, pak := range []string{"pak2.pak", "pak1.pak", "pak0.pak"} {
		path = filepath.Join(root, pak)
		f, e := os.Open(path)
		if e != nil {
			continue
		}
		data, found, e := assetFromPak(f, asset)
		f.Close()
		if e != nil {
			return nil, "", e
		}
		if found {
			return data, path + ":" + asset, nil
		}
	}
	return nil, "", os.ErrNotExist
}
func assetFromPak(f *os.File, name string) ([]byte, bool, error) {
	header := make([]byte, 12)
	if _, e := io.ReadFull(f, header); e != nil {
		return nil, false, e
	}
	if string(header[:4]) != "PACK" {
		return nil, false, errors.New("invalid PAK header")
	}
	info, e := f.Stat()
	if e != nil {
		return nil, false, e
	}
	offset := int64(binary.LittleEndian.Uint32(header[4:]))
	size := int64(binary.LittleEndian.Uint32(header[8:]))
	if offset < 12 || size < 0 || size%64 != 0 || offset+size > info.Size() {
		return nil, false, errors.New("invalid PAK directory")
	}
	dir := make([]byte, size)
	if _, e = f.ReadAt(dir, offset); e != nil {
		return nil, false, e
	}
	for p := 0; p < len(dir); p += 64 {
		entry := strings.TrimRight(string(dir[p:p+56]), "\x00")
		if !strings.EqualFold(entry, name) {
			continue
		}
		start := int64(binary.LittleEndian.Uint32(dir[p+56:]))
		length := int64(binary.LittleEndian.Uint32(dir[p+60:]))
		if start < 0 || length < 0 || start+length > info.Size() {
			return nil, false, errors.New("invalid PAK asset span")
		}
		data := make([]byte, length)
		_, e = f.ReadAt(data, start)
		return data, true, e
	}
	return nil, false, nil
}

var entityToken = regexp.MustCompile(`"([^"\\]*(?:\\.[^"\\]*)*)"|[{}]`)

func parseMapEntities(text string) []MapEntity {
	tokens := entityToken.FindAllStringSubmatch(text, -1)
	var out []MapEntity
	var props map[string]string
	var key string
	for _, t := range tokens {
		switch t[0] {
		case "{":
			props = map[string]string{}
			key = ""
		case "}":
			if props != nil {
				class := props["classname"]
				if class != "" {
					e := MapEntity{Class: class, Target: props["target"], TargetName: props["targetname"], Map: props["map"]}
					e.Health, _ = strconv.Atoi(props["health"])
					e.Damage, _ = strconv.Atoi(props["dmg"])
					e.SpawnFlags, _ = strconv.Atoi(props["spawnflags"])
					e.Wait, _ = strconv.ParseFloat(props["wait"], 64)
					e.Lip, _ = strconv.ParseFloat(props["lip"], 64)
					e.Height, _ = strconv.ParseFloat(props["height"], 64)
					if class == "func_plat" {
						e.Speed, _ = strconv.ParseFloat(props["speed"], 64)
						e.Accel, _ = strconv.ParseFloat(props["accel"], 64)
						e.Decel, _ = strconv.ParseFloat(props["decel"], 64)
					}
					if strings.HasPrefix(props["model"], "*") {
						e.Model, _ = strconv.Atoi(strings.TrimPrefix(props["model"], "*"))
					}
					values := strings.Fields(props["origin"])
					if len(values) == 3 {
						for i, v := range values {
							e.Origin[i], _ = strconv.ParseFloat(v, 64)
						}
					}
					values = strings.Fields(props["angles"])
					if len(values) == 3 {
						for i, v := range values {
							e.Angles[i], _ = strconv.ParseFloat(v, 64)
						}
					} else if v, err := strconv.ParseFloat(props["angle"], 64); err == nil {
						e.Angles[1] = v
					}
					out = append(out, e)
				}
			}
			props = nil
			key = ""
		default:
			if props == nil {
				continue
			}
			if key == "" {
				key = t[1]
			} else {
				props[key] = t[1]
				key = ""
			}
		}
	}
	return out
}
func LoadMap(root, name string) (MapInfo, error) {
	data, source, e := readMapAsset(root, name)
	if e != nil {
		return MapInfo{}, e
	}
	if len(data) < 160 || string(data[:4]) != "IBSP" || binary.LittleEndian.Uint32(data[4:]) != 38 {
		return MapInfo{}, fmt.Errorf("invalid Quake II BSP for %s", name)
	}
	lump := func(i, row int) ([]byte, error) {
		p := 8 + i*8
		off := int(int32(binary.LittleEndian.Uint32(data[p:])))
		n := int(int32(binary.LittleEndian.Uint32(data[p+4:])))
		if off < 0 || n < 0 || off > len(data) || n > len(data)-off || row > 0 && n%row != 0 {
			return nil, fmt.Errorf("invalid BSP lump %d", i)
		}
		return data[off : off+n], nil
	}
	entities, e := lump(0, 0)
	if e != nil {
		return MapInfo{}, e
	}
	planes, e := lump(1, 20)
	if e != nil {
		return MapInfo{}, e
	}
	visibilityData, e := lump(3, 0)
	if e != nil {
		return MapInfo{}, e
	}
	nodes, e := lump(4, 28)
	if e != nil {
		return MapInfo{}, e
	}
	leaves, e := lump(8, 28)
	if e != nil {
		return MapInfo{}, e
	}
	brushes, e := lump(14, 12)
	if e != nil {
		return MapInfo{}, e
	}
	sides, e := lump(15, 4)
	if e != nil {
		return MapInfo{}, e
	}
	leafBrushes, e := lump(10, 2)
	if e != nil {
		return MapInfo{}, e
	}
	models, e := lump(13, 48)
	if e != nil {
		return MapInfo{}, e
	}
	if len(models) < 48 {
		return MapInfo{}, errors.New("BSP has no world model")
	}
	modelBounds := make([]BSPModel, len(models)/48)
	for i := range modelBounds {
		for axis := 0; axis < 3; axis++ {
			at := i*48 + axis*4
			modelBounds[i].Min[axis] = float64(math.Float32frombits(binary.LittleEndian.Uint32(models[at:])))
			modelBounds[i].Max[axis] = float64(math.Float32frombits(binary.LittleEndian.Uint32(models[at+12:])))
			modelBounds[i].Origin[axis] = float64(math.Float32frombits(binary.LittleEndian.Uint32(models[at+24:])))
		}
	}
	c := &CollisionMap{planes: make([]bspPlane, len(planes)/20), sides: make([]uint16, len(sides)/4), brushes: make([]bspBrush, len(brushes)/12)}
	// Surface metadata is optional for collision loading; unknown surfaces must
	// not be treated as proof that the dry-ground friction model applies.
	texinfo, texErr := lump(5, 76)
	c.sideSurfaces = make([]groundSurface, len(c.sides))
	for i := range c.planes {
		p := i * 20
		for j := 0; j < 3; j++ {
			c.planes[i].normal[j] = float64(math.Float32frombits(binary.LittleEndian.Uint32(planes[p+j*4:])))
		}
		c.planes[i].dist = float64(math.Float32frombits(binary.LittleEndian.Uint32(planes[p+12:])))
	}
	for i := range c.sides {
		v := binary.LittleEndian.Uint16(sides[i*4:])
		if int(v) >= len(c.planes) {
			return MapInfo{}, fmt.Errorf("BSP side %d has invalid plane", i)
		}
		c.sides[i] = v
		tex := int(int16(binary.LittleEndian.Uint16(sides[i*4+2:])))
		if texErr == nil && tex >= 0 && tex < len(texinfo)/76 {
			c.sideSurfaces[i] = groundSurface{known: true, flags: binary.LittleEndian.Uint32(texinfo[tex*76+32:])}
		}
	}
	for i := range c.brushes {
		p := i * 12
		first := int(int32(binary.LittleEndian.Uint32(brushes[p:])))
		count := int(int32(binary.LittleEndian.Uint32(brushes[p+4:])))
		contents := int(int32(binary.LittleEndian.Uint32(brushes[p+8:])))
		if first < 0 || count < 0 || first > len(c.sides) || count > len(c.sides)-first {
			return MapInfo{}, fmt.Errorf("BSP brush %d has invalid sides", i)
		}
		c.brushes[i] = bspBrush{first, count, contents}
	}
	var collected []int
	seenNode := map[int]bool{}
	seenBrush := map[int]bool{}
	var walk func(int) error
	walk = func(index int) error {
		if index < 0 {
			leaf := -1 - index
			if leaf >= len(leaves)/28 {
				return errors.New("BSP leaf index out of range")
			}
			p := leaf * 28
			first := int(binary.LittleEndian.Uint16(leaves[p+24:]))
			count := int(binary.LittleEndian.Uint16(leaves[p+26:]))
			if first+count > len(leafBrushes)/2 {
				return errors.New("BSP leaf brush span out of range")
			}
			for i := first; i < first+count; i++ {
				brush := int(binary.LittleEndian.Uint16(leafBrushes[i*2:]))
				if brush >= len(c.brushes) {
					return errors.New("BSP leaf brush index out of range")
				}
				if !seenBrush[brush] {
					collected = append(collected, brush)
					seenBrush[brush] = true
				}
			}
			return nil
		}
		if index >= len(nodes)/28 {
			return errors.New("BSP node index out of range")
		}
		if seenNode[index] {
			return nil
		}
		seenNode[index] = true
		p := index * 28
		for _, at := range []int{4, 8} {
			if e := walk(int(int32(binary.LittleEndian.Uint32(nodes[p+at:])))); e != nil {
				return e
			}
		}
		return nil
	}
	if e = walk(int(int32(binary.LittleEndian.Uint32(models[36:])))); e != nil {
		return MapInfo{}, e
	}
	c.worldBrushes = collected
	c.modelBrushes = make([][]int, len(modelBounds))
	for index := 1; index < len(modelBounds); index++ {
		collected = nil
		seenNode, seenBrush = map[int]bool{}, map[int]bool{}
		if e = walk(int(int32(binary.LittleEndian.Uint32(models[index*48+36:])))); e != nil {
			return MapInfo{}, e
		}
		c.modelBrushes[index] = collected
	}
	lighting, lightErr := parseBSPLight(lump, c.planes, nodes, models)
	lightError := ""
	if lightErr != nil {
		lightError = lightErr.Error()
	}
	info := MapInfo{Name: name, BSPSource: source, Planes: len(planes) / 20, Nodes: len(nodes) / 28, Leaves: len(leaves) / 28, Brushes: len(brushes) / 12, Entities: coopMapEntities(parseMapEntities(string(entities))), Models: modelBounds, collision: c, lighting: lighting, LightingError: lightError,
		visibility: parseBSPVisibility(visibilityData, nodes, leaves, c.planes)}
	info.initStaticLasers()
	c.buildBrushGrid()
	info.BSPSHA256 = fmt.Sprintf("%x", sha256.Sum256(data))
	return info, nil
}
