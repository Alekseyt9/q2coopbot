package quake

import (
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestGridNeverDropsUnboundedBrushOrReordersTies(t *testing.T) {
	var c CollisionMap
	for i := 0; i < 80; i++ {
		mid := float64(i*160 - 3200)
		begin := len(c.sides)
		for axis := 0; axis < 3; axis++ {
			for _, sign := range []float64{-1, 1} {
				n := Vec3{}
				n[axis] = sign
				distance := 45.
				if axis == 0 {
					distance += mid * sign
				}
				c.sides = append(c.sides, uint16(len(c.planes)))
				c.planes = append(c.planes, bspPlane{n, distance})
			}
		}
		c.brushes = append(c.brushes, bspBrush{begin, 6, 1})
		c.worldBrushes = append(c.worldBrushes, 79-i)
	}
	c.brushes[47].count = 5
	c.buildBrushGrid()
	if c.grid == nil {
		t.Fatal("no grid")
	}
	got := c.nearbyBrushes(Vec3{}, Vec3{}, Vec3{}, Vec3{})
	if len(got) == len(c.worldBrushes) || got[0] != 47 {
		t.Fatal("unbounded brush omitted", got)
	}
	seen := false
	for i, v := range got {
		if i > 0 && got[i-1] <= v {
			t.Fatal("order", got)
		}
		seen = seen || v == 3200/160
	}
	if !seen {
		t.Fatal("lost center brush", got)
	}
	if len(c.nearbyBrushes(Vec3{-1000, 0, 0}, Vec3{1000, 0, 0}, Vec3{}, Vec3{})) != len(c.worldBrushes) {
		t.Fatal("long sweep culled")
	}
	mover := c
	mover.worldBrushes = []int{1}
	if a := mover.nearbyBrushes(Vec3{}, Vec3{}, Vec3{}, Vec3{}); len(a) != 1 || a[0] != 1 {
		t.Fatal("world grid used for mover")
	}
}

func TestBrushGridMatchesFullBSP(t *testing.T) {
	root := "../../workspace/runtime/q2go/baseq2"
	if _, err := os.Stat(filepath.Join(root, "pak0.pak")); os.IsNotExist(err) {
		t.Skip("requires local game assets")
	}
	levels := []string{"bunk1", "command", "ware1", "mintro", "city2"}
	count := 110
	if os.Getenv("Q2_GRID_EXTENDED") == "1" {
		var profile struct{ Route []string }
		b, err := os.ReadFile("../../scripts/campaign_profile.json")
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(b, &profile); err != nil {
			t.Fatal(err)
		}
		levels = profile.Route
		count = 1000
	}
	seen := map[string]bool{}
	for _, level := range levels {
		if seen[level] {
			continue
		}
		seen[level] = true
		t.Run(level, func(t *testing.T) {
			g, err := LoadMap(root, level)
			if err != nil {
				t.Fatal(err)
			}
			nav, err := LoadAAS(filepath.Join(root, "maps", level+".aas"))
			if err != nil {
				t.Fatal(err)
			}
			if g.collision.grid == nil {
				t.Fatal("missing grid")
			}
			raw := g
			slow := *g.collision
			slow.grid = nil
			raw.collision = &slow
			rnd := rand.New(rand.NewSource(17289))
			var candidates int
			mins, maxs := Vec3{-16, -16, -24}, Vec3{16, 16, 32}
			for i := 0; i < count; i++ {
				a := nav.Areas[1+rnd.Intn(len(nav.Areas)-1)]
				from := a.Center
				if i%2 == 0 {
					from[2] = a.Min[2] + .125
				}
				if i%7 == 0 {
					axis := i % 3
					from[axis] = float64(int(from[axis]/brushCellWidth)*brushCellWidth) + float64(i%5-2)*.03125
				}
				to := from
				for j := range to {
					to[j] += float64(rnd.Intn(961)-480) / 8
				}
				if i%11 == 0 {
					to[2] -= 600
				}
				if i%17 == 0 {
					to = from
				}
				duck := i%3 == 0
				candidates += len(g.collision.nearbyBrushes(from, to, mins, maxs))
				if got, want := g.TracePlayer(from, to, duck), raw.TracePlayer(from, to, duck); got != want {
					t.Fatalf("sweep %d %v -> %v got %+v want %+v", i, from, to, got, want)
				}
				if got, want := g.collision.boxClearLeaving(from, to, mins, maxs, i%2 == 0), slow.boxClearLeaving(from, to, mins, maxs, i%2 == 0); got != want {
					t.Fatal("box", i)
				}
				if g.ClearShot(from, to) != raw.ClearShot(from, to) || g.PlayerTouchesHazard(from) != raw.PlayerTouchesHazard(from) {
					t.Fatal("line or hazard", i)
				}
				x, _ := g.StaticPointContents(from)
				z, _ := raw.StaticPointContents(from)
				if x != z {
					t.Fatal("contents", i)
				}
				drop, normal, surf, ok := g.collision.groundContact(from, 64)
				want, n, f, known := slow.groundContact(from, 64)
				if drop != want || normal != n || surf != f || ok != known {
					t.Fatal("ground", i)
				}
				if i%10 == 0 && g.GroundFrictionStatus(from) != raw.GroundFrictionStatus(from) {
					t.Fatal("surface", i)
				}
			}
			t.Logf("%d samples, %d of %d candidate brushes on average", count, candidates/count, len(slow.worldBrushes))
		})
	}
}
