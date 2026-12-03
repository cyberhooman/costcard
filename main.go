// Command costcard shows what each function of a Gno realm costs to call:
// gas, storage deposit, and how fast the gas grows as the realm fills up.
//
// It starts a fresh in-memory gno.land node, loads the realm and its imports,
// runs the calls listed in the realm's costcard.toml, and prints a table.
// A fresh node every run means the same code always gives the same numbers,
// so two reports can be compared line by line (costcard diff).
//
//	costcard run [-root GNOROOT] [-scenario FILE] [-json FILE] REALM_DIR
//	costcard diff BASE.json HEAD.json
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gnolang/gno/gnovm/pkg/gnoenv"
	"github.com/pelletier/go-toml"
)

const usage = `usage:
  costcard run [-root GNOROOT] [-scenario FILE] [-json FILE] REALM_DIR
  costcard diff BASE.json HEAD.json
  costcard rows REPORT.json   (the rows argument for the realm's Publish)`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "run":
		err = cmdRun(os.Args[2:])
	case "diff":
		err = cmdDiff(os.Args[2:])
	case "rows":
		err = cmdRows(os.Args[2:])
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "costcard:", err)
		os.Exit(1)
	}
}

// Scenario is the costcard.toml next to the realm's gnomod.toml:
//
//	[[call]]
//	func = "AddNote"
//	args = ["hello"]
//	repeat = 50
type Scenario struct {
	Calls []Step `toml:"call"`
}

// Step is one function called Repeat times. "{i}" in an argument becomes the
// call number (1, 2, ...), for things that must be unique, like a board name.
// Send is coins to send with each call, like "1000ugnot".
type Step struct {
	Func   string   `toml:"func"`
	Args   []string `toml:"args"`
	Repeat int      `toml:"repeat"`
	Send   string   `toml:"send"`
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	root := fs.String("root", gnoenv.RootDir(), "gno repository root (stdlibs and examples)")
	scenario := fs.String("scenario", "", "scenario file (default REALM_DIR/costcard.toml)")
	jsonOut := fs.String("json", "", "also write the raw report as JSON to this file")
	fs.Parse(args)
	if fs.NArg() != 1 {
		return errors.New(usage)
	}
	dir := fs.Arg(0)
	if *scenario == "" {
		*scenario = filepath.Join(dir, "costcard.toml")
	}

	var sc Scenario
	data, err := os.ReadFile(*scenario)
	if err != nil {
		return err
	}
	if err := toml.Unmarshal(data, &sc); err != nil {
		return fmt.Errorf("%s: %w", *scenario, err)
	}
	if len(sc.Calls) == 0 {
		return fmt.Errorf("%s: no [[call]] entries", *scenario)
	}

	rep, err := measure(dir, *root, sc)
	if err != nil {
		return err
	}
	if *jsonOut != "" {
		b, _ := json.MarshalIndent(rep, "", "  ")
		if err := os.WriteFile(*jsonOut, b, 0o644); err != nil {
			return err
		}
	}
	fmt.Print(markdown(rep))
	return nil
}

// cmdRows prints a JSON report as the rows argument of the realm's Publish.
func cmdRows(args []string) error {
	if len(args) != 1 {
		return errors.New(usage)
	}
	b, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	var rep Report
	if err := json.Unmarshal(b, &rep); err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	fmt.Print(rows(rep))
	return nil
}

func cmdDiff(args []string) error {
	if len(args) != 2 {
		return errors.New(usage)
	}
	var reps [2]Report
	for i, p := range args {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(b, &reps[i]); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
	}
	fmt.Print(diff(reps[0], reps[1]))
	return nil
}
