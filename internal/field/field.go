// Package field arranges cubes procedurally and runs each of them through an
// endless cycle: solved, scrambling, scrambled, solving, solved again.
package field

import (
	"math/rand/v2"

	"entropyCube/internal/cube"
)

const (
	scrambleMoves = 20
	turnTime      = 0.30 // seconds per move
	solvedTime    = 2.0  // seconds a cube rests when solved
	scrambledTime = 1.0  // seconds a cube rests when scrambled

	// Period is the length of one full cycle, the same for every cube.
	Period = solvedTime + scrambledTime + 2*scrambleMoves*turnTime

	waveStep = 0.8 // seconds the cycle lags behind per cell away from the middle
	jitter   = 0.6 // extra random lag, in seconds
)

type phase int

const (
	solved phase = iota
	scrambling
	scrambled
	solving
)

// Cube is one cube of the field.
type Cube struct {
	Pos   [3]float64 // centre; the unit is the edge of one cubie
	State cube.State

	rng   *rand.Rand
	phase phase
	clock float64 // seconds into the current phase or move
	moves []cube.Move
	step  int
}

// Field is a set of cubes.
type Field struct {
	Cubes  []Cube
	Lowest float64 // height of the lowest centre
}

// New lays out n solved cubes. The same seed always gives the same field.
func New(seed uint64, n int) *Field {
	cells := layout(seed, n)
	furthest := 0.0
	for _, c := range cells {
		furthest = max(furthest, c.dist)
	}
	// In a big field the wave speeds up, so that the edge is never more than
	// half a cycle behind the middle.
	step := waveStep
	if furthest*step > Period/2 {
		step = Period / 2 / furthest
	}

	f := &Field{Cubes: make([]Cube, len(cells))}
	for i, c := range cells {
		if i == 0 || c.height < f.Lowest {
			f.Lowest = c.height
		}
		rng := rand.New(rand.NewPCG(seed, uint64(i)))
		f.Cubes[i] = Cube{
			Pos:   [3]float64{float64(c.i) * Spacing, c.height, float64(c.j) * Spacing},
			State: cube.Solved(),
			rng:   rng,
			// A clock below zero makes the first rest longer.
			clock: -c.dist*step - jitter*rng.Float64(),
		}
	}
	return f
}

// Advance moves every cube forward by dt seconds.
func (f *Field) Advance(dt float64) {
	for i := range f.Cubes {
		f.Cubes[i].advance(dt)
	}
}

// Stats returns the number of solved cubes and the mean entropy in bits.
func (f *Field) Stats() (solvedCubes int, entropy float64) {
	for i := range f.Cubes {
		c := &f.Cubes[i]
		if c.phase == solved {
			solvedCubes++
		}
		entropy += c.State.Entropy()
	}
	return solvedCubes, entropy / float64(max(1, len(f.Cubes)))
}

// Turn returns the move in progress and how much of it is done, from 0 to 1.
// ok is false while the cube rests.
func (c *Cube) Turn() (m cube.Move, done float64, ok bool) {
	switch c.phase {
	case scrambling:
		return c.moves[c.step], c.clock / turnTime, true
	case solving:
		return c.moves[c.step].Inverse(), c.clock / turnTime, true
	}
	return cube.Move{}, 0, false
}

func (c *Cube) advance(dt float64) {
	c.clock += dt
	// The remainder carries over, so cubes never drift out of step.
	for c.clock >= c.duration() {
		c.clock -= c.duration()
		c.next()
	}
}

func (c *Cube) duration() float64 {
	switch c.phase {
	case solved:
		return solvedTime
	case scrambled:
		return scrambledTime
	}
	return turnTime
}

func (c *Cube) next() {
	switch c.phase {
	case solved:
		c.moves = cube.Scramble(c.rng, scrambleMoves)
		c.step = 0
		c.phase = scrambling
	case scrambling:
		c.State.Apply(c.moves[c.step])
		if c.step == len(c.moves)-1 {
			c.phase = scrambled // step stays on the last move, where solving starts
		} else {
			c.step++
		}
	case scrambled:
		c.phase = solving
	case solving:
		c.State.Apply(c.moves[c.step].Inverse())
		if c.step == 0 {
			c.phase = solved
		} else {
			c.step--
		}
	}
}
