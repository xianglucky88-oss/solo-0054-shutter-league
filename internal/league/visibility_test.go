package league

import "testing"

// The subject outline must fit entirely inside the original frame so the
// denominator is the complete, uncropped outline.
func TestOutlineFitsFrame(t *testing.T) {
	for _, subject := range subjects {
		for distance := 1; distance <= 5; distance++ {
			appearance := Appearance{subject, distance, "Side-on"}
			full := 0
			for py := 0; py < FrameHeight; py++ {
				for px := 0; px < FrameWidth; px++ {
					if appearance.outlineAt(float64(px)+.5, float64(py)+.5) {
						full++
					}
				}
			}
			if full == 0 {
				t.Fatalf("%s at distance %d has no outline pixels", subject.ID, distance)
			}
			if got := outlineCount(appearance); got != full {
				t.Fatalf("%s at distance %d outline count %d != %d", subject.ID, distance, got, full)
			}
		}
	}
}

// Narrower lenses see a subset of the wider frame, so their visible share can
// never exceed it, and the composition score never outgrows the base score.
func TestLensFramingNarrows(t *testing.T) {
	wide, _ := findLens("wide")
	normal, _ := findLens("normal")
	tele, _ := findLens("tele")
	for _, place := range locations {
		for turn := 0; turn < maxTurns; turn++ {
			_, foreground := sceneAt(turn, place)
			for _, appearance := range encounters(turn, place) {
				w := visibilityFor(appearance, wide, foreground, weatherAt(turn).Haze)
				n := visibilityFor(appearance, normal, foreground, weatherAt(turn).Haze)
				te := visibilityFor(appearance, tele, foreground, weatherAt(turn).Haze)
				if n.VisiblePixels > w.VisiblePixels || te.VisiblePixels > n.VisiblePixels {
					t.Fatalf("%s %s turn %d: visibility not narrowing", place.ID, appearance.Subject.ID, turn)
				}
				for lens, v := range map[Lens]Visibility{wide: w, normal: n, tele: te} {
					if v.Ratio < 0 || v.Ratio > 1 {
						t.Fatalf("%s turn %d: ratio %v out of range", place.ID, turn, v.Ratio)
					}
					if v.Framing > framing(lens, appearance, weatherAt(turn).Haze) {
						t.Fatalf("%s turn %d: framing above base", place.ID, turn)
					}
				}
				if w.blocked() && (n.VisiblePixels != 0 || te.VisiblePixels != 0) {
					t.Fatalf("blocked subject visible through a narrower lens")
				}
			}
		}
	}
}

// backgroundAt must never take part in visibility. A background rectangle placed
// straight over the subject centre is still drawn behind it, so it changes
// nothing; only foreground shapes are passed as occluders.
func TestBackgroundNeverBlocks(t *testing.T) {
	appearance := Appearance{subjects[0], 2, "Side-on"}
	wide, _ := findLens("wide")
	background, foreground := sceneAt(0, locations[0])
	covered := false
	for _, shape := range background {
		if shape.contains(90, 33) {
			covered = true
		}
	}
	if !covered {
		t.Fatalf("test expects the background to cover the subject centre")
	}
	want := visibleCount(appearance, wide.Viewport, foreground)
	got := visibilityFor(appearance, wide, foreground, 0)
	if got.VisiblePixels != want {
		t.Fatalf("background changed visibility: %d != %d", got.VisiblePixels, want)
	}
}
