package league

func (g *Game) wait() error {
	if err := g.fieldOpen(); err != nil {
		return err
	}
	g.turn++
	return nil
}
