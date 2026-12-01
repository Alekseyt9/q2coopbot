package bot

import (
	"testing"

	"q2coopbot/internal/quake"
)

func TestApproachesBase2ReturnButtonUsesPlayerHull(t *testing.T) {
	bounds := quake.BSPModel{Min: quake.Vec3{913, 2288, -232}, Max: quake.Vec3{920, 2320, -200}}
	for _, test := range []struct {
		name string
		from quake.Vec3
		step quake.Vec3
		want bool
	}{
		{"eastward collision", quake.Vec3{878, 2308, -231.875}, quake.Vec3{30, 0, 0}, true},
		{"braking margin", quake.Vec3{864, 2308, -231.875}, quake.Vec3{30, 0, 0}, true},
		{"before margin", quake.Vec3{848, 2308, -231.875}, quake.Vec3{30, 0, 0}, false},
		{"departing from button", quake.Vec3{897, 2308, -231.875}, quake.Vec3{-20, 0, 0}, false},
		{"outside button lane", quake.Vec3{890, 2350, -231.875}, quake.Vec3{30, 0, 0}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := approachesBase2ReturnButton(test.from, test.step, bounds); got != test.want {
				t.Fatalf("got %t, want %t", got, test.want)
			}
		})
	}
}
