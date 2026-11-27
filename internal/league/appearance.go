package league

type Appearance struct {
	Subject  Subject `json:"subject"`
	Distance int     `json:"distance"`
	Pose     string  `json:"pose"`
}

func encounters(turn int, location Location) []Appearance {
	list := []Appearance{}
	poses := [...]string{"Side-on", "Frontal", "Departing"}
	for i, subject := range subjects {
		if subject.Habitat != location.ID || (turn+i*2)%5 == 0 {
			continue
		}
		list = append(list, Appearance{subject, 1 + (turn*2+i)%5, poses[(turn+i)%len(poses)]})
	}
	return list
}
