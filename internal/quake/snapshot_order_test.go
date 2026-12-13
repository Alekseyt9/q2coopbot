package quake

import "testing"

func TestSnapshotKeepsServerEntityOrder(t *testing.T) {
	d := NewDecoder()
	d.Config[33], d.Config[34] = "*29", "models/items/healing/medium/tris.md2"
	f := Frame{Number: 1, Entities: make(map[int]Entity)}
	for _, id := range []int{88, 30, 106, 19, 25, 16} {
		f.Entities[id] = Entity{Number: id, Model: 1, RenderFX: 128, Solid: 31}
		f.Entities[id+100] = Entity{Number: id + 100, Model: 2, Solid: 79}
	}
	for range 24 {
		s := d.Snapshot(f)
		if len(s.Movers) != 6 || len(s.CollisionBodies) != 6 || len(s.Beams) != 6 || len(s.Pickups) != 6 {
			t.Fatalf("snapshot omitted entities: %+v", s)
		}
		for i, id := range []int{16, 19, 25, 30, 88, 106} {
			if s.Movers[i].ID != id || s.Beams[i].ID != id || s.Pickups[i].ID != id+100 || s.CollisionBodies[i].ID != id+100 {
				t.Fatalf("unordered snapshot at index %d: %+v", i, s)
			}
		}
	}
}
