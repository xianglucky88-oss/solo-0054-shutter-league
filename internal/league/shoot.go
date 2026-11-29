package league

import "errors"

func (g *Game) shoot(target string, camera Settings) error {
	if err := g.fieldOpen(); err != nil {
		return err
	}
	if g.frames == 0 {
		return errors.New("there are no exposures left")
	}
	lens, err := camera.validatedLens()
	if err != nil {
		return err
	}
	for _, appearance := range encounters(g.turn, g.place) {
		if appearance.Subject.ID != target {
			continue
		}
		_, foreground := sceneAt(g.turn, g.place)
		if visibilityFor(appearance, lens, foreground, weatherAt(g.turn).Haze).blocked() {
			return errors.New("the subject is completely hidden by the foreground")
		}
		g.photos = append(g.photos, makePhoto(len(g.photos)+1, g.turn, g.place, appearance, lens, camera))
		g.frames--
		g.turn++
		return nil
	}
	return errors.New("the selected subject is no longer visible")
}
