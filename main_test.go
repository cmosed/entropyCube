package main

import (
	"image"
	"math"
	"slices"
	"testing"

	"entropyCube/internal/field"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestNumber(t *testing.T) {
	n := number{value: 48, min: 1, max: 1000}
	typeDigits := func(digits ...int) {
		for _, d := range digits {
			n.digit(d)
		}
	}
	check := func(what string, want int) {
		t.Helper()
		if n.value != want {
			t.Fatalf("%s gave %d, want %d", what, n.value, want)
		}
	}
	typeDigits(1, 2)
	check("typing 1, 2 over 48", 12)
	typeDigits(5, 9)
	check("typing 1259 with a limit of 1000", 125)
	n.set(2000)
	check("setting 2000", 1000)
	n.add(1)
	check("stepping past the limit", 1000)
	for range 4 {
		n.backspace()
	}
	check("clearing the number", 0)
	n.add(-1)
	check("stepping down from an empty number", 1)
}

func TestStartNeedsAtLeastOneCube(t *testing.T) {
	a := newApp(1)
	a.count.value = 0
	a.start()
	if a.running {
		t.Fatal("started with no cubes")
	}
	a.count.value = 3
	a.start()
	if !a.running || len(a.field.Cubes) != 3 {
		t.Fatalf("running = %v with %d cubes, want 3", a.running, len(a.field.Cubes))
	}
}

func positions(f *field.Field) (out [][3]float64) {
	for i := range f.Cubes {
		out = append(out, f.Cubes[i].Pos)
	}
	return out
}

// The typed seed must give the same field as the same seed on the command line,
// from the first layout to the scrambled state.
func TestTypedSeedDecidesTheField(t *testing.T) {
	typed, given := newApp(1), newApp(777)
	if slices.Equal(positions(typed.field), positions(given.field)) {
		t.Fatal("seeds 1 and 777 give the same layout")
	}
	typed.focus(true)
	for range 3 {
		typed.seed.digit(7)
	}
	for _, a := range []*app{typed, given} {
		a.start()
		a.field.Advance(9)
	}
	if !slices.Equal(positions(typed.field), positions(given.field)) {
		t.Fatal("the typed seed gave another layout")
	}
	for i := range given.field.Cubes {
		if typed.field.Cubes[i].State != given.field.Cubes[i].State {
			t.Fatalf("cube %d is scrambled differently", i)
		}
	}
	typed.back()
	if typed.seed.value != 777 {
		t.Fatalf("going back changed the seed to %d", typed.seed.value)
	}
}

func TestLongestSeedFits(t *testing.T) {
	a := newApp(0)
	for range 12 {
		a.seed.digit(9)
	}
	if a.seed.value != maxSeed {
		t.Fatalf("seed = %d, want %d", a.seed.value, maxSeed)
	}
}

func TestCubesText(t *testing.T) {
	for n, want := range map[int]string{
		1: "1 kostka", 2: "2 kostki", 4: "4 kostki", 5: "5 kostek", 12: "12 kostek",
		14: "14 kostek", 21: "21 kostek", 22: "22 kostki", 112: "112 kostek", 1000: "1000 kostek",
	} {
		if got := cubesText(n); got != want {
			t.Errorf("cubesText(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestProjectionIsOrthographic(t *testing.T) {
	cam := camera{yaw: math.Pi / 4, pitch: isometric, scale: 10}
	cam.orient()

	// Moving along the line of sight does not change where a point lands.
	p := vec3{1, 2, 3}
	a, b := cam.project(p), cam.project(p.add(cam.view.mul(50)))
	if !near(a.x, b.x) || !near(a.y, b.y) {
		t.Errorf("depth moved the point from %v to %v", a, b)
	}
	// In the default view the three axes have the same length on screen.
	for k := range 3 {
		var axis vec3
		axis[k] = 1
		q := cam.flatten(axis)
		if got, want := math.Hypot(q.x, q.y), 10*math.Sqrt(2.0/3); !near(got, want) {
			t.Errorf("axis %d is %v long, want %v", k, got, want)
		}
	}
}

func TestFitKeepsEveryCubeInFrame(t *testing.T) {
	frame := image.Rect(20, 60, 900, 500)
	for _, n := range []int{0, 1, 2, 48, 1000} {
		f := field.New(4, n)
		for _, yaw := range []float64{0, 0.8, 2.5} {
			cam := camera{yaw: yaw, pitch: isometric}
			cam.orient()
			cam.scale, cam.offset = cam.fit(f, frame, 1)
			r := reach * cam.scale
			for i := range f.Cubes {
				at := cam.project(vec3(f.Cubes[i].Pos))
				if at.x-r < 20-1e-6 || at.x+r > 900+1e-6 || at.y-r < 60-1e-6 || at.y+r > 500+1e-6 {
					t.Fatalf("n=%d yaw=%v: cube %d at %v leaves the frame", n, yaw, i, at)
				}
			}
		}
	}
}

// Halfway through a move the two blocks must fill the cube without overlapping,
// and the one nearer to the viewer must come last.
func TestSplit(t *testing.T) {
	f := field.New(9, 40)
	turns := 0
	var buf [2]block
	for range 300 {
		f.Advance(0.05)
		for _, yaw := range []float64{0.8, 2.4, 4.0, 5.5} {
			cam := camera{yaw: yaw, pitch: isometric, scale: 1}
			cam.orient()
			for i := range f.Cubes {
				m, _, ok := f.Cubes[i].Turn()
				blocks := split(&f.Cubes[i], &cam, &buf)
				if !ok {
					if len(blocks) != 1 {
						t.Fatal("a resting cube was split")
					}
					continue
				}
				turns++
				volume := 0.0
				var middle [2]float64
				for n, b := range blocks {
					volume += (b.high[0] - b.low[0]) * (b.high[1] - b.low[1]) * (b.high[2] - b.low[2])
					middle[n] = (b.low[m.Axis] + b.high[m.Axis]) / 2 * cam.view[m.Axis]
				}
				if !near(volume, 27) {
					t.Fatalf("blocks fill %v of 27", volume)
				}
				if middle[0] > middle[1] {
					t.Fatalf("move %+v: the nearer block is drawn first", m)
				}
			}
		}
	}
	if turns == 0 {
		t.Fatal("no cube was turning")
	}
}

func TestShadowLiesOnTheGround(t *testing.T) {
	p := vec3{4, 3, -2}
	q := shadowOf(p, -2)
	if !near(q[1], -2) {
		t.Fatalf("shadow at height %v, want -2", q[1])
	}
	d := normalize(p.add(q.mul(-1)))
	for k := range 3 {
		if !near(d[k], toLight[k]) {
			t.Fatalf("shadow falls along %v, light comes from %v", d, toLight)
		}
	}
}
