package main

import "fmt"

const (
	maxCubes     = 1000
	defaultCubes = 48

	maxSeed     = 999_999_999
	randomSeeds = 10_000 // random seeds stay below this, so they are easy to retype
)

// number is a value on the start screen that the user can type or step through.
type number struct {
	value    int
	min, max int  // limits for stepping; typing can go below min, down to 0
	typing   bool // the next digit is appended instead of starting a new number
}

// digit types one digit. A digit that would take the value over max is ignored.
func (n *number) digit(d int) {
	if !n.typing {
		n.value = 0
		n.typing = true
	}
	if next := n.value*10 + d; next <= n.max {
		n.value = next
	}
}

func (n *number) backspace() {
	n.value /= 10
	n.typing = true
}

func (n *number) add(step int) { n.set(n.value + step) }

func (n *number) set(value int) {
	n.value = min(n.max, max(n.min, value))
	n.typing = false
}

// repeater turns a held key or button into a series of steps.
type repeater struct {
	held bool
	wait float64
}

func (r *repeater) fire(down bool, dt float64) bool {
	if !down {
		r.held = false
		return false
	}
	if !r.held {
		r.held, r.wait = true, 0.4
		return true
	}
	if r.wait -= dt; r.wait <= 0 {
		r.wait = 0.04
		return true
	}
	return false
}

// cubesText is the number with the noun in the right Polish form.
func cubesText(n int) string {
	switch {
	case n == 1:
		return "1 kostka"
	case n%10 >= 2 && n%10 <= 4 && (n%100 < 12 || n%100 > 14):
		return fmt.Sprintf("%d kostki", n)
	}
	return fmt.Sprintf("%d kostek", n)
}
