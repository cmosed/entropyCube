package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"

	"entropyCube/internal/field"
)

var (
	inkColor   = color.RGBA{0x1B, 0x1D, 0x21, 0xFF}
	mutedColor = color.RGBA{0x55, 0x5D, 0x66, 0xFF}
	stripColor = color.RGBA{0xCD, 0xD1, 0xD5, 0xE8} // backgroundColor at 91%, premultiplied
	quietColor = color.RGBA{0xCF, 0xD5, 0xDB, 0xFF}
	hoverColor = color.RGBA{0xBD, 0xC5, 0xCD, 0xFF}
	startColor = color.RGBA{0x14, 0x5A, 0xCC, 0xFF}
	inputColor = color.RGBA{0xFA, 0xFB, 0xFC, 0xFF}

	regularFont = mustFont(goregular.TTF)
	boldFont    = mustFont(gobold.TTF)
)

func mustFont(ttf []byte) *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		panic(err)
	}
	return src
}

// app is the whole program: a start screen where the number of cubes and the seed
// are chosen, with the field as a live preview, and then the running view.
type app struct {
	running bool
	paused  bool
	hideHUD bool
	field   *field.Field
	cam     camera
	zoom    float64

	count, seed number
	onSeed      bool // the keyboard edits the seed, not the number of cubes

	last         time.Time
	settled      bool // the camera has been placed at least once
	dragging     bool
	dragX, dragY int
	more, less   repeater

	width, height int     // window size in pixels
	dpi           float64 // pixels per logical pixel

	canvas  *ebiten.Image // the scene, drawn at supersample times the window size
	painter painter
	shapes  mesh
}

func newApp(seed int) *app {
	a := &app{
		zoom: 1, dpi: 1,
		count: number{value: defaultCubes, min: 1, max: maxCubes},
		seed:  number{value: seed, max: maxSeed},
	}
	a.resetView()
	a.rebuild()
	return a
}

func (a *app) resetView() {
	a.cam.yaw, a.cam.pitch = math.Pi/4, isometric
	a.zoom = 1
}

func (a *app) rebuild() { a.field = field.New(uint64(a.seed.value), a.count.value) }

func (a *app) randomSeed() { a.seed.set(rand.IntN(randomSeeds)) }

// focus chooses the number that the keyboard edits. The first digit typed there
// starts a new value.
func (a *app) focus(onSeed bool) {
	a.onSeed = onSeed
	a.count.typing, a.seed.typing = false, false
}

func (a *app) start() {
	if a.count.value < 1 {
		return
	}
	a.rebuild()
	a.running, a.paused, a.dragging = true, false, false
}

// back returns to the start screen, where the cubes stand solved.
func (a *app) back() {
	a.running, a.dragging = false, false
	a.focus(false)
	a.zoom = 1
	a.rebuild()
}

func (a *app) Layout(outsideWidth, outsideHeight int) (int, int) {
	a.dpi = ebiten.Monitor().DeviceScaleFactor()
	a.width = max(1, int(math.Ceil(float64(outsideWidth)*a.dpi)))
	a.height = max(1, int(math.Ceil(float64(outsideHeight)*a.dpi)))
	return a.width, a.height
}

func (a *app) Update() error {
	now := time.Now()
	dt := 0.0
	if !a.last.IsZero() {
		dt = min(0.1, now.Sub(a.last).Seconds())
	}
	a.last = now

	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		a.randomSeed()
		a.rebuild()
	}
	if a.running {
		a.updateRunning(dt)
	} else {
		a.updatePicker(dt)
	}
	a.updateCamera(dt)
	return nil
}

func (a *app) updateRunning(dt float64) {
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		a.back()
		return
	case inpututil.IsKeyJustPressed(ebiten.KeySpace):
		a.paused = !a.paused
	case inpututil.IsKeyJustPressed(ebiten.KeyH):
		a.hideHUD = !a.hideHUD
	case inpututil.IsKeyJustPressed(ebiten.KeyV):
		a.resetView()
	}
	if _, wheel := ebiten.Wheel(); wheel != 0 {
		a.zoom = min(12, max(0.4, a.zoom*math.Pow(1.12, wheel)))
	}
	if !a.paused {
		a.field.Advance(dt)
	}
}

func (a *app) updatePicker(dt float64) {
	countBefore, seedBefore := a.count.value, a.seed.value
	ui := a.pickerLayout()
	cursor := image.Pt(ebiten.CursorPosition())
	clicked := func(r image.Rectangle) bool {
		return inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && cursor.In(r)
	}
	pressed := func(keys ...ebiten.Key) bool { return slices.ContainsFunc(keys, ebiten.IsKeyPressed) }

	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyTab):
		a.focus(!a.onSeed)
	case clicked(ui.seed):
		a.focus(true)
	case clicked(ui.count) || clicked(ui.less) || clicked(ui.more):
		a.focus(false)
	case clicked(ui.random):
		a.randomSeed()
	}
	active := &a.count
	if a.onSeed {
		active = &a.seed
	}

	for _, r := range ebiten.AppendInputChars(nil) {
		if r >= '0' && r <= '9' {
			active.digit(int(r - '0'))
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		active.backspace()
	}
	step := 1
	if pressed(ebiten.KeyShift) {
		step = 10
	}
	// Pressing a button has just moved the focus to the number of cubes.
	mouse := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && !a.dragging && !a.onSeed
	if a.more.fire(pressed(ebiten.KeyArrowUp, ebiten.KeyArrowRight) || mouse && cursor.In(ui.more), dt) {
		active.add(step)
	}
	if a.less.fire(pressed(ebiten.KeyArrowDown, ebiten.KeyArrowLeft) || mouse && cursor.In(ui.less), dt) {
		active.add(-step)
	}
	if _, wheel := ebiten.Wheel(); wheel > 0 {
		active.add(step)
	} else if wheel < 0 {
		active.add(-step)
	}
	if a.count.value != countBefore || a.seed.value != seedBefore {
		a.rebuild()
	}

	shape := ebiten.CursorShapeDefault
	switch {
	case cursor.In(ui.count) || cursor.In(ui.seed):
		shape = ebiten.CursorShapeText
	case cursor.In(ui.more) || cursor.In(ui.less) || cursor.In(ui.random) || cursor.In(ui.start):
		shape = ebiten.CursorShapePointer
	}
	if clicked(ui.start) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		a.start()
	}
	if a.running {
		shape = ebiten.CursorShapeDefault
	}
	ebiten.SetCursorShape(shape)
}

// updateCamera handles dragging and glides towards the view that fits the field.
func (a *app) updateCamera(dt float64) {
	x, y := ebiten.CursorPosition()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && image.Pt(x, y).In(a.frame()) {
		a.dragging = true
	} else if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		a.dragging = false
	} else if a.dragging {
		const perPixel = 0.006
		a.cam.yaw -= float64(x-a.dragX) / a.dpi * perPixel
		a.cam.pitch += float64(y-a.dragY) / a.dpi * perPixel
		a.cam.pitch = min(math.Pi/2, max(0.15, a.cam.pitch))
	}
	a.dragX, a.dragY = x, y

	a.cam.orient()
	scale, offset := a.cam.fit(a.field, a.frame(), a.zoom)
	k := 1 - math.Exp(-10*dt)
	if !a.settled || a.dragging {
		k = 1
	}
	a.settled = true
	a.cam.scale += (scale - a.cam.scale) * k
	a.cam.offset.x += (offset.x - a.cam.offset.x) * k
	a.cam.offset.y += (offset.y - a.cam.offset.y) * k
}

// px converts logical pixels to real ones.
func (a *app) px(v float64) int { return int(math.Round(v * a.dpi)) }

// stripHeight is the height of the text area at the bottom, in logical pixels.
func (a *app) stripHeight() float64 {
	switch {
	case !a.running:
		return 150
	case a.hideHUD:
		return 0
	}
	return 56
}

// frame is the part of the window the field has to fit in.
func (a *app) frame() image.Rectangle {
	top, bottom := 28.0, max(28, a.stripHeight())
	if !a.running {
		top = 64
	}
	return image.Rect(a.px(28), a.px(top), a.width-a.px(28), max(a.px(top)+1, a.height-a.px(bottom)))
}

type pickerLayout struct{ less, count, more, seed, random, start image.Rectangle }

func (a *app) pickerLayout() pickerLayout {
	const height, near, far = 48, 6, 24
	const button, count, seed, random, start = 48, 104, 144, 80, 124
	const total = button + near + count + near + button + far + seed + near + random + far + start
	x := a.width/2 - a.px(total)/2
	y := a.height - a.px(104)
	next := func(width, gap float64) image.Rectangle {
		r := image.Rect(x, y, x+a.px(width), y+a.px(height))
		x = r.Max.X + a.px(gap)
		return r
	}
	return pickerLayout{
		less:   next(button, near),
		count:  next(count, near),
		more:   next(button, far),
		seed:   next(seed, near),
		random: next(random, far),
		start:  next(start, 0),
	}
}

func (a *app) Draw(screen *ebiten.Image) {
	// Drawing at twice the size and scaling down smooths the edges. Very large
	// windows have pixels small enough to go without.
	supersample := 2
	if a.width > 4096 || a.height > 4096 {
		supersample = 1
	}
	size := image.Pt(a.width*supersample, a.height*supersample)
	if a.canvas == nil || a.canvas.Bounds().Size() != size {
		if a.canvas != nil {
			a.canvas.Deallocate()
		}
		a.canvas = ebiten.NewImage(size.X, size.Y)
	}
	a.canvas.Fill(backgroundColor)

	k := float64(supersample)
	cam := a.cam
	cam.scale *= k
	cam.offset = vec2{cam.offset.x * k, cam.offset.y * k}
	a.painter.draw(a.canvas, &cam, a.field)
	// A strip keeps the text readable when cubes are behind it.
	if strip := a.stripHeight(); strip > 0 {
		area := a.canvas.Bounds()
		area.Min.Y = area.Max.Y - a.px(strip)*supersample
		vector.FillRect(a.canvas, 0, float32(area.Min.Y), float32(area.Dx()), float32(area.Dy()), stripColor, false)
	}
	if !a.running {
		a.drawButtons(k)
	}

	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, DisableMipmaps: true}
	op.GeoM.Scale(1/k, 1/k)
	screen.DrawImage(a.canvas, op)

	if !a.running {
		a.drawPickerText(screen)
	} else if !a.hideHUD {
		a.drawHUD(screen)
	}
}

func (a *app) drawButtons(k float64) {
	ui := a.pickerLayout()
	cursor := image.Pt(ebiten.CursorPosition())
	box := func(r image.Rectangle, radius float64, col color.RGBA) {
		outline := roundedRect(float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y), radius*a.dpi, 8)
		a.shapes.polygon(outline, k, col)
	}
	button := func(r image.Rectangle, normal, hover color.RGBA) {
		if cursor.In(r) {
			normal = hover
		}
		box(r, 10, normal)
	}
	input := func(r image.Rectangle, focused bool) {
		border := hoverColor
		if focused {
			border = startColor
		}
		box(r, 10, border)
		box(r.Inset(a.px(2)), 8, inputColor)
	}
	button(ui.less, quietColor, hoverColor)
	button(ui.more, quietColor, hoverColor)
	button(ui.random, quietColor, hoverColor)
	input(ui.count, !a.onSeed)
	input(ui.seed, a.onSeed)
	if a.count.value > 0 {
		button(ui.start, startColor, inkColor)
	} else {
		button(ui.start, quietColor, quietColor)
	}
	a.shapes.flush(a.canvas)
}

func (a *app) drawPickerText(screen *ebiten.Image) {
	ui := a.pickerLayout()
	middle := func(r image.Rectangle) (float64, float64) {
		return float64(r.Min.X+r.Max.X) / 2, float64(r.Min.Y+r.Max.Y) / 2
	}
	write := func(s string, r image.Rectangle, src *text.GoTextFaceSource, size float64, col color.RGBA) {
		x, y := middle(r)
		a.write(screen, s, x, y, text.AlignCenter, src, size, col)
	}
	left, bottom := float64(a.px(28)), float64(a.height)
	a.write(screen, "entropyCube", left, float64(a.px(36)), text.AlignStart, boldFont, 20, inkColor)
	a.write(screen, "Ile kostek Rubika?", float64(ui.less.Min.X), bottom-float64(a.px(122)), text.AlignStart, boldFont, 16, inkColor)
	a.write(screen, "Seed", float64(ui.seed.Min.X), bottom-float64(a.px(122)), text.AlignStart, boldFont, 16, inkColor)
	write("−", ui.less, boldFont, 24, inkColor)
	write("+", ui.more, boldFont, 24, inkColor)
	count := "–"
	if a.count.value > 0 {
		count = fmt.Sprint(a.count.value)
	}
	write(count, ui.count, boldFont, 24, inkColor)
	write(fmt.Sprint(a.seed.value), ui.seed, boldFont, 24, inkColor)
	write("Losuj", ui.random, boldFont, 16, inkColor)
	startText := color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	if a.count.value < 1 {
		startText = mutedColor
	}
	write("Start", ui.start, boldFont, 18, startText)
	hint := fmt.Sprintf("Od 1 do %d kostek. Tab zmienia pole, strzałki liczbę (Shift: co 10), R losuje seed, Enter zaczyna.", maxCubes)
	a.write(screen, hint, float64(a.width)/2, bottom-float64(a.px(30)), text.AlignCenter, regularFont, 14, mutedColor)
}

func (a *app) drawHUD(screen *ebiten.Image) {
	solved, entropy := a.field.Stats()
	y := float64(a.height - a.px(28))
	left := fmt.Sprintf("%s    ułożone: %d    entropia: %s b    seed: %d",
		cubesText(len(a.field.Cubes)), solved, strings.Replace(fmt.Sprintf("%.2f", entropy), ".", ",", 1), a.seed.value)
	if a.paused {
		left = "Pauza    " + left
	}
	end := a.write(screen, left, float64(a.px(28)), y, text.AlignStart, boldFont, 14, inkColor)

	const keys = "Spacja: pauza    R: nowy seed    V: domyślny widok    H: ukryj napisy    Esc: ekran startowy"
	right := float64(a.width - a.px(28))
	if right-a.measure(keys, regularFont, 14) > end+float64(a.px(24)) {
		a.write(screen, keys, right, y, text.AlignEnd, regularFont, 14, mutedColor)
	}
}

func (a *app) measure(s string, src *text.GoTextFaceSource, size float64) float64 {
	return text.Advance(s, &text.GoTextFace{Source: src, Size: size * a.dpi})
}

// write draws one line centred vertically on y and returns where it ends.
func (a *app) write(dst *ebiten.Image, s string, x, y float64, align text.Align, src *text.GoTextFaceSource, size float64, col color.RGBA) float64 {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(col)
	op.PrimaryAlign = align
	op.SecondaryAlign = text.AlignCenter
	text.Draw(dst, s, &text.GoTextFace{Source: src, Size: size * a.dpi}, op)
	return x + a.measure(s, src, size)
}
