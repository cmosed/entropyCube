// entropyCube shows a procedurally arranged field of Rubik's cubes in an
// orthographic view. Every cube keeps scrambling and solving itself.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	count := flag.Int("n", 0, fmt.Sprintf("liczba kostek od 1 do %d; pomija ekran startowy", maxCubes))
	seed := flag.Int("seed", rand.IntN(randomSeeds), fmt.Sprintf("seed układu od 0 do %d; bez parametru losowy", maxSeed))
	flag.Parse()
	if *seed < 0 || *seed > maxSeed {
		fmt.Fprintf(os.Stderr, "-seed musi być liczbą od 0 do %d\n", maxSeed)
		os.Exit(2)
	}

	a := newApp(*seed)
	if *count != 0 {
		if *count < 1 || *count > maxCubes {
			fmt.Fprintf(os.Stderr, "-n musi być liczbą od 1 do %d\n", maxCubes)
			os.Exit(2)
		}
		a.count.set(*count)
		a.start()
	}

	ebiten.SetWindowTitle("entropyCube")
	ebiten.SetWindowSize(1280, 800)
	ebiten.SetWindowSizeLimits(720, 480, -1, -1)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(ebiten.SyncWithFPS)
	if err := ebiten.RunGame(a); err != nil {
		log.Fatal(err)
	}
}
