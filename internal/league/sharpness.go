package league

func sharpness(subject Appearance, lens Lens, shutter int) int {
	cameraMotion := 0
	if lens.ID == "tele" {
		cameraMotion = 1
	}
	return max(0, 10-4*max(0, subject.Subject.Motion+cameraMotion-shutter))
}
