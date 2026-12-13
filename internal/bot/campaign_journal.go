package bot

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"

	"q2coopbot/internal/policy"
	"q2coopbot/internal/quake"
)

// Compact control records are evaluation evidence. They deliberately have
// a separate JSON key from the full training observation and action contract.
type campaignControl struct {
	Selection  *policy.Selection `json:"selection,omitempty"`
	Proposed   quake.UserCmd     `json:"proposed_command"`
	Changed    bool              `json:"command_changed"`
	RouteSteps int               `json:"route_steps"`
}

func compactControl(c *policy.Capture, steps int) *campaignControl {
	if c == nil {
		return nil
	}
	r := &campaignControl{Proposed: c.ProposedCommand, Changed: c.Changed, RouteSteps: steps}
	if c.Selection != nil {
		s := *c.Selection
		s.Sample, s.Candidate = nil, nil
		r.Selection = &s
	}
	return r
}

const campaignHistory = 12

// Keep collision inputs even when the entity is behind cover. Monsters,
// barrels and non-hostile NPCs all affect player prediction. Decorative
// fields (animation, skin, model, etc.) are not needed by SolidBounds.
func compactCollisionBodies(src []quake.Object) []quake.Object {
	var out []quake.Object
	for _, o := range src {
		if o.Solid == 0 || o.Solid == 31 {
			continue // BSP solids are in Snapshot.Movers.
		}
		out = append(out, quake.Object{ID: o.ID, Origin: o.Origin, Solid: o.Solid})
	}
	return out
}

// Serialize before the next tick can mutate shared planner slices. Event
// windows use the original trace schema. Overlapping windows are merged.
type campaignJournal struct {
	navigationOnly                bool
	dst                           io.Writer
	zip                           *gzip.Writer
	file                          *os.File
	history                       [campaignHistory][]byte
	next, size, after, generation int
	lastHealth                    int16
}

func newCampaignJournal(path string, navigationOnly bool) (*campaignJournal, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	z, err := gzip.NewWriterLevel(f, campaignTraceLevel(navigationOnly))
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return &campaignJournal{file: f, zip: z, dst: z, navigationOnly: navigationOnly}, nil
}

// Keep full geometry and route context around incidents. A navigation
// event contains a control summary instead of a training observation.
func (j *campaignJournal) eventControl(c *policy.Capture, summary *campaignControl) (*policy.Capture, *campaignControl) {
	if j.navigationOnly {
		return nil, summary
	}
	return c, nil
}

func campaignTraceLevel(navigationOnly bool) int {
	if navigationOnly {
		return 5
	}
	return gzip.BestSpeed
}

func (j *campaignJournal) Close() error {
	return errors.Join(j.zip.Close(), j.file.Close())
}

func (j *campaignJournal) observe(generation int, hp int16, stall *CampaignStall, entry any) error {
	if j.generation != generation {
		j.generation, j.size, j.next, j.after, j.lastHealth = generation, 0, 0, 0, hp
	}
	incident := stall != nil || j.lastHealth > 0 && (hp <= 0 || int(j.lastHealth)-int(hp) >= 20)
	j.lastHealth = hp
	row, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	row = append(row, '\n')
	if incident {
		for j.size > 0 {
			index := (j.next - j.size + campaignHistory) % campaignHistory
			if _, err := j.dst.Write(j.history[index]); err != nil {
				return err
			}
			j.history[index] = nil
			j.size--
		}
		j.after = 6 // event and five following observations
	}
	if j.after > 0 {
		j.after--
		_, err = j.dst.Write(row)
		return err
	}
	j.history[j.next] = row
	j.next = (j.next + 1) % campaignHistory
	j.size = min(j.size+1, campaignHistory)
	return nil
}
