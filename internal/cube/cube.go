// Package cube models a 3x3x3 Rubik's cube as 54 coloured stickers.
//
// Axes: x points right, y up, z towards the viewer. A face is numbered
// axis*2, plus 1 for the negative side, and a sticker's colour is the number
// of the face it belongs to when the cube is solved.
package cube

import (
	"math"
	"math/rand/v2"
)

const (
	Right = iota // +x
	Left         // -x
	Up           // +y
	Down         // -y
	Front        // +z
	Back         // -z
)

// Facelet is a sticker slot: the cubie it sits on and the face it looks out of.
type Facelet struct {
	Pos  [3]int // every coordinate is -1, 0 or 1
	Face int
}

// Facelets lists all slots; those of face f are Facelets[f*9 : f*9+9].
var Facelets = buildFacelets()

// quarter[axis][side] maps a slot to the slot its sticker lands in after a +90°
// turn (right-hand rule) of an outer layer; side 0 is layer -1, side 1 is layer +1.
var quarter = buildQuarterTurns()

// State holds the colour in every slot.
type State [54]uint8

// Move turns one outer layer.
type Move struct {
	Axis  int // 0 = x, 1 = y, 2 = z
	Layer int // -1 or +1
	Turns int // quarter turns, right-hand rule: ±1 or ±2
}

// Inverse returns the move that undoes m.
func (m Move) Inverse() Move {
	m.Turns = -m.Turns
	return m
}

// Solved returns a cube with every face in one colour.
func Solved() State {
	var s State
	for i := range s {
		s[i] = uint8(i / 9)
	}
	return s
}

// Apply performs the move.
func (s *State) Apply(m Move) {
	perm := &quarter[m.Axis][(m.Layer+1)/2]
	for range (m.Turns%4 + 4) % 4 {
		old := *s
		for from, to := range perm {
			s[to] = old[from]
		}
	}
}

// IsSolved reports whether every face shows a single colour.
func (s *State) IsSolved() bool {
	for i, c := range s {
		if c != s[i/9*9] {
			return false
		}
	}
	return true
}

// Entropy is the Shannon entropy of the colours on a face, in bits, averaged
// over the six faces. It is 0 for a solved cube.
func (s *State) Entropy() float64 {
	sum := 0.0
	for f := range 6 {
		var count [6]int
		for _, c := range s[f*9 : f*9+9] {
			count[c]++
		}
		for _, n := range count {
			sum += entropyTerm[n]
		}
	}
	return sum / 6
}

// Scramble returns n random moves. Two moves in a row never share an axis, so
// none of them cancels the one before it.
func Scramble(rng *rand.Rand, n int) []Move {
	moves := make([]Move, n)
	axis := rng.IntN(3)
	for i := range moves {
		moves[i] = Move{
			Axis:  axis,
			Layer: rng.IntN(2)*2 - 1,
			Turns: [3]int{1, -1, 2}[rng.IntN(3)],
		}
		axis = (axis + 1 + rng.IntN(2)) % 3
	}
	return moves
}

// entropyTerm[n] is -p*log2(p) for p = n/9.
var entropyTerm = func() (t [10]float64) {
	for n := 1; n < len(t); n++ {
		p := float64(n) / 9
		t[n] = -p * math.Log2(p)
	}
	return t
}()

func buildFacelets() (out [54]Facelet) {
	for face := range 6 {
		k := face / 2
		for i := range 9 {
			var pos [3]int
			pos[k] = 1 - face%2*2
			pos[(k+1)%3] = i%3 - 1
			pos[(k+2)%3] = i/3 - 1
			out[face*9+i] = Facelet{Pos: pos, Face: face}
		}
	}
	return out
}

func buildQuarterTurns() (out [3][2][54]int) {
	slot := make(map[Facelet]int, len(Facelets))
	for i, f := range Facelets {
		slot[f] = i
	}
	for axis := range 3 {
		for side := range 2 {
			for i, f := range Facelets {
				if f.Pos[axis] == side*2-1 {
					f = Facelet{Pos: rotate(f.Pos, axis), Face: rotateFace(f.Face, axis)}
				}
				out[axis][side][i] = slot[f]
			}
		}
	}
	return out
}

// rotate turns a vector by +90° about an axis.
func rotate(v [3]int, axis int) [3]int {
	b, c := (axis+1)%3, (axis+2)%3
	v[b], v[c] = -v[c], v[b]
	return v
}

func rotateFace(face, axis int) int {
	var normal [3]int
	normal[face/2] = 1 - face%2*2
	for k, n := range rotate(normal, axis) {
		switch n {
		case 1:
			return k * 2
		case -1:
			return k*2 + 1
		}
	}
	panic("cube: rotated normal has no direction")
}
