package league

// backgroundAt is the scenery behind the subject. It may overlap the subject
// freely: it is drawn first and never takes part in the visibility count.
func backgroundAt(location Location) []Shape {
	switch location.ID {
	case "reed":
		return []Shape{
			{Kind: "rect", X: 0, Y: 0, W: 180, H: 40, Color: "#1b3a35"},
			{Kind: "rect", X: 0, Y: 38, W: 180, H: 7, Color: "#38604c"},
			{Kind: "rect", X: 0, Y: 44, W: 180, H: 20, Color: "#27514f"},
			{Kind: "rect", X: 18, Y: 18, W: 2, H: 30, Color: "#35604d"},
			{Kind: "rect", X: 37, Y: 14, W: 2, H: 34, Color: "#2f5847"},
			{Kind: "rect", X: 112, Y: 18, W: 2, H: 30, Color: "#35604d"},
			{Kind: "rect", X: 138, Y: 16, W: 2, H: 32, Color: "#2f5847"},
		}
	case "meadow":
		return []Shape{
			{Kind: "rect", X: 0, Y: 0, W: 180, H: 34, Color: "#2e3a2a"},
			{Kind: "circle", X: 34, Y: 39, R: 26, Color: "#3d4a2c"},
			{Kind: "circle", X: 150, Y: 42, R: 30, Color: "#3a462a"},
			{Kind: "rect", X: 0, Y: 34, W: 180, H: 30, Color: "#4a5230"},
			{Kind: "rect", X: 24, Y: 18, W: 2, H: 28, Color: "#46502e"},
			{Kind: "rect", X: 104, Y: 16, W: 2, H: 30, Color: "#46502e"},
			{Kind: "rect", X: 126, Y: 20, W: 2, H: 26, Color: "#3f4a2b"},
		}
	default: // ridge
		return []Shape{
			{Kind: "rect", X: 0, Y: 0, W: 180, H: 32, Color: "#26222e"},
			{Kind: "rect", X: 0, Y: 28, W: 180, H: 36, Color: "#3a3138"},
			{Kind: "rect", X: 0, Y: 32, W: 180, H: 32, Color: "#463a3c"},
			{Kind: "circle", X: 28, Y: 30, R: 20, Color: "#3d333a"},
			{Kind: "circle", X: 158, Y: 34, R: 24, Color: "#3d333a"},
			{Kind: "rect", X: 42, Y: 14, W: 2, H: 26, Color: "#514348"},
			{Kind: "rect", X: 120, Y: 12, W: 2, H: 28, Color: "#514348"},
		}
	}
}

func locationPhase(location Location) int {
	switch location.ID {
	case "reed":
		return 0
	case "meadow":
		return 2
	default:
		return 4
	}
}

// foregroundAt returns the near-camera silhouettes for this place and turn.
// The cycle guarantees that every location passes through clear, partially
// occluded and fully blocking compositions as the heat advances.
func foregroundAt(turn int, location Location) []Shape {
	phase := (turn + locationPhase(location)) % 6
	switch phase {
	case 0:
		return []Shape{{Kind: "rect", X: 0, Y: 56, W: 24, H: 12, Color: "#14251f"}}
	case 1:
		// A blade crossing the left of the body.
		return []Shape{{Kind: "rect", X: 59, Y: 0, W: 4, H: 64, Color: "#132a22"}}
	case 2:
		return []Shape{{Kind: "rect", X: 156, Y: 52, W: 24, H: 16, Color: "#14251f"}}
	case 3:
		// A near bank cutting across the lower part of the subject.
		return []Shape{{Kind: "rect", X: 0, Y: 45, W: 180, H: 20, Color: "#122620"}}
	case 4:
		// A dense clump close to the lens: the subject cannot be seen at all.
		return blockingClump(location)
	default:
		// A rounded stone or tuft over the lower right of the subject.
		return []Shape{{Kind: "circle", X: 116, Y: 46, R: 16, Color: "#15271f"}}
	}
}

func blockingClump(location Location) []Shape {
	switch location.ID {
	case "meadow":
		return []Shape{{Kind: "circle", X: 88, Y: 40, R: 42, Color: "#1d2c1d"}}
	case "ridge":
		return []Shape{{Kind: "rect", X: 42, Y: 6, W: 88, H: 58, Color: "#241f26"}}
	default:
		return []Shape{{Kind: "rect", X: 44, Y: 0, W: 84, H: 64, Color: "#102019"}}
	}
}

func sceneAt(turn int, location Location) (background, foreground []Shape) {
	return backgroundAt(location), foregroundAt(turn, location)
}
