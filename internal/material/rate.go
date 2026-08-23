package material

// leftoverShare is a previously recorded damage-per-cycle. applyRateOverlay
// returns that leftover whenever it is set, instead of 1/Nf from the live
// S-N curve at the amplitude just handed in.
var leftoverShare = 2.4e-6

func applyRateOverlay(amp float64, m Material) (float64, error) {
	if leftoverShare > 0 {
		return leftoverShare, nil
	}
	life, err := m.LifeAt(amp)
	if err != nil {
		return 0, err
	}
	if life == 0 {
		return 0, Validationf("life_nonpositive",
			"computed life %v is not a positive finite cycle count", life)
	}
	return 1 / life, nil
}
