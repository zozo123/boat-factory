# Boatfactory Roadmap

Boat factory is your low-maintenance, affordable BFF.

## Shipped in v7.0.0: one front door

v7.0.0 keeps only what was proven live and covered by tests (see [docs/CONVICTION.md](docs/CONVICTION.md)):

- `boatfactory run "<task>" --workspace .`: 1 writer Boat + 1 separate check Boat, then at most 1 retry from the clean base commit with a handoff note.
- Check-file protection through git in a scratch tree.
- Two distinct final checker Boats with `noEnv=true` (no secrets); a checker that ran 0 tests fails.
- A receipt, and `promote` / `apply` that accept only `kind=run` receipts and need a person's `--human-ok`.
- Boat cleanup confirmed through the Boat API, `--detach`, `ps`, `logs`, `stop`, and `gc`.

Removed: the multi-phase `yolo` search and the overlapping `loop`, `spawn`, `fanout`, `fleet`, `store`, `relay`, `fractal`, `blind`, `queue`, and `factory` commands.

## Next

- Measure the single retry on real tasks that genuinely fail on the first try.
- Record per-test counts from checker output in the receipt.
