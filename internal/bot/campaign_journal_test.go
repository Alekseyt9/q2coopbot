package bot

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"testing"

	"q2coopbot/internal/policy"
	"q2coopbot/internal/quake"
)

func TestCompactJournalPreservesCollisionGeometry(t *testing.T) {
	src := []quake.Object{
		{ID: 330, Origin: quake.Vec3{-530.375, 753.5, 16}, Solid: 8291, Frame: 19, Class: "npc"},
		{ID: 2, Solid: 0}, {ID: 3, Solid: 31},
		{ID: 307, Origin: quake.Vec3{-640, 672, -75}, Solid: 11298},
	}
	got := compactCollisionBodies(src)
	if len(got) != 2 || got[0].Frame != 0 || got[0].Class != "" || src[0].Frame != 19 || got[1] != src[3] {
		t.Fatal(got)
	}
	for _, i := range []int{0, 1} {
		o := src[3*i]
		if got[i].ID != o.ID || got[i].Origin != o.Origin || got[i].Solid != o.Solid {
			t.Fatal(got)
		}
	}
}

func TestCampaignJournalRollingHistoryAndOverlappingEvents(t *testing.T) {
	var out bytes.Buffer
	j := campaignJournal{dst: &out}
	for i := 1; i <= 38; i++ {
		generation, hp := 1, int16(100)
		if i >= 19 {
			hp = 50
		}
		if i >= 22 {
			hp = 0
		}
		if i >= 31 {
			generation, hp = 2, 100
		}
		var stall *CampaignStall
		if i == 33 {
			stall = &CampaignStall{}
		}
		if err := j.observe(generation, hp, stall, i); err != nil {
			t.Fatal(err)
		}
	}
	var got, want []int
	for i := 7; i <= 27; i++ {
		want = append(want, i)
	}
	for i := 31; i <= 38; i++ {
		want = append(want, i)
	}
	dec := json.NewDecoder(&out)
	for {
		var n int
		if err := dec.Decode(&n); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		got = append(got, n)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("window mismatch: %v", got)
	}
}

func TestCampaignControlLeavesOriginalActionIntact(t *testing.T) {
	c := policy.Capture{Changed: true, Selection: &policy.Selection{Owner: "provider", Sample: &policy.Sample{}, Candidate: &policy.Action{}}}
	r := compactControl(&c, 127)
	if !r.Changed || r.RouteSteps != 127 || r.Selection.Owner != "provider" || r.Selection.Candidate != nil ||
		r.Selection.Sample != nil || c.Selection.Candidate == nil || c.Selection.Sample == nil {
		t.Fatal("projection mutated or leaked the training sample")
	}
	j := campaignJournal{navigationOnly: true}
	if training, summary := j.eventControl(&c, r); training != nil || summary != r {
		t.Fatal("navigation event included training data")
	}
	j.navigationOnly = false
	if training, summary := j.eventControl(&c, r); training != &c || summary != nil {
		t.Fatal("lost original event")
	}
}
