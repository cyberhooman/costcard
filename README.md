# costcard

Mira is about to merge a pull request that moves her guestbook realm from a slice to an avl.Tree, because she read that trees scale better. Within a minute of the push, a comment on the PR tells her that each new signature would now lock 22 times more GNOT as storage deposit, so she finds out before her visitors pay for it.

![The costcard comment on a real pull request: first call +81.7% gas, deposit per signature 0.0092 to 0.2025 GNOT](docs/shots/cover.png)

costcard measures what each function of a Gno realm costs to call. Gas, storage bytes, the GNOT deposit, and how fast the gas climbs as the realm fills up. It runs as a CLI and as a GitHub Action that comments the change on every pull request. A realm on Gno.land mainnet stores the published cards, so anyone can look up what a call costs before they sign it.

Measured, not estimated. costcard runs your calls on a real gno.land node and reads what the VM charged.

## What you see on a pull request

![The bot comment on PR #1: Sign() first call 1719709 to 3124789 gas, storage 92 to 2025 B, flagged](docs/shots/pr-comment.png)

This is [pull request #1](https://github.com/cyberhooman/costcard/pull/1) on this repo, with the comment the Action really posted. The change itself is small and looks like an improvement.

![The code change: a slice of strings becomes an avl.Tree](docs/shots/pr-files.png)

Here is what costcard measured, 30 signatures on each side:

| | Slice (main) | avl.Tree (the PR) |
|---|---:|---:|
| Gas for the first signature | 1,719,709 | 3,124,789 |
| Gas added per signature | +3,462 | +89,216 |
| Storage per signature | 92 B | 2,025 B |
| Deposit per signature | 0.0092 GNOT | 0.2025 GNOT |

So the tree costs 82% more gas on the first call, and its gas climbs 26 times faster per signature. Every node of the tree is its own stored object, and at this size that overhead is bigger than the slice it replaced. The tree may still win at some much larger size. I have not measured where that crossover is, so I do not claim it. The point is that you see the numbers on the PR, not after deploy.

The comment updates itself on every push. If nothing got costlier, every row says ok.

## Why this matters on Gno

On gno.land every byte a realm stores locks a deposit of 100 ugnot. The caller pays it, and gets it back only when the data is freed. Gas also depends on how much state a call loads, so a function can get dearer every time someone uses it. You do not see that on your first test call. You see it when the realm is popular.

The docs say to measure gas with gnodev before you deploy. That works for one call at a time. costcard does it for a whole scenario, on every PR, and keeps the numbers so two versions can be compared line by line.

## How it measures

![costcard run and costcard diff in a terminal](docs/shots/cli.png)

1. It starts a fresh in-memory gno.land node with the gno.land integration package, the same node the gno repo tests use.
2. It loads your realm and everything it imports from the gno examples, as genesis transactions.
3. It runs the calls in your `costcard.toml` through gnoclient, one real transaction each.
4. For each call it records GasUsed from the transaction result, and the storage change and deposit from the StorageDeposit and StorageUnlock events the VM emits.
5. It prints a markdown card and, with `-json`, keeps every raw number.

A fresh node every run means the same code always gives the same numbers. I checked this twice. Two runs on my laptop gave identical gas for every call. Then the GitHub runner, on Linux, gave the exact same numbers as my Windows laptop for the guestbook PR. That is what makes a diff between two branches meaningful.

A scenario is a small file next to your gnomod.toml:

```toml
[[call]]
func = "Sign"
args = ["Nice realm, see you on mainnet"]
repeat = 30
```

`{i}` in an argument becomes the call number, for things that must be unique like a token symbol. `send = "1000000ugnot"` sends coins with each call.

## Cards on chain, readable in gnoweb

![The registry realm on Onyx testnet lists every published card](docs/shots/onyx-index.png)

The registry realm lives at [gno.land/r/g18mljgfdlfumsm8ac0dnuxkst6t0g300nlae467/costcard](https://gno.land/r/g18mljgfdlfumsm8ac0dnuxkst6t0g300nlae467/costcard) on Gno.land mainnet (chain gnoland-1). The first copy, from 3 Dec, is still on the [Onyx testnet](https://onyx.testnets.gno.land/r/g18mljgfdlfumsm8ac0dnuxkst6t0g300nlae467/costcard). It does three things.

- `Publish(target, gno, rows)` stores a card. Each publisher keeps one card per realm, so nobody can overwrite someone else's numbers.
- `Render` shows the index, and `costcard:<realm path>` shows one card, with a column that says after how many calls the gas doubles at the measured rate.
- `Lookup(realm, func)` returns the first-call gas and the deposit. A wallet or a frontend can ask it through vm/qeval before showing the sign screen.

![The card for grc20factory: launching a token locks about 1 GNOT](docs/shots/onyx-card.png)

A real lookup against mainnet:

```
$ gnokey query vm/qeval -remote https://rpc.gno.land:443 \
    -data 'gno.land/r/g18mljgfdlfumsm8ac0dnuxkst6t0g300nlae467/costcard.Lookup("gno.land/r/demo/defi/grc20factory", "New")'
data: (11196114 int64)
(1006547 int64)
(true bool)
```

That is 11.2 million gas and 1.0065 GNOT locked to launch one token. The realm has 3 gno tests and passes gno lint.

## Five real realms

I ran costcard on five realms from the gno examples, at commit 9b8e170. Raw numbers are in `out/`, and the cards are on chain.

| Realm | What I called | What costcard found |
|---|---|---|
| r/demo/defi/grc20factory | New, 20 token launches | Each launch locks about 1.0 GNOT (10 KB). Gas went from 11.2M on the first launch to a peak of 17.1M on the 14th, 53% more |
| r/demo/profile | SetStringField, a new field each time | Each new field locks 0.21 GNOT (2.1 KB) and adds about 102k gas to the next call |
| r/demo/profile | SetStringField, the same field again | Flat. 0 bytes after the first call |
| r/demo/defi/foo20 | Faucet and Transfer | Close to flat, within 9% over 20 calls |
| r/gnoland/wugnot and r/demo/counter | Deposit, Withdraw, Increment | Flat |

![The profile card: editing a field is flat, adding fields gets dearer](docs/shots/onyx-profile.png)

None of this is a bug. A profile that grows with every field is fine. But a user filling in 20 fields locks over 4 GNOT, and the author should know that before a frontend invites people to do it.

## Try it in one minute

1. Open the [registry on mainnet](https://gno.land/r/g18mljgfdlfumsm8ac0dnuxkst6t0g300nlae467/costcard) and click any realm.
2. Open [PR #1](https://github.com/cyberhooman/costcard/pull/1) and read the bot comment, then the files changed.
3. Look at the [Action run](https://github.com/cyberhooman/costcard/actions/runs/47518719099). It took 74 seconds, including fetching gno and building.

To use it on your own realm, add a `costcard.toml` next to your gnomod.toml and this workflow:

```yaml
name: costcard
on: pull_request
permissions:
  contents: read
  pull-requests: write
  issues: write
jobs:
  cost:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
        with:
          fetch-depth: 0
      - uses: cyberhooman/costcard@main
        with:
          realm: path/to/your/realm
```

Or run it locally:

```
go install github.com/cyberhooman/costcard@latest
costcard run -json head.json path/to/realm
costcard diff base.json head.json
costcard rows head.json     # the rows argument for Publish
```

![The Action run on GitHub](docs/shots/action-run.png)

## How Gno is used

- The gno.land integration node and gnoclient run every measured call. This is the core of the tool, not a side part.
- The VM's own gas meter and its storage deposit events are the numbers. Nothing is guessed from the source.
- The registry is a realm on Gno.land mainnet (and on Onyx before that), built on avl.Tree, with Render for gnoweb and Lookup for vm/qeval.
- The Action pins a gno commit, so a PR is always measured against the same VM.

## What went wrong and what I fixed

- I started out sure that avl.Tree would be flat and the slice would climb. At 30 calls it is the other way round. I changed the page to show what I measured and dropped the claim.
- On Windows, gno test only resolved imports when the package sat inside the gno examples folder. I test the realm there and copy it back.
- Onyx parks a new package until it is enabled, a few blocks later. My first calls failed with "unexpected node with location". Waiting fixed it. Mainnet does the same but slower: deployed 15 Dec at block 2,299,770, enabled by the approvers about an hour later.
- boards2 was going to be one of the five realms, but CreateBoard needs the owner role, so I swapped in wugnot.
- "Gas doubles after" is a straight line from the calls measured. The card says that under the table.

## What I cut

A web dashboard, history charts, other chains and an AI layer. The job is one number per function, on the PR, before merge.

## Tests

`go test ./...` runs 4 tests, including one that starts a node, runs two realms twice and checks that the gas is identical. The registry realm has 3 gno tests.

## License

MIT
