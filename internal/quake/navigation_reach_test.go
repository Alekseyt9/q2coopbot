package quake

import (
	"math/rand"
	"testing"
)

func TestReachableStartsMatchesDirectedRoute(t *testing.T) {
	r := rand.New(rand.NewSource(90))
	for count := 2; count < 35; count += 4 {
		n := Navigator{Areas: make([]Area, count), Edges: make([][]Edge, count)}
		for i := 1; i < count; i++ {
			at := Vec3{float64(i * 100), 0, 0}
			n.Areas[i] = Area{Min: at, Max: at, Center: at}
			for j := 1; j < count; j++ {
				if r.Intn(10) == 0 {
					n.Edges[i] = append(n.Edges[i], Edge{To: j, Kind: 2 + r.Intn(5), Cost: r.Intn(25)})
				}
			}
		}
		for goal := 1; goal < count; goal++ {
			ok := n.ReachableStarts(n.Areas[goal].Center)
			for src := 1; src < count; src++ {
				if _, want := n.Route(n.Areas[src].Center, n.Areas[goal].Center); want != ok[src] {
					t.Fatalf("reachability mismatch %d -> %d, want %v", src, goal, want)
				}
			}
		}
		if n.ReachableStarts(Vec3{30000, 0, 0}) != nil {
			t.Fatal("area outside AAS marked reachable")
		}
	}
}
