package league

import (
	"errors"
	"sync"
)

const maxTurns = 12
const initialFrames = 6

var (
	errSubmitted       = errors.New("the exhibition has been submitted")
	errPreviewRequired = errors.New("preview a suggestion first")
	errPreviewStale    = errors.New("the exhibition changed since the preview; preview again")
)

type Game struct {
	mu        sync.Mutex
	turn      int
	frames    int
	place     Location
	photos    []Photo
	exhibits  []Work
	preview   *Preview
	submitted bool
}

func NewGame() *Game { game := &Game{}; game.reset(); return game }

func (g *Game) reset() {
	g.turn, g.frames, g.place = 0, initialFrames, locations[0]
	g.photos, g.exhibits, g.preview, g.submitted = []Photo{}, []Work{}, nil, false
}

func (g *Game) fieldOpen() error {
	if g.turn >= maxTurns {
		return errors.New("field hours have ended")
	}
	return nil
}
