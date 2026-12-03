package main

import (
	"strings"
	"testing"

	"github.com/gnolang/gno/gnovm/pkg/gnoenv"
	abci "github.com/gnolang/gno/tm2/pkg/bft/abci/types"
	"github.com/gnolang/gno/tm2/pkg/std"
)

func TestGrowth(t *testing.T) {
	// The first call (900) is setup and must not bend the slope.
	if g := growth([]int64{900, 100, 200, 300, 400}); g != 100 {
		t.Fatalf("growth = %v, want 100", g)
	}
	if g := growth([]int64{5, 7}); g != 0 {
		t.Fatalf("growth of 2 calls = %v, want 0", g)
	}
}

type depositEv struct {
	BytesDelta int64    `json:"bytes_delta"`
	FeeDelta   std.Coin `json:"fee_delta"`
	PkgPath    string   `json:"pkg_path"`
}

type unlockEv struct {
	BytesDelta int64    `json:"bytes_delta"`
	FeeRefund  std.Coin `json:"fee_refund"`
}

type otherEv struct {
	Type string `json:"type"`
}

func (depositEv) AssertABCIEvent() {}
func (unlockEv) AssertABCIEvent()  {}
func (otherEv) AssertABCIEvent()   {}

func TestStorage(t *testing.T) {
	evs := []abci.Event{
		depositEv{BytesDelta: 381, FeeDelta: std.Coin{Denom: "ugnot", Amount: 38100}},
		unlockEv{BytesDelta: -81, FeeRefund: std.Coin{Denom: "ugnot", Amount: 8100}},
		otherEv{Type: "Transfer"},
	}
	if b, u := storage(evs); b != 300 || u != 30000 {
		t.Fatalf("storage = %d B, %d ugnot; want 300 B, 30000 ugnot", b, u)
	}
}

func TestDiffFlags(t *testing.T) {
	base := Report{Realm: "gno.land/r/x", Results: []Result{
		{Func: "Add", Gas: []int64{1000, 1000, 1000}, Bytes: []int64{50, 50, 50}},
	}}
	head := Report{Realm: "gno.land/r/x", Results: []Result{
		{Func: "Add", Gas: []int64{1100, 1300, 1500}, Bytes: []int64{50, 60, 60}},
	}}
	out := diff(base, head)
	for _, want := range []string{"+10.0%", "costlier", "grows faster", "stores more", "1 of 1 calls flagged"} {
		if !strings.Contains(out, want) {
			t.Fatalf("diff missing %q:\n%s", want, out)
		}
	}
}

// TestMeasureSliceVsTree runs two real realms on in-memory nodes. Measured on
// gno 9b8e170 (30 notes): the slice gets about 2,700 gas dearer with every
// note and stores about 71 B each. The avl tree's gas steps up as it deepens
// and it stores about 2,000 B per note. The test checks the shape, not exact values.
func TestMeasureSliceVsTree(t *testing.T) {
	if testing.Short() {
		t.Skip("starts gno.land nodes")
	}
	sc := Scenario{Calls: []Step{{Func: "AddNote", Args: []string{"same text"}, Repeat: 30}}}
	slice, err := measure("testdata/notes_slice", gnoenv.RootDir(), sc)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := measure("testdata/notes_tree", gnoenv.RootDir(), sc)
	if err != nil {
		t.Fatal(err)
	}
	s, tr := slice.Results[0], tree.Results[0]
	gs := growth(s.Gas)
	t.Logf("slice: %+.0f gas per call, %.0f B per note. tree: %d -> %d gas, %.0f B per note",
		gs, later(s.Bytes), tr.Gas[0], tr.Gas[len(tr.Gas)-1], later(tr.Bytes))
	if gs < 1000 || gs > 10000 {
		t.Fatalf("slice growth %.0f gas per call, want the steady climb (1,000-10,000)", gs)
	}
	if later(tr.Bytes) <= later(s.Bytes) {
		t.Fatalf("tree stores %.0f B per note, slice %.0f B: want the tree to store more", later(tr.Bytes), later(s.Bytes))
	}
	// Same code, fresh node, same numbers.
	again, err := measure("testdata/notes_slice", gnoenv.RootDir(), sc)
	if err != nil {
		t.Fatal(err)
	}
	for i, g := range again.Results[0].Gas {
		if g != slice.Results[0].Gas[i] {
			t.Fatalf("call %d: gas %d then %d, want identical runs", i+1, slice.Results[0].Gas[i], g)
		}
	}
}
