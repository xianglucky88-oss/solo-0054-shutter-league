package league

import "math"

// FrameWidth and FrameHeight are the original, unscaled frame in pixels. All
// visibility counts happen on this grid no matter how large the page renders it.
const (
	FrameWidth  = 180
	FrameHeight = 64
)

// Viewport is the part of the original frame a lens takes in. It is expressed in
// original frame pixels so that framing and visibility never depend on CSS size.
type Viewport struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

func (v Viewport) contains(x, y float64) bool {
	return x >= v.X && x <= v.X+v.W && y >= v.Y && y <= v.Y+v.H
}

// Shape is an opaque piece of scenery, drawn either behind or in front of the
// subject. Circles use X/Y as their centre and R as their radius; rectangles use
// X/Y as their top-left corner and W/H as their size.
type Shape struct {
	Kind  string  `json:"kind"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w,omitempty"`
	H     float64 `json:"h,omitempty"`
	R     float64 `json:"r,omitempty"`
	Color string  `json:"color"`
}

func (s Shape) contains(x, y float64) bool {
	switch s.Kind {
	case "rect":
		return x >= s.X && x <= s.X+s.W && y >= s.Y && y <= s.Y+s.H
	case "circle":
		dx, dy := x-s.X, y-s.Y
		return dx*dx+dy*dy <= s.R*s.R*(1+1e-9)
	default:
		return false
	}
}

// Visibility reports how much of a subject outline survives the chosen lens
// viewport and the foreground in front of it.
type Visibility struct {
	Ratio         float64 `json:"ratio"`
	VisiblePixels int     `json:"visiblePixels"`
	OutlinePixels int     `json:"outlinePixels"`
	Framing       int     `json:"framing"`
}

func (v Visibility) blocked() bool {
	return v.OutlinePixels == 0 || v.VisiblePixels == 0
}

type ellipse struct {
	cx, cy float64
	rx, ry float64
	rot    float64
}

// subjectOutline mirrors the two ellipses used by the web preview.
func subjectOutline(appearance Appearance) []ellipse {
	size := float64(22 - 2*appearance.Distance)
	return []ellipse{
		{86, 39, size * 1.8, size * .6, -.1},
		{90 + size, 33, size * .48, size * .45, 0},
	}
}

func (e ellipse) contains(x, y float64) bool {
	dx, dy := x-e.cx, y-e.cy
	cos, sin := math.Cos(-e.rot), math.Sin(-e.rot)
	lx := dx*cos - dy*sin
	ly := dx*sin + dy*cos
	return (lx*lx)/(e.rx*e.rx)+(ly*ly)/(e.ry*e.ry) <= 1+1e-9
}

func (a Appearance) outlineAt(x, y float64) bool {
	for _, e := range subjectOutline(a) {
		if e.contains(x, y) {
			return true
		}
	}
	return false
}

// outlineCount is the denominator: every pixel centre covered by the complete
// subject outline in the uncropped, unoccluded original frame.
func outlineCount(appearance Appearance) int {
	total := 0
	for py := 0; py < FrameHeight; py++ {
		for px := 0; px < FrameWidth; px++ {
			if appearance.outlineAt(float64(px)+.5, float64(py)+.5) {
				total++
			}
		}
	}
	return total
}

// visibleCount is the numerator: pixel centres that are on the subject, inside
// the lens viewport and not behind any opaque foreground shape. Background
// scenery is deliberately absent here, so it can never hide the subject.
func visibleCount(appearance Appearance, viewport Viewport, foreground []Shape) int {
	total := 0
	for py := 0; py < FrameHeight; py++ {
		for px := 0; px < FrameWidth; px++ {
			x, y := float64(px)+.5, float64(py)+.5
			if !viewport.contains(x, y) || !appearance.outlineAt(x, y) {
				continue
			}
			blocked := false
			for _, shape := range foreground {
				if shape.contains(x, y) {
					blocked = true
					break
				}
			}
			if !blocked {
				total++
			}
		}
	}
	return total
}

func visibilityFor(appearance Appearance, lens Lens, foreground []Shape, haze int) Visibility {
	outline := outlineCount(appearance)
	visible := visibleCount(appearance, lens.Viewport, foreground)
	visibility := Visibility{VisiblePixels: visible, OutlinePixels: outline}
	if outline > 0 {
		visibility.Ratio = float64(visible) / float64(outline)
	}
	if visibility.blocked() {
		visibility.Ratio = 0
		return visibility
	}
	// The original lens-distance-and-haze composition score, scaled by the
	// share of the outline that is actually in the frame.
	base := framing(lens, appearance, haze)
	visibility.Framing = int(math.Floor(float64(base) * visibility.Ratio))
	return visibility
}

func lensVisibilities(appearance Appearance, foreground []Shape, haze int) map[string]Visibility {
	result := make(map[string]Visibility, len(lenses))
	for _, lens := range lenses {
		result[lens.ID] = visibilityFor(appearance, lens, foreground, haze)
	}
	return result
}
