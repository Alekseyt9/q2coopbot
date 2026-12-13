package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestPalaceObjectiveRequiresInventoryHistory(t *testing.T) {
	makeRow := func(level string, f, i, hp int, items ...string) string {
		var inv strings.Builder
		inv.WriteString(`"inventory_known":true,"inventory":[{"name":"Blaster","count":1}`)
		for _, k := range items {
			fmt.Fprintf(&inv, `,{"name":"%s","count":1}`, k)
		}
		inv.WriteString(`],"weapon":"Blaster"`)
		return strings.Replace(observation(level, 20+i, i, f, hp), `"weapon":"Blaster"`, inv.String(), 1)
	}
	for _, tc := range []struct {
		name    string
		middle  string
		success bool
	}{
		{"both sockets", makeRow("city2", 3, 0, 45, "Data Spinner") + makeRow("city2", 4, 0, 45), true},
		{"only CD", makeRow("city2", 3, 0, 45, "Data Spinner"), false},
		{"lost on death", makeRow("city2", 3, 0, 0) + makeRow("city2", 4, 0, 100), false},
		{"repeated same frame", makeRow("city2", 2, 0, 45), false},
		{"missing inventory", observation("city2", 20, 0, 3, 45), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := makeRow("city2", 2, 0, 45, "Data CD", "Data Spinner") + tc.middle + makeRow("city2", 5, 0, 45, "Data Spinner") + makeRow("city3", 1, 1, 45, "Data Spinner") + makeRow("city3", 2, 1, 45) + makeRow("boss1", 1, 2, 100)
			r, err := analyze(strings.NewReader(s), []string{"city2", "city3", "boss1"}, nil)
			if err != nil || r.Matched != 3 || !r.Visits[1].ObjectiveConfirmed || r.Visits[0].ObjectiveConfirmed != tc.success || (len(r.ObjectiveWarnings) == 0) != tc.success {
				t.Fatal(err, r.ObjectiveWarnings)
			}
		})
	}
	s := makeRow("city3", 1, 0, 100, "Data CD") + makeRow("city2", 1, 1, 100)
	if r, err := analyze(strings.NewReader(s), []string{"city3", "city2"}, nil); err != nil || len(r.ObjectiveWarnings) != 1 {
		t.Fatal("missing CD on return", err, r.ObjectiveWarnings)
	}
}
