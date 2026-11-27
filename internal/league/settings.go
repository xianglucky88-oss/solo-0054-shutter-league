package league

import "errors"

type Settings struct {
	Lens    string `json:"lens"`
	Shutter int    `json:"shutter"`
	Gain    int    `json:"gain"`
}

func (s Settings) validatedLens() (Lens, error) {
	lens, exists := findLens(s.Lens)
	if !exists || s.Shutter < 1 || s.Shutter > 4 || s.Gain < 0 || s.Gain > 3 {
		return Lens{}, errors.New("choose a valid lens, shutter and gain")
	}
	return lens, nil
}
