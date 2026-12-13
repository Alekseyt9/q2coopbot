package quake

import "math"

// A brush is culled only by an exact axial plane. Every candidate still
// goes through the original convex clipper in the original BSP order.
// Large queries, unusually complex maps and mover submodels use the full list.
const (
	brushCellWidth      = 160
	brushCellHalo       = 72
	brushGridReferences = 750000
)

type brushCell [3]int
type brushGrid struct {
	source []int
	cells  map[brushCell][]int
}

type cellRange struct {
	lo, hi brushCell
	global bool
}

func (c *CollisionMap) brushCells(b bspBrush) cellRange {
	low, high := Vec3{-1e8, -1e8, -1e8}, Vec3{1e8, 1e8, 1e8}
	for i := b.first; i < b.first+b.count; i++ {
		p := c.planes[c.sides[i]]
		for a := range low {
			if p.normal[(a+1)%3] != 0 || p.normal[(a+2)%3] != 0 {
				continue
			}
			switch p.normal[a] {
			case 1:
				high[a] = min(high[a], p.dist)
			case -1:
				low[a] = max(low[a], -p.dist)
			}
		}
	}
	var r cellRange
	size := 1
	for a := range low {
		if !(low[a] >= -1e6 && high[a] <= 1e6 && low[a] <= high[a]) {
			return cellRange{global: true}
		}
		// The extra unit covers the native trace epsilon and endpoint ties.
		r.lo[a] = int(math.Floor((low[a] - brushCellHalo - 1) / brushCellWidth))
		r.hi[a] = int(math.Floor((high[a] + brushCellHalo + 1) / brushCellWidth))
		size *= r.hi[a] - r.lo[a] + 1
		if size > 2048 {
			return cellRange{global: true}
		}
	}
	return r
}

func (r cellRange) each(visit func(brushCell)) {
	for x := r.lo[0]; x <= r.hi[0]; x++ {
		for y := r.lo[1]; y <= r.hi[1]; y++ {
			for z := r.lo[2]; z <= r.hi[2]; z++ {
				visit(brushCell{x, y, z})
			}
		}
	}
}

func (c *CollisionMap) buildBrushGrid() {
	c.grid = nil
	if len(c.worldBrushes) < 32 || len(c.worldBrushes) > brushGridReferences {
		return
	}
	ranges := make([]cellRange, len(c.worldBrushes))
	counts := make(map[brushCell]int)
	large, refs := 0, 0
	for i, j := range c.worldBrushes {
		r := c.brushCells(c.brushes[j])
		ranges[i] = r
		if r.global {
			large++
			continue
		}
		r.each(func(cell brushCell) { counts[cell]++; refs++ })
		if refs > brushGridReferences || len(counts) > 65000 {
			return
		}
	}
	if len(counts) == 0 || large > (brushGridReferences-refs)/len(counts) {
		return
	}
	cells := make(map[brushCell][]int, len(counts))
	backing := make([]int, refs+large*len(counts))
	for k, n := range counts {
		count := n + large
		cells[k] = backing[:0:count]
		backing = backing[count:]
	}
	for i, r := range ranges {
		add := func(key brushCell) { cells[key] = append(cells[key], c.worldBrushes[i]) }
		if r.global {
			for k := range counts {
				add(k)
			}
		} else {
			r.each(add)
		}
	}
	c.grid = &brushGrid{source: c.worldBrushes, cells: cells}
}

func (c *CollisionMap) nearbyBrushes(from, to, mins, maxs Vec3) []int {
	idx := c.grid
	// moverCollision makes shallow copies with a different brush list.
	if idx == nil || len(c.worldBrushes) != len(idx.source) || len(c.worldBrushes) == 0 || &idx.source[0] != &c.worldBrushes[0] {
		return c.worldBrushes
	}
	var cell brushCell
	for axis := range from {
		lo := min(from[axis], to[axis]) + mins[axis]
		hi := max(from[axis], to[axis]) + maxs[axis]
		if !(lo >= -1e6 && hi <= 1e6 && lo <= hi) {
			return c.worldBrushes
		}
		center := math.Floor((lo + hi) * .5 / brushCellWidth)
		if lo < center*brushCellWidth-brushCellHalo || hi > (center+1)*brushCellWidth+brushCellHalo {
			return c.worldBrushes
		}
		cell[axis] = int(center)
	}
	if list, ok := idx.cells[cell]; ok {
		return list
	}
	return c.worldBrushes
}
