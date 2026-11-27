package league

func exposure(light int, lens Lens, shutter, gain int) int {
	brightness := light + lens.Aperture + gain - shutter
	return max(0, 10-3*abs(brightness-4)-gain)
}
