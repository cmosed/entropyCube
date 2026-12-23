package field

import (
	"slices"
	"testing"
)

func TestLayoutHasDistinctCells(t *testing.T) {
	for _, n := range []int{0, 1, 2, 7, 48, 1000} {
		cells := layout(7, n)
		if len(cells) != n {
			t.Fatalf("layout(%d) returned %d cells", n, len(cells))
		}
		seen := map[[2]int]bool{}
		for _, c := range cells {
			seen[[2]int{c.i, c.j}] = true
			if c.height < 0 || c.height > relief {
				t.Errorf("height %v is out of range", c.height)
			}
		}
		if len(seen) != n {
			t.Errorf("n=%d: only %d distinct cells", n, len(seen))
		}
	}
}

func TestAddingCubesKeepsTheOthersInPlace(t *testing.T) {
	big := layout(3, 400)
	for n := range 400 {
		if !slices.Equal(layout(3, n), big[:n]) {
			t.Fatalf("the first %d cells changed when more were added", n)
		}
	}
}

func TestSeedChangesLayout(t *testing.T) {
	if slices.Equal(layout(1, 30), layout(2, 30)) {
		t.Fatal("two seeds gave the same layout")
	}
}

func TestEveryCubeCyclesBetweenSolvedAndScrambled(t *testing.T) {
	f := New(11, 60)
	const dt = 1.0 / 60
	const cycles = 5
	solvedAgain := make([]int, len(f.Cubes))
	for range int((cycles + 1) * Period / dt) {
		before := make([]phase, len(f.Cubes))
		for i := range f.Cubes {
			before[i] = f.Cubes[i].phase
		}
		f.Advance(dt)
		for i := range f.Cubes {
			c := &f.Cubes[i]
			switch {
			case c.phase == solved && !c.State.IsSolved():
				t.Fatalf("cube %d rests as solved but is not", i)
			case c.phase == scrambled && c.State.Entropy() < 1:
				t.Fatalf("cube %d rests as scrambled with entropy %.2f", i, c.State.Entropy())
			case c.phase == solved && before[i] == solving:
				solvedAgain[i]++
			}
		}
	}
	for i, n := range solvedAgain {
		if n < cycles {
			t.Errorf("cube %d finished %d cycles, want at least %d", i, n, cycles)
		}
	}
}

func TestLongFrameMatchesShortFrames(t *testing.T) {
	a, b := New(5, 20), New(5, 20)
	a.Advance(40)
	for range 4000 {
		b.Advance(0.01)
	}
	for i := range a.Cubes {
		if a.Cubes[i].State != b.Cubes[i].State {
			t.Fatalf("cube %d depends on the frame rate", i)
		}
	}
}
