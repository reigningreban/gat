# Gat

[![CI](https://github.com/reigningreban/gat/actions/workflows/ci.yaml/badge.svg)](https://github.com/reigningreban/gat/actions/workflows/ci.yaml)

**Group Accounts and Transfers.** An application for tracking and managing expenses as a group.

At university, my friends and I had a word for one person paying for the others. "I gat you" meant I've got this one. "You gat me next time" meant the favour comes back round. Gat turns that habit into a system: it keeps track of who covered what, across currencies and places, and works out the simplest way for everyone to settle up.

## What it does

- Records shared expenses for a group, in any currency, with where each one happened.
- Keeps an exact ledger: every amount is held in minor units (pence, cents, pesewas) and every expense is a set of postings that sums to zero.
- Works out who owes whom, and settles the group in as few transfers as possible.
- Serves the data to a web or mobile client, including spending on a map.

## Status

Early development.

| Milestone | Scope | Status |
|---|---|---|
| M0 | Project setup | Done |
| M1 | Money type and fair splitting | Done |
| M2 | Ledger core | Planned |
| M3 | Settle-up | Planned |
| M4 | HTTP API | Planned |
| M5 | Postgres | Planned |
| M6 | Currencies and exchange rates | Planned |
| M7 | Map data | Planned |
| M8 | Reports | Planned |
| M9 | Operations and deployment | Planned |

## Getting started

Requires Go 1.27.5 or later.

```bash
git clone https://github.com/reigningreban/gat.git
cd gat
make run
```

Other commands:

```bash
make test   # run the tests with the race detector
make lint   # run golangci-lint
```

## Project layout

```
cmd/gat-api/      entry point for the API server
internal/money/   money type: exact arithmetic, comparison and fair splitting
```

## Design decisions

Each significant decision is recorded here with the alternative considered and the reason for the choice. Added as the project grows.

### Amounts are whole minor units

An amount is an `int64` count of the currency's minor unit, so £10.50 is stored as 1050. The alternative was floating point, which cannot represent most decimal fractions exactly: `0.1 + 0.2` does not equal `0.3`, and small errors build up across a ledger.

### Overflow is an error

Go integers wrap around silently when they overflow, which could turn a large credit into a large debt. `Add` and `Subtract` check first and return an error. Arbitrary-precision integers (`math/big`) would remove the limit, but they allocate memory and complicate storage, and an `int64` already holds about 92 quadrillion pounds in pence.

### Currencies never mix implicitly

Adding or comparing amounts in different currencies returns an error. Converting automatically would hide which exchange rate was used and when, so conversion will be a separate, explicit step.

### Splits never lose a unit

There are two ways to split an amount, and in both the parts always add up to the original. Rounding each part separately is simpler, but the parts can then add up to more or less than the original.

- **Equal split:** each part gets the same share, rounded toward zero, and the leftover units go one each to the first parts. Splitting 100 three ways gives 34, 33 and 33.
- **Weighted split:** each part gets a share in proportion to its weight, rounded toward zero, and the leftover units go one each to the parts with the largest remainders (the largest remainder method). Splitting 10 by weights 1 and 2 gives 3 and 7. Ties go to the larger weight, then to the earlier part, so the same input always gives the same result.

### Money is tested with properties as well as examples

Example tests cover boundaries and errors. Property tests generate random amounts, currencies and weights, then check rules that must always hold, such as the parts of a split adding up to the original. Expected results come from `math/big`, so the tests do not depend on the code they check.

## Licence

MIT. See [LICENSE](LICENSE).
