package main

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"slices"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"

	"entropyCube/internal/cube"
	"entropyCube/internal/field"
)

const (
	half      = 1.5 // half the edge of a cube
	reach     = 2.6 // no part of a cube gets further than this from its centre
	clearance = 2.3 // from the lowest centre to the ground; a turning layer needs 2.12

	stickerHalf   = 0.43
	stickerRadius = 0.13
)

var (
	backgroundColor = color.RGBA{0xE2, 0xE6, 0xEA, 0xFF}
	shadowColor     = color.RGBA{0xC6, 0xCC, 0xD3, 0xFF}
	plasticColor    = color.RGBA{0x1B, 0x1D, 0x21, 0xFF}

	stickerColors = [6]color.RGBA{
		cube.Right: {0xCB, 0x1F, 0x30, 0xFF},
		cube.Left:  {0xFF, 0x6D, 0x14, 0xFF},
		cube.Up:    {0xFA, 0xFA, 0xF7, 0xFF},
		cube.Down:  {0xFF, 0xD2, 0x1C, 0xFF},
		cube.Front: {0x0B, 0xA0, 0x5A, 0xFF},
		cube.Back:  {0x14, 0x5A, 0xCC, 0xFF},
	}

	// toLight points at the light: above, and to the viewer's left by default.
	toLight = normalize(vec3{-0.35, 1, 0.45})
)

type vec3 [3]float64

func (a vec3) add(b vec3) vec3    { return vec3{a[0] + b[0], a[1] + b[1], a[2] + b[2]} }
func (a vec3) mul(k float64) vec3 { return vec3{a[0] * k, a[1] * k, a[2] * k} }
func (a vec3) dot(b vec3) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func normalize(a vec3) vec3       { return a.mul(1 / math.Sqrt(a.dot(a))) }

// shadowOf follows the light from p down to the given height. For a direction
// the height is 0.
func shadowOf(p vec3, ground float64) vec3 {
	return p.add(toLight.mul((ground - p[1]) / toLight[1]))
}

type vec2 struct{ x, y float64 }

func (a vec2) mul(k float64) vec2 { return vec2{a.x * k, a.y * k} }

// camera is an orthographic projection: parallel lines stay parallel and size
// does not depend on distance. yaw and pitch are in radians.
type camera struct {
	yaw, pitch float64

	scale  float64 // pixels per unit
	offset vec2    // where the origin of the world lands on screen

	right, up, view vec3 // view points from the scene to the viewer
}

// isometric is the pitch at which all three axes are foreshortened equally.
var isometric = math.Atan(1 / math.Sqrt2)

func (c *camera) orient() {
	sy, cy := math.Sincos(c.yaw)
	sp, cp := math.Sincos(c.pitch)
	c.right = vec3{cy, 0, -sy}
	c.up = vec3{-sy * sp, cp, -cy * sp}
	c.view = vec3{sy * cp, sp, cy * cp}
}

// flatten projects a direction, without the offset.
func (c *camera) flatten(v vec3) vec2 {
	return vec2{c.right.dot(v) * c.scale, -c.up.dot(v) * c.scale}
}

func (c *camera) project(p vec3) vec2 {
	q := c.flatten(p)
	return vec2{q.x + c.offset.x, q.y + c.offset.y}
}

// fit returns the scale and offset that show the whole field, shadows included,
// inside the frame.
func (c *camera) fit(f *field.Field, frame image.Rectangle, zoom float64) (scale float64, offset vec2) {
	w, h := float64(frame.Dx()), float64(frame.Dy())
	low, high := vec2{math.Inf(1), math.Inf(1)}, vec2{math.Inf(-1), math.Inf(-1)}
	include := func(p vec3, rx, ry float64) {
		x, y := c.right.dot(p), -c.up.dot(p)
		low = vec2{min(low.x, x-rx), min(low.y, y-ry)}
		high = vec2{max(high.x, x+rx), max(high.y, y+ry)}
	}
	var shadow vec2 // half the size of a shadow
	for k := range 3 {
		var axis vec3
		axis[k] = half
		s := shadowOf(axis, 0)
		shadow.x += math.Abs(c.right.dot(s))
		shadow.y += math.Abs(c.up.dot(s))
	}
	for i := range f.Cubes {
		p := vec3(f.Cubes[i].Pos)
		include(p, reach, reach)
		include(shadowOf(p, f.Lowest-clearance), shadow.x, shadow.y)
	}
	if len(f.Cubes) == 0 {
		low, high = vec2{-reach, -reach}, vec2{reach, reach}
	}
	// A handful of cubes should not fill the window edge to edge.
	const closest = 4 * reach
	scale = zoom * min(w/max(closest, high.x-low.x), h/max(closest, high.y-low.y))
	return scale, vec2{
		float64(frame.Min.X) + w/2 - scale*(low.x+high.x)/2,
		float64(frame.Min.Y) + h/2 - scale*(low.y+high.y)/2,
	}
}

// sheet is the only texture: a white sticker shape and, to the right of it, a
// solid white area for everything else. Taking the round corners from a texture
// keeps a sticker down to four vertices.
var sheet = buildSheet()

const stickerPixels = 256

// source is the part of the sheet a quad is filled with.
type source struct{ x0, y0, x1, y1 float32 }

var (
	stickerSource = source{0.5, 0.5, stickerPixels - 0.5, stickerPixels - 0.5}
	solidSource   = source{stickerPixels + 6, 4, stickerPixels + 6, 4}
)

func buildSheet() *ebiten.Image {
	const radius = stickerPixels * stickerRadius / (2 * stickerHalf)
	img := image.NewRGBA(image.Rect(0, 0, stickerPixels+8, stickerPixels))
	for y := range stickerPixels {
		for x := range stickerPixels {
			// Distance to the outline, negative inside.
			dx := math.Abs(float64(x)+0.5-stickerPixels/2) - (stickerPixels/2 - radius)
			dy := math.Abs(float64(y)+0.5-stickerPixels/2) - (stickerPixels/2 - radius)
			d := math.Hypot(max(0, dx), max(0, dy)) - radius
			a := uint8(255 * min(1, max(0, 0.5-d)))
			img.SetRGBA(x, y, color.RGBA{a, a, a, a})
		}
	}
	for y := range 8 {
		for x := range 4 {
			img.SetRGBA(stickerPixels+4+x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	return ebiten.NewImageFromImage(img)
}

// mesh collects flat-coloured shapes for a single draw call.
type mesh struct {
	vertices []ebiten.Vertex
	indices  []uint32
}

// flush draws the collected shapes and empties the mesh.
func (m *mesh) flush(dst *ebiten.Image) {
	if len(m.indices) > 0 {
		dst.DrawTriangles32(m.vertices, m.indices, sheet, &ebiten.DrawTrianglesOptions{
			Filter:         ebiten.FilterLinear,
			DisableMipmaps: true,
			ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha,
		})
	}
	m.vertices, m.indices = m.vertices[:0], m.indices[:0]
}

// quad adds the parallelogram that has a corner at origin and the sides u and v.
func (m *mesh) quad(origin, u, v vec2, src source, col color.RGBA, shade float64) {
	k := float32(shade / 255)
	corner := ebiten.Vertex{
		DstX: float32(origin.x), DstY: float32(origin.y),
		SrcX: src.x0, SrcY: src.y0,
		ColorR: float32(col.R) * k, ColorG: float32(col.G) * k, ColorB: float32(col.B) * k, ColorA: 1,
	}
	ux, uy, vx, vy := float32(u.x), float32(u.y), float32(v.x), float32(v.y)
	first := uint32(len(m.vertices))
	m.vertices = append(m.vertices, corner, corner, corner, corner)
	q := m.vertices[first:]
	q[1].DstX, q[1].DstY, q[1].SrcX = corner.DstX+ux, corner.DstY+uy, src.x1
	q[2].DstX, q[2].DstY, q[2].SrcX, q[2].SrcY = corner.DstX+ux+vx, corner.DstY+uy+vy, src.x1, src.y1
	q[3].DstX, q[3].DstY, q[3].SrcY = corner.DstX+vx, corner.DstY+vy, src.y1
	m.indices = append(m.indices, first, first+1, first+2, first, first+2, first+3)
}

// polygon adds a convex outline, enlarged k times.
func (m *mesh) polygon(points []vec2, k float64, col color.RGBA) {
	first := uint32(len(m.vertices))
	for i, p := range points {
		m.vertices = append(m.vertices, ebiten.Vertex{
			DstX: float32(p.x * k), DstY: float32(p.y * k),
			SrcX: solidSource.x0, SrcY: solidSource.y0,
			ColorR: float32(col.R) / 255, ColorG: float32(col.G) / 255, ColorB: float32(col.B) / 255, ColorA: 1,
		})
		if i >= 2 {
			m.indices = append(m.indices, first, first+uint32(i)-1, first+uint32(i))
		}
	}
}

// roundedRect returns the outline of a rectangle; steps is the number of
// segments in each corner.
func roundedRect(x0, y0, x1, y1, radius float64, steps int) []vec2 {
	corners := [4]vec2{{x1 - radius, y1 - radius}, {x0 + radius, y1 - radius}, {x0 + radius, y0 + radius}, {x1 - radius, y0 + radius}}
	var out []vec2
	for i, c := range corners {
		for s := 0; s <= steps; s++ {
			a := (float64(i) + float64(s)/float64(max(1, steps))) * math.Pi / 2
			out = append(out, vec2{c.x + radius*math.Cos(a), c.y + radius*math.Sin(a)})
		}
	}
	return out
}

// painter draws a field back to front, so it needs no depth buffer.
type painter struct {
	order  []int  // visible cubes, furthest first
	meshes []mesh // one per batch of cubes
}

func (p *painter) draw(dst *ebiten.Image, cam *camera, f *field.Field) {
	p.order = p.order[:0]
	bounds := dst.Bounds()
	margin := 3 * reach * cam.scale // leaves room for shadows
	for i := range f.Cubes {
		at := cam.project(vec3(f.Cubes[i].Pos))
		if at.x > -margin && at.x < float64(bounds.Dx())+margin && at.y > -margin && at.y < float64(bounds.Dy())+margin {
			p.order = append(p.order, i)
		}
	}
	// Vertical planes separate the cubes, so height plays no part in the order.
	depth := func(i int) float64 {
		pos := &f.Cubes[i].Pos
		return pos[0]*cam.view[0] + pos[2]*cam.view[2]
	}
	slices.SortFunc(p.order, func(a, b int) int { return cmp.Compare(depth(a), depth(b)) })

	p.each(dst, func(m *mesh, c *field.Cube) {
		at := shadowOf(vec3(c.Pos), f.Lowest-clearance)
		var blocks [2]block
		for _, b := range split(c, cam, &blocks) {
			m.shadow(cam, at, &b)
		}
	}, f)
	p.each(dst, func(m *mesh, c *field.Cube) {
		var blocks [2]block
		for _, b := range split(c, cam, &blocks) {
			m.block(cam, c, &b)
		}
	}, f)
}

// each lets add put every visible cube into a mesh, using all CPU cores, and
// then draws the meshes in the right order.
func (p *painter) each(dst *ebiten.Image, add func(*mesh, *field.Cube), f *field.Field) {
	const batch = 64
	var wg sync.WaitGroup
	n := (len(p.order) + batch - 1) / batch
	for len(p.meshes) < n {
		p.meshes = append(p.meshes, mesh{})
	}
	for k := range n {
		wg.Go(func() {
			for _, i := range p.order[k*batch : min(len(p.order), (k+1)*batch)] {
				add(&p.meshes[k], &f.Cubes[i])
			}
		})
	}
	wg.Wait()
	for k := range n {
		p.meshes[k].flush(dst)
	}
}

// block is a rigid part of a cube: all of it, or one side of the cut next to
// the turning layer.
type block struct {
	axes      [3]vec3    // directions of the cube's own axes
	low, high [3]float64 // extent along those axes
	cut       int        // axis of the cut, or -1 for a whole cube
	layer     int        // the turning layer
	turning   bool       // whether this block is that layer
}

// split returns the blocks of a cube in the order they have to be drawn.
func split(c *field.Cube, cam *camera, buf *[2]block) []block {
	whole := block{
		axes: [3]vec3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}},
		low:  [3]float64{-half, -half, -half},
		high: [3]float64{half, half, half},
		cut:  -1,
	}
	move, done, ok := c.Turn()
	if !ok {
		buf[0] = whole
		return buf[:1]
	}

	rest, turning := whole, whole
	a := move.Axis
	rest.cut, rest.layer = a, move.Layer
	turning.cut, turning.layer, turning.turning = a, move.Layer, true
	if move.Layer > 0 {
		rest.high[a], turning.low[a] = half-1, half-1
	} else {
		rest.low[a], turning.high[a] = 1-half, 1-half
	}
	sin, cos := math.Sincos(ease(done) * float64(move.Turns) * math.Pi / 2)
	b, d := (a+1)%3, (a+2)%3
	turning.axes[b] = whole.axes[b].mul(cos).add(whole.axes[d].mul(sin))
	turning.axes[d] = whole.axes[d].mul(cos).add(whole.axes[b].mul(-sin))

	if cam.view[a]*float64(move.Layer) > 0 {
		buf[0], buf[1] = rest, turning
	} else {
		buf[0], buf[1] = turning, rest
	}
	return buf[:]
}

func ease(t float64) float64 { return t * t * t * (t*(6*t-15) + 10) }

func (m *mesh) block(cam *camera, c *field.Cube, b *block) {
	center := cam.project(vec3(c.Pos))
	var flat [3]vec2
	for k, axis := range b.axes {
		flat[k] = cam.flatten(axis)
	}
	at := func(k int, a, u, v float64) vec2 {
		i, j := (k+1)%3, (k+2)%3
		return vec2{
			center.x + a*flat[k].x + u*flat[i].x + v*flat[j].x,
			center.y + a*flat[k].y + u*flat[i].y + v*flat[j].y,
		}
	}
	for face := range 6 {
		k, sign := face/2, float64(1-face%2*2)
		if b.axes[k].dot(cam.view)*sign < 1e-6 {
			continue // faces away from the viewer
		}
		shade := brightness(b.axes[k].mul(sign))
		i, j := (k+1)%3, (k+2)%3
		side := b.high[k]
		if sign < 0 {
			side = b.low[k]
		}
		width, height := b.high[i]-b.low[i], b.high[j]-b.low[j]
		m.quad(at(k, side, b.low[i], b.low[j]), flat[i].mul(width), flat[j].mul(height), solidSource, plasticColor, shade)
		if math.Abs(side) < half {
			continue // the inside of the cut has no stickers
		}
		u, v := flat[i].mul(2*stickerHalf), flat[j].mul(2*stickerHalf)
		for n := face * 9; n < face*9+9; n++ {
			pos := &cube.Facelets[n].Pos
			if b.cut >= 0 && (pos[b.cut] == b.layer) != b.turning {
				continue // belongs to the other block
			}
			origin := at(k, side, float64(pos[i])-stickerHalf, float64(pos[j])-stickerHalf)
			m.quad(origin, u, v, stickerSource, stickerColors[c.State[n]], shade)
		}
	}
}

// shadow casts the lit faces of a block on the ground, around the shadow of the
// cube's centre. The colour is opaque, so shadows that overlap do not add up.
func (m *mesh) shadow(cam *camera, at vec3, b *block) {
	center := cam.project(at)
	var flat [3]vec2
	for k, axis := range b.axes {
		flat[k] = cam.flatten(shadowOf(axis, 0))
	}
	for k := range 3 {
		side := b.high[k]
		if b.axes[k].dot(toLight) < 0 {
			side = b.low[k]
		}
		i, j := (k+1)%3, (k+2)%3
		width, height := b.high[i]-b.low[i], b.high[j]-b.low[j]
		origin := vec2{
			center.x + side*flat[k].x + b.low[i]*flat[i].x + b.low[j]*flat[j].x,
			center.y + side*flat[k].y + b.low[i]*flat[i].y + b.low[j]*flat[j].y,
		}
		m.quad(origin, flat[i].mul(width), flat[j].mul(height), solidSource, shadowColor, 1)
	}
}

// brightness maps the angle between a face and the light to 0.68..1.
func brightness(normal vec3) float64 {
	return 0.68 + 0.32*min(1, max(0, (normal.dot(toLight)+0.45)/1.3))
}
