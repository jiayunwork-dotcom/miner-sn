// Command miner-sn is a high-cycle fatigue damage calculator. It reads a
// JSON block spectrum and prints, per block, the equivalent amplitude after
// the Goodman correction, the number of cycles to failure and the Miner
// partial damage, followed by the total damage and the failure verdict.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"miner-sn/internal/report"
	"miner-sn/internal/spectrum"
)

const usage = `miner-sn: high-cycle fatigue damage assessment (Basquin + Goodman + Palmgren-Miner).

usage:
  miner-sn damage [-json|-csv] <spectrum.json>   evaluate a block spectrum and print the report
  miner-sn help                     show this help

spectrum.json layout:
  material  {name, uts, fatigue_limit, basquin:{sf_prime,b}}
            or basquin replaced by sn_points:{points:[{s,n},{s,n}]}
  blocks    [{sigma_a, sigma_m, n}, ...]   stress in MPa, n in cycles

Rules:
  - S-N: sigma_a = sf'*(2*Nf)^b with b<0 and sf'>0; two points fit the
    same curve on log-log axes.
  - Amplitudes at or below the fatigue limit give infinite life and zero
    damage.
  - Mean stress is applied with the Goodman correction
    sigma_a,eq = sigma_a/(1-sigma_m/uts); sigma_m >= uts is an error.
  - D = sum(n/Nf); D >= 1 means the part has failed; the residual life
    ratio is 1-D.

Illegal inputs (non-existent file, negative exponent, negative amplitude,
mean stress at or above the ultimate strength, bad JSON) are reported on
stderr and exit non-zero.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "damage":
		if err := runDamage(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "miner-sn: %v\n", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "miner-sn: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}

// runDamage resolves the damage subcommand arguments and delegates to
// RunDamage, which writes the report to stdout.
func runDamage(args []string) error {
	fs := flag.NewFlagSet("damage", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "emit the report as JSON")
	asCSV := fs.Bool("csv", false, "emit the report as CSV")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("damage needs exactly one spectrum JSON file, got %d arguments", fs.NArg())
	}
	return RunDamage(os.Stdout, fs.Arg(0), *asJSON, *asCSV)
}

// RunDamage loads one spectrum file, computes the damage and prints the
// report to w. jsonOut and csvOut select the output format; when both are
// set, csvOut wins. Any failure is returned as an error.
func RunDamage(w io.Writer, path string, jsonOut, csvOut bool) error {
	c, err := spectrum.LoadFile(path)
	if err != nil {
		return err
	}
	if err := spectrum.GuardNonEmpty(c); err != nil {
		return err
	}
	res, err := spectrum.ComputeDamage(c)
	if err != nil {
		return err
	}
	rpt := report.FromResult(&c, c.Material, res)
	switch {
	case csvOut:
		return rpt.WriteCSV(w)
	case jsonOut:
		return rpt.WriteJSON(w)
	default:
		return report.Print(w, rpt)
	}
}
