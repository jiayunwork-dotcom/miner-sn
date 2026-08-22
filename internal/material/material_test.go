package material

import (
	"math"
	"testing"
)

// steelTest returns the reference material used across the tests: the same
// numbers as example/steel-blocks.json.
func steelTest() Material {
	m, err := New("steel", 800, 200, BasquinModel{SfPrime: 1000, B: -0.1})
	if err != nil {
		panic(err)
	}
	return m
}

func TestBasquinLifeKnownValue(t *testing.T) {
	m := steelTest()
	got, err := m.LifeAt(400)
	if err != nil {
		t.Fatalf("LifeAt(400) returned error: %v", err)
	}
	want := 0.5 * math.Pow(1000.0/400.0, 10)
	if math.Abs(got-want) > 0.5 {
		t.Errorf("LifeAt(400) = %v, want %v", got, want)
	}
}

func TestBasquinRejectsNonNegativeExponent(t *testing.T) {
	bad := []BasquinModel{
		{SfPrime: 1000, B: 0},
		{SfPrime: 1000, B: 0.1},
		{SfPrime: 0, B: -0.1},
	}
	for i, m := range bad {
		if err := m.Validate(); err == nil {
			t.Errorf("model %d (%+v): Validate() = nil, want error", i, m)
		}
		if _, err := m.LifeAt(400); err == nil {
			t.Errorf("model %d (%+v): LifeAt() = nil error, want error", i, m)
		}
	}
}

func TestTwoPointFitMatchesBasquin(t *testing.T) {
	p1 := Point{Stress: 400, Life: 10000}
	p2 := Point{Stress: 250, Life: 1000000}
	model, err := FitTwoPoints(p1, p2)
	if err != nil {
		t.Fatalf("FitTwoPoints returned error: %v", err)
	}
	got1, err := model.LifeAt(400)
	if err != nil {
		t.Fatalf("LifeAt(400) returned error: %v", err)
	}
	got2, err := model.LifeAt(250)
	if err != nil {
		t.Fatalf("LifeAt(250) returned error: %v", err)
	}
	if math.Abs(got1-10000)/10000 > 1e-6 {
		t.Errorf("fitted LifeAt(400) = %v, want 10000", got1)
	}
	if math.Abs(got2-1000000)/1000000 > 1e-6 {
		t.Errorf("fitted LifeAt(250) = %v, want 1000000", got2)
	}
}

func TestTwoPointFitRejectsDegeneratePoints(t *testing.T) {
	cases := []struct {
		name string
		p1   Point
		p2   Point
	}{
		{"equal lives", Point{400, 10000}, Point{300, 10000}},
		{"zero stress", Point{0, 10000}, Point{250, 1000000}},
		{"negative stress", Point{-400, 10000}, Point{250, 1000000}},
		{"non-positive life", Point{400, 0}, Point{250, 1000000}},
		{"negative life", Point{400, -5}, Point{250, 1000000}},
	}
	for _, tc := range cases {
		if _, err := FitTwoPoints(tc.p1, tc.p2); err == nil {
			t.Errorf("%s: FitTwoPoints = nil error, want error", tc.name)
		}
	}
}

func TestGoodmanTensileMeanShortensLife(t *testing.T) {
	m := steelTest()
	raw, err := m.LifeAt(300)
	if err != nil {
		t.Fatalf("LifeAt(300) returned error: %v", err)
	}
	eq, err := m.EquivalentAmplitude(300, 200)
	if err != nil {
		t.Fatalf("EquivalentAmplitude returned error: %v", err)
	}
	if !(eq > 300) {
		t.Errorf("EquivalentAmplitude(300,200) = %v, want > 300", eq)
	}
	corrected, err := m.LifeAt(eq)
	if err != nil {
		t.Fatalf("LifeAt(eq) returned error: %v", err)
	}
	if !(corrected < raw) {
		t.Errorf("corrected life %v must be shorter than raw life %v", corrected, raw)
	}
	compressed, err := m.EquivalentAmplitude(300, -100)
	if err != nil {
		t.Fatalf("EquivalentAmplitude(300,-100) returned error: %v", err)
	}
	if !(compressed < 300) {
		t.Errorf("EquivalentAmplitude(300,-100) = %v, want < 300", compressed)
	}
}

func TestGoodmanRejectsMeanAtOrAboveUts(t *testing.T) {
	m := steelTest()
	for _, mean := range []float64{800, 900} {
		if _, err := m.EquivalentAmplitude(300, mean); err == nil {
			t.Errorf("EquivalentAmplitude(300,%v) = nil error, want error", mean)
		}
	}
	eq, err := m.EquivalentAmplitude(300, 200)
	if err != nil {
		t.Fatalf("EquivalentAmplitude(300,200) returned error: %v", err)
	}
	want := 300.0 / (1 - 200.0/800.0)
	if math.Abs(eq-want) > 1e-9 {
		t.Errorf("EquivalentAmplitude = %v, want %v", eq, want)
	}
}

func TestFatigueLimitInfiniteLifeZeroDamage(t *testing.T) {
	m := steelTest()
	for _, amp := range []float64{150, 200} {
		life, err := m.LifeAt(amp)
		if err != nil {
			t.Fatalf("LifeAt(%v) returned error: %v", amp, err)
		}
		if !math.IsInf(life, 1) {
			t.Errorf("LifeAt(%v) = %v, want +Inf", amp, life)
		}
		d, err := m.BlockDamage(amp, 1000000)
		if err != nil {
			t.Fatalf("BlockDamage(%v) returned error: %v", amp, err)
		}
		if d != 0 {
			t.Errorf("BlockDamage(%v,1000000) = %v, want 0", amp, d)
		}
	}
}

func TestInterpolateMatchesFitModel(t *testing.T) {
	p1 := Point{Stress: 400, Life: 4768.37158203125}
	p2 := Point{Stress: 250, Life: 524288}
	model, err := FitTwoPoints(p1, p2)
	if err != nil {
		t.Fatalf("FitTwoPoints returned error: %v", err)
	}
	modelLife, err := model.LifeAt(300)
	if err != nil {
		t.Fatalf("model.LifeAt(300) returned error: %v", err)
	}
	interpLife, err := InterpolateLife(p1, p2, 300)
	if err != nil {
		t.Fatalf("InterpolateLife returned error: %v", err)
	}
	if math.Abs(interpLife-modelLife)/modelLife > 1e-12 {
		t.Errorf("InterpolateLife = %v, model LifeAt = %v, want equal", interpLife, modelLife)
	}
	stress, err := InterpolateStress(p1, p2, modelLife)
	if err != nil {
		t.Fatalf("InterpolateStress returned error: %v", err)
	}
	if math.Abs(stress-300)/300 > 1e-9 {
		t.Errorf("InterpolateStress = %v, want 300", stress)
	}
}

func TestSNTableRespectsFatigueLimit(t *testing.T) {
	m := steelTest()
	tab, err := m.SNTable(100, 500, 5)
	if err != nil {
		t.Fatalf("SNTable returned error: %v", err)
	}
	if tab.RowCount() != 5 {
		t.Errorf("RowCount = %d, want 5", tab.RowCount())
	}
	if !tab.Rows[0].BelowLimit {
		t.Errorf("row at 100 MPa (below Se=200) must be flagged below limit")
	}
	if !math.IsInf(tab.Rows[0].Life, 1) {
		t.Errorf("row 0 life = %v, want +Inf", tab.Rows[0].Life)
	}
	if tab.Rows[4].BelowLimit {
		t.Errorf("row at 500 MPa (above Se=200) must not be flagged below limit")
	}
	if math.IsInf(tab.Rows[4].Life, 1) {
		t.Errorf("row 4 life = %v, want finite", tab.Rows[4].Life)
	}
}

func TestSNTableRejectsBadRange(t *testing.T) {
	m := steelTest()
	if _, err := m.SNTable(500, 100, 5); err == nil {
		t.Errorf("SNTable(inverted range) = nil error, want error")
	}
	if _, err := m.SNTable(100, 500, 1); err == nil {
		t.Errorf("SNTable(too few steps) = nil error, want error")
	}
}

func TestNegativeAmplitudeErrors(t *testing.T) {
	m := steelTest()
	if _, err := m.LifeAt(-5); err == nil {
		t.Errorf("LifeAt(-5) = nil error, want error")
	}
	if _, err := m.EquivalentAmplitude(-5, 0); err == nil {
		t.Errorf("EquivalentAmplitude(-5,0) = nil error, want error")
	}
	life, err := m.LifeAt(0)
	if err != nil {
		t.Fatalf("LifeAt(0) returned error: %v", err)
	}
	if !math.IsInf(life, 1) {
		t.Errorf("LifeAt(0) = %v, want +Inf", life)
	}
}
