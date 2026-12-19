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
| M1 | Money type and fair splitting | In progress |
| M2 | Ledger core | Planned |
| M3 | Settle-up | Planned |
| M4 | HTTP API | Planned |
| M5 | Postgres | Planned |
| M6 | Currencies and exchange rates | Planned |
| M7 | Map data | Planned |
| M8 | Reports | Planned |
| M9 | Operations and deployment | Planned |

## Getting started

Requires Go 1.27 or later.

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
cmd/gat-api/   entry point for the API server
internal/      application code, private to this module
```

## Design decisions

Each significant decision is recorded here with the alternative considered and the reason for the choice. Added as the project grows.

## Licence

MIT. See [LICENSE](LICENSE).
