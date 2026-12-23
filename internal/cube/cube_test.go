package cube

import (
	"math/rand/v2"
	"testing"
)

func allMoves() []Move {
	var out []Move
	for axis := range 3 {
		for _, layer := range []int{-1, 1} {
			for _, turns := range []int{1, -1, 2, -2} {
				out = append(out, Move{axis, layer, turns})
			}
		}
	}
	return out
}

func TestQuarterTurnMovesTwentyStickers(t *testing.T) {
	for axis := range 3 {
		for side := range 2 {
			seen := map[int]bool{}
			moved := 0
			for from, to := range quarter[axis][side] {
				seen[to] = true
				if from != to {
					moved++
				}
			}
			if len(seen) != 54 {
				t.Errorf("axis %d side %d: not a permutation", axis, side)
			}
			// 8 around the centre of the turned face and 12 on its sides.
			if moved != 20 {
				t.Errorf("axis %d side %d: %d stickers moved, want 20", axis, side, moved)
			}
		}
	}
}

func TestInverseUndoesMove(t *testing.T) {
	for _, m := range allMoves() {
		s := Solved()
		s.Apply(m)
		if s.IsSolved() {
			t.Errorf("%+v left the cube solved", m)
		}
		s.Apply(m.Inverse())
		if s != Solved() {
			t.Errorf("%+v was not undone by its inverse", m)
		}
	}
}

// The order of R U R' U' is a known property of the real puzzle: 6.
func TestCommutatorHasOrderSix(t *testing.T) {
	r := Move{Axis: 0, Layer: 1, Turns: -1}
	u := Move{Axis: 1, Layer: 1, Turns: -1}
	s := Solved()
	for i := 1; i <= 6; i++ {
		for _, m := range []Move{r, u, r.Inverse(), u.Inverse()} {
			s.Apply(m)
		}
		if got, want := s.IsSolved(), i == 6; got != want {
			t.Fatalf("after %d repetitions IsSolved = %v, want %v", i, got, want)
		}
	}
}

// A clockwise turn of the right face carries the front stickers up.
func TestRightTurnDirection(t *testing.T) {
	s := Solved()
	s.Apply(Move{Axis: 0, Layer: 1, Turns: -1})
	for i, f := range Facelets {
		if f.Face == Up && f.Pos[0] == 1 && s[i] != Front {
			t.Fatalf("up sticker %v has colour %d, want %d", f.Pos, s[i], Front)
		}
	}
}

func TestScramble(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 200 {
		moves := Scramble(rng, 20)
		s := Solved()
		for i, m := range moves {
			if i > 0 && m.Axis == moves[i-1].Axis {
				t.Fatal("two moves in a row share an axis")
			}
			s.Apply(m)
		}
		if s.IsSolved() || s.Entropy() < 1 {
			t.Fatalf("scramble left entropy at %.2f", s.Entropy())
		}
	}
	s := Solved()
	if s.Entropy() != 0 {
		t.Fatalf("solved entropy = %v, want 0", s.Entropy())
	}
}
