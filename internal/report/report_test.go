package report

import (
	"encoding/json"
	"strings"
	"testing"

	"miner-sn/internal/material"
	"miner-sn/internal/spectrum"
)

// steelReport builds a DamageReport from the reference two-block spectrum.
func steelReport() DamageReport {
	mat, err := material.New("steel", 800, 200, material.BasquinModel{SfPrime: 1000, B: -0.1})
	if err != nil {
		panic(err)
	}
	c := spectrum.Case{Material: mat, Blocks: []spectrum.Block{
		{Amplitude: 350, Mean: 100, Cycles: 3000},
		{Amplitude: 250, Mean: 0, Cycles: 20000},
	}}
	res, err := spectrum.ComputeDamage(c)
	if err != nil {
		panic(err)
	}
	return FromResult(&c, mat, res)
}

func TestRenderContainsBlockNumbers(t *testing.T) {
	rendered := steelReport().Render()
	want := []string{
		"sigma_a = 1000",
		"0.6291",
		"0.0381",
		"total damage D = 0.6673",
		"failed: no",
		"0.3327",
	}
	for _, w := range want {
		if !strings.Contains(rendered, w) {
			t.Errorf("rendered report missing %q", w)
		}
	}
}

func TestRenderInfiniteLifeBlock(t *testing.T) {
	mat, err := material.New("steel", 800, 200, material.BasquinModel{SfPrime: 1000, B: -0.1})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	c := spectrum.Case{Material: mat, Blocks: []spectrum.Block{
		{Amplitude: 150, Mean: 0, Cycles: 1000000},
		{Amplitude: 350, Mean: 100, Cycles: 3000},
	}}
	res, err := spectrum.ComputeDamage(c)
	if err != nil {
		t.Fatalf("ComputeDamage returned error: %v", err)
	}
	rendered := FromResult(&c, mat, res).Render()
	if !strings.Contains(rendered, "+Inf") {
		t.Errorf("rendered report missing +Inf life for the sub-limit block")
	}
	if !containsField(rendered, "0") {
		t.Errorf("rendered report missing a zero damage row")
	}
}

// containsField reports whether any whitespace-separated token of the text
// equals want, so we can assert on a table cell without depending on column
// padding.
func containsField(text, want string) bool {
	for _, f := range strings.Fields(text) {
		if f == want {
			return true
		}
	}
	return false
}

func TestRenderFailedVerdict(t *testing.T) {
	mat, err := material.New("steel", 800, 200, material.BasquinModel{SfPrime: 1000, B: -0.1})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	c := spectrum.Case{Material: mat, Blocks: []spectrum.Block{
		{Amplitude: 400, Mean: 0, Cycles: 5000},
	}}
	res, err := spectrum.ComputeDamage(c)
	if err != nil {
		t.Fatalf("ComputeDamage returned error: %v", err)
	}
	rendered := FromResult(&c, mat, res).Render()
	if !strings.Contains(rendered, "failed: yes") {
		t.Errorf("rendered report missing failed verdict, got:\n%s", rendered)
	}
	if strings.Contains(rendered, "residual life ratio 1-D = 0.") {
		t.Errorf("rendered report shows a positive residual after failure")
	}
}

func TestJSONReportContent(t *testing.T) {
	text, err := steelReport().JSON()
	if err != nil {
		t.Fatalf("JSON returned error: %v", err)
	}
	var got JSONReport
	if err := json.Unmarshal([]byte(text), &got); err != nil {
		t.Fatalf("JSON output does not parse: %v", err)
	}
	if !(got.TotalDamage > 0.6 && got.TotalDamage < 0.7) {
		t.Errorf("TotalDamage = %v, want in (0.6, 0.7)", got.TotalDamage)
	}
	if got.Failed {
		t.Errorf("Failed = true, want false")
	}
	if !(got.ResidualLife > 0.3 && got.ResidualLife < 0.35) {
		t.Errorf("ResidualLife = %v, want in (0.3, 0.35)", got.ResidualLife)
	}
	if len(got.Blocks) != 2 {
		t.Errorf("Blocks count = %d, want 2", len(got.Blocks))
	}
	if !(got.Blocks[0].Damage > 0.62 && got.Blocks[0].Damage < 0.64) {
		t.Errorf("block 0 damage = %v, want about 0.6291", got.Blocks[0].Damage)
	}
	if got.Blocks[0].LifeStr == "" || got.Blocks[0].LifeStr == "+Inf" {
		t.Errorf("block 0 life string = %q, want finite", got.Blocks[0].LifeStr)
	}
}

func TestCSVReportRows(t *testing.T) {
	text, err := steelReport().CSV()
	if err != nil {
		t.Fatalf("CSV returned error: %v", err)
	}
	if !strings.HasPrefix(text, "index,sigma_a,sigma_m,n,sigma_a_eq,n_f,infinite,d_i") {
		t.Errorf("CSV missing header, got:\n%s", text)
	}
	if !strings.Contains(text, "1,350,100,3000,400,4.7684e+03,no,0.629146") {
		t.Errorf("CSV missing block 1 row, got:\n%s", text)
	}
	if !strings.Contains(text, "total_damage,0.6673") {
		t.Errorf("CSV missing summary row, got:\n%s", text)
	}
}

func TestPrintNilWriterErrors(t *testing.T) {
	if err := Print(nil, steelReport()); err == nil {
		t.Errorf("Print(nil, report) = nil error, want error")
	}
}
