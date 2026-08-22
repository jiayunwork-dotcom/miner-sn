package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"miner-sn/internal/report"
)

func TestRunDamageReportsExpectedNumbers(t *testing.T) {
	var buf bytes.Buffer
	if err := RunDamage(&buf, "example/steel-blocks.json", false, false); err != nil {
		t.Fatalf("RunDamage returned error: %v", err)
	}
	out := buf.String()
	for _, w := range []string{
		"total damage D = 0.6673",
		"failed: no",
		"0.6291",
		"0.0381",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("report output missing %q", w)
		}
	}
}

func TestRunDamageJSONOutput(t *testing.T) {
	var buf bytes.Buffer
	if err := RunDamage(&buf, "example/steel-blocks.json", true, false); err != nil {
		t.Fatalf("RunDamage(json) returned error: %v", err)
	}
	var got report.JSONReport
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("JSON output does not parse: %v", err)
	}
	if got.Failed {
		t.Errorf("Failed = true, want false")
	}
	if !(got.TotalDamage > 0.6 && got.TotalDamage < 0.7) {
		t.Errorf("TotalDamage = %v, want in (0.6, 0.7)", got.TotalDamage)
	}
	if got.Material.Name != "steel" {
		t.Errorf("material name = %q, want steel", got.Material.Name)
	}
}

func TestRunDamageMissingFileReturnsError(t *testing.T) {
	var buf bytes.Buffer
	if err := RunDamage(&buf, "no-such-file.json", false, false); err == nil {
		t.Errorf("RunDamage(missing file) = nil error, want error")
	}
}

func TestRunDamageNegativeAmplitudeReturnsError(t *testing.T) {
	var buf bytes.Buffer
	if err := RunDamage(&buf, "testdata/negative-amplitude.json", false, false); err == nil {
		t.Errorf("RunDamage(negative amplitude) = nil error, want error")
	}
}

func TestRunDamageWrongArgumentCount(t *testing.T) {
	if err := runDamage(nil); err == nil {
		t.Errorf("runDamage() = nil error, want error")
	}
	if err := runDamage([]string{"a.json", "b.json"}); err == nil {
		t.Errorf("runDamage(two files) = nil error, want error")
	}
}
