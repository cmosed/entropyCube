package field

import (
	"cmp"
	"math"
	"slices"
)

const (
	// Spacing is the distance between neighbouring columns. A turning layer
	// reaches 1.5*sqrt(2) = 2.12 from the centre of its cube, so anything over
	// 4.25 keeps neighbours apart whatever they are doing.
	Spacing = 5.2

	raggedness = 2.6  // how far noise pushes the outline in or out, in cells
	relief     = 4.5  // height difference between the lowest and highest cube
	hillSize   = 4.75 // size of the bumps in the relief, in cells
)

// cell is one column of the layout.
type cell struct {
	i, j   int
	dist   float64 // from the middle, in cells
	score  float64 // cells are filled from the lowest score up
	height float64
}

// layout picks n cells of a square grid. They grow outwards from the middle, but
// noise delays some of them, which leaves a ragged outline with gaps. The first
// n cells do not depend on n, so adding a cube never moves the others.
func layout(seed uint64, n int) []cell {
	if n <= 0 {
		return nil
	}
	// A disc of radius r0 holds at least n cells, so no chosen cell scores more
	// than r0+raggedness and none can lie further out than that.
	r0 := math.Sqrt(float64(n)/math.Pi) + 1
	r := int(math.Ceil(r0 + raggedness))
	cells := make([]cell, 0, (2*r+1)*(2*r+1))
	for i := -r; i <= r; i++ {
		for j := -r; j <= r; j++ {
			d := math.Hypot(float64(i), float64(j))
			cells = append(cells, cell{
				i: i, j: j, dist: d,
				score:  d + raggedness*hash(seed, i, j),
				height: relief * hills(seed+1, float64(i)/hillSize, float64(j)/hillSize),
			})
		}
	}
	slices.SortFunc(cells, func(a, b cell) int {
		return cmp.Or(cmp.Compare(a.score, b.score), cmp.Compare(a.i, b.i), cmp.Compare(a.j, b.j))
	})
	return cells[:n]
}

// hills is value noise in [0, 1): random values on a lattice, blended smoothly.
func hills(seed uint64, x, y float64) float64 {
	fx, fy := math.Floor(x), math.Floor(y)
	i, j := int(fx), int(fy)
	u, v := smooth(x-fx), smooth(y-fy)
	low := lerp(hash(seed, i, j), hash(seed, i+1, j), u)
	high := lerp(hash(seed, i, j+1), hash(seed, i+1, j+1), u)
	return lerp(low, high, v)
}

// hash turns a lattice point into a number in [0, 1).
func hash(seed uint64, i, j int) float64 {
	h := seed*0x9E3779B97F4A7C15 ^ uint64(int64(i))*0xBF58476D1CE4E5B9 ^ uint64(int64(j))*0x94D049BB133111EB
	h = (h ^ h>>30) * 0xBF58476D1CE4E5B9
	h = (h ^ h>>27) * 0x94D049BB133111EB
	h ^= h >> 31
	return float64(h>>11) / (1 << 53)
}

func smooth(t float64) float64     { return t * t * (3 - 2*t) }
func lerp(a, b, t float64) float64 { return a + (b-a)*t }
