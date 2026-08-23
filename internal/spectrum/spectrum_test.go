package spectrum

import (
	"testing"

	"miner-sn/internal/material"
)

// steelCase builds the reference spectrum used by several tests: the two
// blocks from example/steel-blocks.json.
func steelCase() Case {
	mat, err := material.New("steel", 800, 200, material.BasquinModel{SfPrime: 1000, B: -0.1})
	if err != nil {
		panic(err)
	}
	return Case{
		Material: mat,
		Blocks: []Block{
			{Amplitude: 350, Mean: 100, Cycles: 3000},
			{Amplitude: 250, Mean: 0, Cycles: 20000},
		},
	}
}

func TestAllBlocksBelowLimitZeroDamage(t *testing.T) {
	mat, err := material.New("steel", 800, 200, material.BasquinModel{SfPrime: 1000, B: -0.1})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	c := Case{Material: mat, Blocks: []Block{
		{Amplitude: 150, Mean: 0, Cycles: 1000000},
		{Amplitude: 100, Mean: 0, Cycles: 500000},
		{Amplitude: 199, Mean: 0, Cycles: 8000000},
	}}
	res, err := ComputeDamage(c)
	if err != nil {
		t.Fatalf("ComputeDamage returned error: %v", err)
	}
	if res.TotalD != 0 {
		t.Errorf("TotalD = %v, want 0", res.TotalD)
	}
	if res.Failed {
		t.Errorf("Failed = true, want false when D=0")
	}
	if res.Residual != 1 {
		t.Errorf("Residual = %v, want 1", res.Residual)
	}
}

func TestDoubledCyclesDoublesDamage(t *testing.T) {
	mat, err := material.New("steel", 800, 200, material.BasquinModel{SfPrime: 1000, B: -0.1})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	base := Case{Material: mat, Blocks: []Block{{Amplitude: 300, Mean: 0, Cycles: 10000}}}
	one, err := ComputeDamage(base)
	if err != nil {
		t.Fatalf("ComputeDamage(base) returned error: %v", err)
	}
	two, err := ComputeDamage(ScaleCycles(base, 0, 2))
	if err != nil {
		t.Fatalf("ComputeDamage(doubled) returned error: %v", err)
	}
	if !material.ApproxEqual(two.TotalD, 2*one.TotalD, 1e-9) {
		t.Errorf("doubled D = %v, want 2*%v = %v", two.TotalD, one.TotalD, 2*one.TotalD)
	}
}

func TestScaleOneBlockProportionalDamage(t *testing.T) {
	base := steelCase()
	before, err := ComputeDamage(base)
	if err != nil {
		t.Fatalf("ComputeDamage returned error: %v", err)
	}
	after, err := ComputeDamage(ScaleCycles(base, 0, 10))
	if err != nil {
		t.Fatalf("ComputeDamage(scaled) returned error: %v", err)
	}
	dBefore := before.Blocks[0].Damage
	dAfter := after.Blocks[0].Damage
	if !material.ApproxEqual(dAfter, 10*dBefore, 1e-9) {
		t.Errorf("block 0 damage = %v, want 10*%v = %v", dAfter, dBefore, 10*dBefore)
	}
	otherBefore := before.Blocks[1].Damage
	otherAfter := after.Blocks[1].Damage
	if !material.ApproxEqual(otherAfter, otherBefore, 1e-12) {
		t.Errorf("block 1 damage changed: %v vs %v", otherBefore, otherAfter)
	}
}

func TestSwapBlockOrderKeepsTotalDamage(t *testing.T) {
	base := steelCase()
	before, err := ComputeDamage(base)
	if err != nil {
		t.Fatalf("ComputeDamage returned error: %v", err)
	}
	swapped := SwapBlocks(base, 0, 1)
	if swapped.Blocks[0].Amplitude != 250 || swapped.Blocks[1].Amplitude != 350 {
		t.Fatalf("SwapBlocks did not exchange the blocks")
	}
	after, err := ComputeDamage(swapped)
	if err != nil {
		t.Fatalf("ComputeDamage(swapped) returned error: %v", err)
	}
	if !material.ApproxEqual(after.TotalD, before.TotalD, 1e-12) {
		t.Errorf("reordered D = %v, want %v", after.TotalD, before.TotalD)
	}
}

func TestFailureThresholdAndResidual(t *testing.T) {
	mat, err := material.New("steel", 800, 200, material.BasquinModel{SfPrime: 1000, B: -0.1})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	over := Case{Material: mat, Blocks: []Block{{Amplitude: 400, Mean: 0, Cycles: 5000}}}
	overRes, err := ComputeDamage(over)
	if err != nil {
		t.Fatalf("ComputeDamage(over) returned error: %v", err)
	}
	if !overRes.Failed {
		t.Errorf("Failed = false, want true when D>=1 (D=%v)", overRes.TotalD)
	}
	if overRes.Residual > 0 {
		t.Errorf("Residual = %v, want <=0 after failure", overRes.Residual)
	}

	survive := Case{Material: mat, Blocks: []Block{{Amplitude: 400, Mean: 0, Cycles: 4000}}}
	surviveRes, err := ComputeDamage(survive)
	if err != nil {
		t.Fatalf("ComputeDamage(survive) returned error: %v", err)
	}
	if surviveRes.Failed {
		t.Errorf("Failed = true, want false when D<1 (D=%v)", surviveRes.TotalD)
	}
	if !(surviveRes.Residual > 0) {
		t.Errorf("Residual = %v, want positive while surviving", surviveRes.Residual)
	}
}

func TestGoodmanMeanFlipsFailureVerdict(t *testing.T) {
	mat, err := material.New("steel", 800, 200, material.BasquinModel{SfPrime: 1000, B: -0.1})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	noMean := Case{Material: mat, Blocks: []Block{{Amplitude: 380, Mean: 0, Cycles: 7900}}}
	noMeanRes, err := ComputeDamage(noMean)
	if err != nil {
		t.Fatalf("ComputeDamage(noMean) returned error: %v", err)
	}
	if noMeanRes.Failed {
		t.Fatalf("baseline without mean stress already failed (D=%v), need D<1", noMeanRes.TotalD)
	}
	withMean := Case{Material: mat, Blocks: []Block{{Amplitude: 380, Mean: 200, Cycles: 7900}}}
	withMeanRes, err := ComputeDamage(withMean)
	if err != nil {
		t.Fatalf("ComputeDamage(withMean) returned error: %v", err)
	}
	if !withMeanRes.Failed {
		t.Errorf("Failed = false with tensile mean, want true (D=%v vs baseline %v)",
			withMeanRes.TotalD, noMeanRes.TotalD)
	}
	if !(withMeanRes.TotalD > noMeanRes.TotalD) {
		t.Errorf("D with mean %v must exceed D without mean %v", withMeanRes.TotalD, noMeanRes.TotalD)
	}
}

func TestBlockValidateRejectsNegativeAmplitude(t *testing.T) {
	b := Block{Amplitude: -50, Mean: 0, Cycles: 100}
	if err := b.Validate(800); err == nil {
		t.Errorf("Validate(-50) = nil error, want error")
	}
	zero := Block{Amplitude: 300, Mean: 0, Cycles: 0}
	if err := zero.Validate(800); err == nil {
		t.Errorf("Validate(cycles=0) = nil error, want error")
	}
	meanAtUts := Block{Amplitude: 300, Mean: 800, Cycles: 100}
	if err := meanAtUts.Validate(800); err == nil {
		t.Errorf("Validate(mean=uts) = nil error, want error")
	}
}

func TestParseRejectsUnknownField(t *testing.T) {
	raw := `{"material":{"name":"steel","uts":800,"fatigue_limit":200,
		"basquin":{"sf_prime":1000,"b":-0.1},"typo_field":1},
		"blocks":[{"sigma_a":300,"sigma_m":0,"n":1000}]}`
	if _, err := ParseJSON([]byte(raw)); err == nil {
		t.Errorf("ParseJSON with unknown field = nil error, want error")
	}
}

func TestParseRequiresSingleSnDefinition(t *testing.T) {
	both := `{"material":{"name":"steel","uts":800,"fatigue_limit":200,
		"basquin":{"sf_prime":1000,"b":-0.1},
		"sn_points":{"points":[{"s":400,"n":10000},{"s":250,"n":1000000}]}},
		"blocks":[]}`
	if _, err := ParseJSON([]byte(both)); err == nil {
		t.Errorf("ParseJSON with both definitions = nil error, want error")
	}
	neither := `{"material":{"name":"steel","uts":800,"fatigue_limit":200},
		"blocks":[]}`
	if _, err := ParseJSON([]byte(neither)); err == nil {
		t.Errorf("ParseJSON with no S-N definition = nil error, want error")
	}
}

func TestParseTwoPointCase(t *testing.T) {
	// The two points sit exactly on the explicit Basquin curve
	// sf'=1000, b=-0.1 (LifeAt(400)=4768.37, LifeAt(250)=524288), so the
	// fitted model must reproduce the same damage as the explicit one.
	raw := `{"material":{"name":"steel","uts":800,"fatigue_limit":200,
		"sn_points":{"points":[{"s":400,"n":4768.37158203125},{"s":250,"n":524288}]}},
		"blocks":[{"sigma_a":300,"sigma_m":0,"n":10000}]}`
	c, err := ParseJSON([]byte(raw))
	if err != nil {
		t.Fatalf("ParseJSON returned error: %v", err)
	}
	res, err := ComputeDamage(c)
	if err != nil {
		t.Fatalf("ComputeDamage returned error: %v", err)
	}
	if !(res.TotalD > 0 && res.TotalD < 1) {
		t.Errorf("TotalD = %v, want between 0 and 1", res.TotalD)
	}
	// The two-point fit must reproduce the explicit Basquin life for the
	// same amplitude, so the partial damage matches a direct model.
	explicit, err := material.New("steel", 800, 200, material.BasquinModel{SfPrime: 1000, B: -0.1})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	explicitCase := Case{Material: explicit, Blocks: []Block{{Amplitude: 300, Mean: 0, Cycles: 10000}}}
	explicitRes, err := ComputeDamage(explicitCase)
	if err != nil {
		t.Fatalf("ComputeDamage(explicit) returned error: %v", err)
	}
	if !material.ApproxEqual(res.TotalD, explicitRes.TotalD, 1e-6) {
		t.Errorf("two-point D = %v, explicit Basquin D = %v, want equal", res.TotalD, explicitRes.TotalD)
	}
}

func TestEquivalentSpectrumKeepsDamage(t *testing.T) {
	c := steelCase()
	res, err := ComputeDamage(c)
	if err != nil {
		t.Fatalf("ComputeDamage returned error: %v", err)
	}
	eqs, err := c.EquivalentSpectrum()
	if err != nil {
		t.Fatalf("EquivalentSpectrum returned error: %v", err)
	}
	if len(eqs) != len(c.Blocks) {
		t.Fatalf("EquivalentSpectrum returned %d blocks, want %d", len(eqs), len(c.Blocks))
	}
	total := 0.0
	for i, eq := range eqs {
		if eq.Infinite {
			continue
		}
		dpc, err := DamagePerCycle(eq, c.Material)
		if err != nil {
			t.Fatalf("DamagePerCycle returned error: %v", err)
		}
		got := dpc * eq.Cycles
		want := res.Blocks[i].Damage
		if !material.ApproxEqual(got, want, 1e-9) {
			t.Errorf("block %d damage = %v, want %v", i, got, want)
		}
		total += got
	}
	if !material.ApproxEqual(total, res.TotalD, 1e-9) {
		t.Errorf("equivalent-spectrum D = %v, want %v", total, res.TotalD)
	}
}

func TestStatsSummary(t *testing.T) {
	c := steelCase()
	st, err := c.Stats()
	if err != nil {
		t.Fatalf("Stats returned error: %v", err)
	}
	if st.BlockCount != 2 {
		t.Errorf("BlockCount = %d, want 2", st.BlockCount)
	}
	if st.TotalCycles != 23000 {
		t.Errorf("TotalCycles = %v, want 23000", st.TotalCycles)
	}
	if st.MinAmplitude != 250 || st.MaxAmplitude != 350 {
		t.Errorf("amplitude range = [%v,%v], want [250,350]", st.MinAmplitude, st.MaxAmplitude)
	}
	if st.SubLimitCount != 0 {
		t.Errorf("SubLimitCount = %d, want 0", st.SubLimitCount)
	}
}

func TestWorstBlockIndex(t *testing.T) {
	res, err := ComputeDamage(steelCase())
	if err != nil {
		t.Fatalf("ComputeDamage returned error: %v", err)
	}
	idx, d, ok := WorstBlock(res)
	if !ok {
		t.Fatalf("WorstBlock returned ok=false")
	}
	if idx != 0 {
		t.Errorf("WorstBlock index = %d, want 0", idx)
	}
	if !material.ApproxEqual(d, 0.6291, 1e-3) {
		t.Errorf("WorstBlock damage = %v, want about 0.6291", d)
	}
}

func TestSteelBlocksExpectedMagnitude(t *testing.T) {
	res, err := ComputeDamage(steelCase())
	if err != nil {
		t.Fatalf("ComputeDamage returned error: %v", err)
	}
	if !(res.TotalD > 0.6 && res.TotalD < 0.7) {
		t.Errorf("TotalD = %v, want in (0.6, 0.7)", res.TotalD)
	}
	if res.Failed {
		t.Errorf("Failed = true, want false for the example spectrum")
	}
}
