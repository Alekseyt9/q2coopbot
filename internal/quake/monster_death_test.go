package quake

import "testing"

func TestMonsterDeadForDemo(t *testing.T) {
	for _, tc := range []struct {
		path  string
		frame int
		dead  bool
	}{
		{"models/monsters/soldier/tris.md2", 271, false},
		{"models/monsters/soldier/tris.md2", 272, true},
		{"models/monsters/soldier/tris.md2", 474, true},
		{"models/monsters/soldier/tris.md2", 10, false},
		{"models/monsters/infantry/tris.md2", 178, true},
		{"models/monsters/custom/tris.md2", 178, false},
		{"models/items/tris.md2", 178, false},
	} {
		if got := MonsterDead(tc.path, tc.frame); got != tc.dead {
			t.Fatalf("%s frame %d: dead=%v", tc.path, tc.frame, got)
		}
	}
}

func TestMonsterDeathBoundariesAndModelNames(t *testing.T) {
	for _, tc := range []struct {
		model       string
		first, last int
	}{
		{"berserk", 223, 243}, {"brain", 123, 145}, {"bitch", 48, 82},
		{"gladiatr", 61, 82}, {"medic", 147, 176}, {"mutant", 15, 33},
		{"float", 104, 116}, {"hover", 162, 172},
	} {
		t.Run(tc.model, func(t *testing.T) {
			d := Decoder{Config: map[int]string{33: "models/monsters/" + tc.model + "/tris.md2"}}
			// A return to a living animation must clear the classification:
			// medics can revive corpses and entity numbers can be reused.
			for _, frame := range []int{tc.first - 1, tc.first, tc.last, tc.last + 1, tc.first - 1} {
				s := d.Snapshot(Frame{Number: 1, Entities: map[int]Entity{7: {Number: 7, Model: 1, Frame: frame, Solid: 8290}}})
				dead := frame >= tc.first && frame <= tc.last
				if (len(s.Defeated) == 1) != dead || (len(s.Enemies) == 0) != dead || len(s.Obstacles) != 1 {
					t.Fatalf("frame%d: %+v", frame, s)
				}
			}
		})
	}
	for _, model := range []string{"custom", "chick", "gladiator", "berserker"} {
		if monsterDeathAnimation(model, 70) {
			t.Fatalf("unverified model %s suppressed", model)
		}
	}
}

func TestSoldierDeathBurstRemainsAnObservedThreat(t *testing.T) {
	d := Decoder{Config: map[int]string{33: "models/monsters/soldier/tris.md2"}}
	for _, trial := range []struct {
		frame  int
		solid  uint16
		threat bool
	}{{292, 8290, false}, {293, 8290, true}, {294, 8290, true}, {296, 8290, true}, {297, 8290, false}, {293, 0, false}} {
		s := d.Snapshot(Frame{Number: 6742, Entities: map[int]Entity{
			329: {Number: 329, Model: 1, Frame: trial.frame, Solid: trial.solid, Skin: 5},
		}})
		if len(s.Defeated) != 1 || s.Defeated[0].ID != 329 || (len(s.Enemies) == 1) != trial.threat {
			t.Fatalf("frame %d, solid %d: defeated %v, enemies %v", trial.frame, trial.solid, s.Defeated, s.Enemies)
		}
	}
}
