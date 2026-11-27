package league

import "errors"

type Action struct {
	Kind   string   `json:"kind"`
	Target string   `json:"target"`
	Photo  int      `json:"photo"`
	Camera Settings `json:"camera"`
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
		return errors.New("the exhibition has been submitted")
	}
	switch a.Kind {
	case "move":
		return g.move(a.Target)
	case "wait":
		return g.wait()
	case "shoot":
		return g.shoot(a.Target, a.Camera)
	case "exhibit":
		ids, err := toggleExhibit(g.exhibits, g.photos, a.Photo)
		if err == nil {
			g.exhibits = ids
		}
		return err
	case "submit":
		if len(g.exhibits) == 0 {
			return errors.New("select at least one exhibit")
		}
		g.submitted = true
		return nil
	default:
		return errors.New("unknown action")
	}
}
