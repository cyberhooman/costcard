package main

import (
	"fmt"
	"strings"
)

// growth is the gas added per call: the least-squares slope of gas against
// call number. The first call is left out because it often pays one-time
// setup (allocating a slice, creating a tree root). 0 with under 3 calls.
func growth(gas []int64) float64 {
	if len(gas) < 3 {
		return 0
	}
	ys := gas[1:]
	n := float64(len(ys))
	var sx, sy, sxx, sxy float64
	for i, y := range ys {
		x := float64(i)
		sx, sy, sxx, sxy = sx+x, sy+float64(y), sxx+x*x, sxy+x*float64(y)
	}
	return (n*sxy - sx*sy) / (n*sxx - sx*sx)
}

// later is the mean of every call after the first, or the first if alone, or 0 if empty.
func later(xs []int64) float64 {
	if len(xs) == 0 {
		return 0
	}
	if len(xs) < 2 {
		return float64(xs[0])
	}
	var s int64
	for _, x := range xs[1:] {
		s += x
	}
	return float64(s) / float64(len(xs)-1)
}

func label(r Result) string {
	if len(r.Args) == 0 {
		return r.Func + "()"
	}
	return fmt.Sprintf("%s(%s)", r.Func, strings.Join(quote(r.Args), ", "))
}

func quote(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		if len(a) > 24 {
			a = a[:21] + "..."
		}
		out[i] = fmt.Sprintf("%q", a)
	}
	return out
}

func gnot(ugnot float64) string { return fmt.Sprintf("%.4f", ugnot/1e6) }

// markdown is the table costcard run prints, ready for a README or a PR.
func markdown(rep Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### Cost card: %s\n\n", rep.Realm)
	b.WriteString("| Call | Calls | Gas, 1st call | Gas, last call | Gas added per call | Storage, 1st call | Storage, later calls | Deposit, later calls |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range rep.Results {
		fmt.Fprintf(&b, "| `%s` | %d | %d | %d | %+.0f | %d B | %.0f B | %s GNOT |\n",
			label(r), len(r.Gas), r.Gas[0], r.Gas[len(r.Gas)-1], growth(r.Gas), r.Bytes[0], later(r.Bytes), gnot(later(r.Ugnot)))
	}
	b.WriteString("\nGas added per call is the average climb from call 2 on. Near 0 is flat. Storage is locked as a deposit and refunded when freed.\n")
	return b.String()
}

// rows is the report in the format the costcard realm's Publish takes:
// one line per call, call|calls|gas1|gasLast|growth|bytes|ugnot.
func rows(rep Report) string {
	var b strings.Builder
	for _, r := range rep.Results {
		g := growth(r.Gas)
		if g*10000 < float64(r.Gas[0]) { // under 0.01% a call, or falling: flat
			g = 0
		}
		fmt.Fprintf(&b, "%s|%d|%d|%d|%.0f|%.0f|%.0f\n",
			strings.ReplaceAll(label(r), "|", "/"), len(r.Gas), r.Gas[0], r.Gas[len(r.Gas)-1], g, later(r.Bytes), later(r.Ugnot))
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// warnPct is the change in first-call gas worth a flag in a PR comment.
const warnPct = 5.0

// diff compares two reports step by step (matched by function and arguments).
func diff(base, head Report) string {
	old := map[string]Result{}
	for _, r := range base.Results {
		old[label(r)] = r
	}
	var b strings.Builder
	fmt.Fprintf(&b, "### Cost card diff: %s\n\n", head.Realm)
	b.WriteString("| Call | Gas, 1st call | Gas added per call | Storage, later calls | Deposit per call | |\n|---|---:|---:|---:|---:|---|\n")
	flagged := 0
	for _, h := range head.Results {
		o, ok := old[label(h)]
		if !ok {
			fmt.Fprintf(&b, "| `%s` | %d | %+.0f | %.0f B | %s GNOT | new |\n", label(h), h.Gas[0], growth(h.Gas), later(h.Bytes), gnot(later(h.Ugnot)))
			continue
		}
		pct := 100 * float64(h.Gas[0]-o.Gas[0]) / float64(o.Gas[0])
		gOld, gNew := growth(o.Gas), growth(h.Gas)
		sOld, sNew := later(o.Bytes), later(h.Bytes)
		var why []string
		if pct > warnPct {
			why = append(why, "costlier")
		}
		if gNew > gOld+100 && gNew > 1.1*gOld {
			why = append(why, "grows faster")
		}
		if sNew > sOld {
			why = append(why, "stores more")
		}
		note := "ok"
		if len(why) > 0 {
			note = "⚠ " + strings.Join(why, ", ")
			flagged++
		}
		fmt.Fprintf(&b, "| `%s` | %d → %d (%+.1f%%) | %+.0f → %+.0f | %.0f → %.0f B | %s → %s GNOT | %s |\n",
			label(h), o.Gas[0], h.Gas[0], pct, gOld, gNew, sOld, sNew, gnot(later(o.Ugnot)), gnot(later(h.Ugnot)), note)
	}
	fmt.Fprintf(&b, "\n%d of %d calls flagged.\n", flagged, len(head.Results))
	return b.String()
}
