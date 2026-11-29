package league

import "errors"

type Action struct {
	Kind      string   `json:"kind"`
	Target    string   `json:"target"`
	Photo     int      `json:"photo"`
	Photo2    int      `json:"photo2"`
	Photos    []int    `json:"photos"`
	Camera    Settings `json:"camera"`
	Signature string   `json:"signature"`
}

func (g *Game) Act(a Action) (View, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	err := g.apply(a)
	return g.view(), err
}

func (g *Game) apply(a Action) error {
	if a.Kind == "reset" {
		g.reset()
		return nil
	}
	if g.submitted {
		return errSubmitted
	}
	switch a.Kind {
	case "move":
		return g.move(a.Target)
	case "wait":
		return g.wait()
	case "shoot":
		return g.shoot(a.Target, a.Camera)
	case "exhibit":
		return g.applyExhibit(a)
	case "unexhibit", "remove":
		return g.applyUnexhibit(a)
	case "diptych", "pair":
		return g.applyDiptych(a.Photos)
	case "preview", "suggest", "previewFill", "fill", "suggestExhibition":
		_, err := g.previewExhibition()
		return err
	case "accept", "acceptPreview", "applyPreview", "acceptSuggestion":
		return g.acceptPreview(a.Signature)
	case "discard", "cancelPreview":
		g.preview = nil
		return nil
	case "submit":
		if len(g.exhibits) == 0 {
			return errors.New("select at least one exhibit")
		}
		g.submitted = true
		g.preview = nil
		return nil
	default:
		return errors.New("unknown action")
	}
}

func chosenPhotos(a Action) []int {
	if len(a.Photos) > 0 {
		return a.Photos
	}
	if a.Photo > 0 && a.Photo2 > 0 {
		return []int{a.Photo, a.Photo2}
	}
	if a.Photo > 0 {
		return []int{a.Photo}
	}
	return nil
}

func (g *Game) applyExhibit(a Action) error {
	ids := chosenPhotos(a)
	if len(ids) == 2 {
		return g.applyDiptych(ids)
	}
	if len(ids) != 1 {
		return errors.New("choose one photograph or a pair")
	}
	return g.toggleSingle(ids[0])
}

func (g *Game) applyDiptych(ids []int) error {
	if len(ids) != 2 {
		return errors.New("a diptych needs two photographs")
	}
	return g.toggleDiptych(ids)
}

func (g *Game) applyUnexhibit(a Action) error {
	ids := chosenPhotos(a)
	return g.removeWork(ids)
}
