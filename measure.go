package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gnolang/gno/gno.land/pkg/gnoclient"
	"github.com/gnolang/gno/gno.land/pkg/gnoland"
	"github.com/gnolang/gno/gno.land/pkg/gnoland/ugnot"
	"github.com/gnolang/gno/gno.land/pkg/integration"
	"github.com/gnolang/gno/gno.land/pkg/sdk/vm"
	"github.com/gnolang/gno/gnovm/pkg/gnomod"
	abci "github.com/gnolang/gno/tm2/pkg/bft/abci/types"
	rpcclient "github.com/gnolang/gno/tm2/pkg/bft/rpc/client"
	"github.com/gnolang/gno/tm2/pkg/log"
	"github.com/gnolang/gno/tm2/pkg/std"
)

// Report is everything one run measured. Per-call numbers are kept raw,
// so the summary (first call, growth) can be recomputed by diff.
type Report struct {
	Realm   string   `json:"realm"`
	Results []Result `json:"results"`
}

// Result holds one scenario step: one value per call, in call order.
type Result struct {
	Func  string   `json:"func"`
	Args  []string `json:"args,omitempty"`
	Gas   []int64  `json:"gas"`   // gas used
	Bytes []int64  `json:"bytes"` // net storage change, all realms the call touched
	Ugnot []int64  `json:"ugnot"` // net storage deposit: locked minus refunded
}

// Generous limits: we measure what a call uses, we never want it cut short.
const (
	gasWanted = 50_000_000
	gasFee    = 2_100_000 // ugnot, enough for gasWanted at the testing gas price
)

// errFail is how the gno testing helpers stop us: mustT turns their FailNow into a panic.
var errFail = errors.New("node setup failed")

// mustT lets us reuse the integration package's node helpers outside a test.
type mustT struct{ msg string }

func (t *mustT) Errorf(format string, args ...any) { t.msg = fmt.Sprintf(format, args...) }
func (t *mustT) FailNow()                          { panic(errFail) }

// measure starts a fresh in-memory node with the realm in dir and its imports
// from root/examples, then runs every step of sc and records each call.
func measure(dir, root string, sc Scenario) (rep Report, err error) {
	t := &mustT{}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v: %s", r, t.msg)
		}
	}()

	mod, err := gnomod.ParseDir(dir)
	if err != nil {
		return rep, err
	}
	rep.Realm = mod.Module

	// The realm and everything it imports go in as genesis transactions.
	loader := integration.NewPkgsLoader()
	if err := loader.LoadPackage(filepath.Join(root, "examples"), dir, ""); err != nil {
		return rep, err
	}
	key, err := integration.GeneratePrivKeyFromMnemonic(integration.DefaultAccount_Seed, "", 0, 0)
	if err != nil {
		return rep, err
	}
	txs, err := loader.GenerateTxs(key, std.NewFee(gasWanted, std.MustParseCoin(ugnot.ValueString(gasFee))), nil)
	if err != nil {
		return rep, err
	}

	cfg := integration.TestingMinimalNodeConfig(root)
	cfg.SkipGenesisSigVerification = true
	state := cfg.Genesis.AppState.(gnoland.GnoGenesisState)
	state.Balances = integration.LoadDefaultGenesisBalanceFile(t, root)
	state.Txs = txs
	integration.LoadDefaultGenesisParamFile(t, root, &state)
	cfg.Genesis.AppState = state

	node, addr := integration.TestingInMemoryNode(t, log.NewNoopLogger(), cfg)
	defer node.Stop()

	signer, err := gnoclient.SignerFromBip39(integration.DefaultAccount_Seed, cfg.Genesis.ChainID, "", 0, 0)
	if err != nil {
		return rep, err
	}
	rpc, err := rpcclient.NewHTTPClient(addr)
	if err != nil {
		return rep, err
	}
	client := gnoclient.Client{Signer: signer, RPCClient: rpc}
	caller := key.PubKey().Address()

	for _, step := range sc.Calls {
		r := Result{Func: step.Func, Args: step.Args}
		send, err := std.ParseCoins(step.Send)
		if err != nil {
			return rep, fmt.Errorf("%s: send %q: %w", step.Func, step.Send, err)
		}
		for i := 0; i < max(step.Repeat, 1); i++ {
			args := make([]string, len(step.Args))
			for j, a := range step.Args {
				args[j] = strings.ReplaceAll(a, "{i}", strconv.Itoa(i+1))
			}
			// Account and sequence 0: gnoclient reads both from the node.
			res, err := client.Call(gnoclient.BaseTxCfg{GasFee: ugnot.ValueString(gasFee), GasWanted: gasWanted},
				vm.MsgCall{Caller: caller, Send: send, PkgPath: rep.Realm, Func: step.Func, Args: args})
			if err != nil {
				return rep, fmt.Errorf("%s, call %d: %w", step.Func, i+1, err)
			}
			b, u := storage(res.DeliverTx.Events)
			r.Gas = append(r.Gas, res.DeliverTx.GasUsed)
			r.Bytes = append(r.Bytes, b)
			r.Ugnot = append(r.Ugnot, u)
		}
		rep.Results = append(rep.Results, r)
	}
	return rep, nil
}

// storage adds up the storage events of one transaction: StorageDepositEvent
// (bytes_delta, fee_delta) and StorageUnlockEvent (negative bytes_delta, fee_refund).
// Read through JSON so we don't depend on the event types' package.
func storage(events []abci.Event) (bytes, ugnot int64) {
	type coin struct {
		Amount int64 `json:"amount"`
	}
	for _, ev := range events {
		var e struct {
			Bytes  int64 `json:"bytes_delta"`
			Lock   *coin `json:"fee_delta"`
			Refund *coin `json:"fee_refund"`
		}
		j, err := json.Marshal(ev)
		if err != nil || json.Unmarshal(j, &e) != nil {
			continue
		}
		bytes += e.Bytes
		if e.Lock != nil {
			ugnot += e.Lock.Amount
		}
		if e.Refund != nil {
			ugnot -= e.Refund.Amount
		}
	}
	return bytes, ugnot
}
