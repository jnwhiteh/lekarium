// Package physics is the box, with no knowledge of any screen beyond its bounds.
package physics

const (
	TickNS  = int64(1e9) / 120
	dt      = float64(TickNS) / 1e9
	Gravity = 1800.0
	Size    = 60.0
	VX      = 400.0
)

type Box struct{ X, Y, VX, VY float64 }

func New(h float64) Box { return Box{X: 100, Y: 0.75 * h, VX: VX} }

func (b *Box) Step(w float64) {
	b.VY -= Gravity * dt
	b.X += b.VX * dt
	b.Y += b.VY * dt
	if b.Y <= 0 {
		b.Y, b.VY = 0, -b.VY
	}
	if b.X <= 0 {
		b.X, b.VX = 0, -b.VX
	}
	if b.X >= w-Size {
		b.X, b.VX = w-Size, -b.VX
	}
}
