# Boat factory rules

Read this file before changing the repository.

## Engine

- CrystalFab is the default factory engine. The pin is in `engine.lock.json`.
- Do not invent a second lifecycle. CrystalFab owns intent, spec, plan, build, review, and deliver.
- A human approves real gates and decides whether to merge.

## Setup

- Go 1.22 or newer is the only requirement. The product path has no Python.
- `blood crystalfab install` clones the pinned CrystalFab commit into `.cache/crystalfab`.

## Tests

- `go test ./...`
- `CGO_ENABLED=0 go build -o bin/blood ./cmd/blood && ./bin/blood demo && ./bin/blood stress`

## Pull requests

- Do not change the 20 upstream repositories or CrystalFab.
- Record licenses and commit pins when a source changes.
- Do not commit API keys or built binaries (`bin/` is ignored; releases hold the binaries).
