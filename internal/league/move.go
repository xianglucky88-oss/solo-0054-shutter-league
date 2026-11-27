package league

import "errors"

func (g *Game) move(target string) error {
	if err := g.fieldOpen(); err != nil {
		return err
	}
	place, exists := findLocation(target)
	if !exists || place.ID == g.place.ID {
		return errors.New("choose a different location")
	}
	g.place = place
	g.turn++
	return nil
}
