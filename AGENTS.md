# Boat factory rules

Read this file before changing the repository.

## Engine

- CrystalFab is the default factory engine. The pin is in `engine.lock.json`.
- Do not invent a second lifecycle. CrystalFab owns intent, spec, plan, build, review, and deliver.
- A human approves real gates and decides whether to merge.

## Setup

- Python 3.12 and `uv` are required.
- `python -m factory engine` clones the pinned CrystalFab commit into `.cache/crystalfab`.

## Tests

- `python -m unittest discover -s tests -v`
- `python -m factory demo`

## Pull requests

- Keep this repository private.
- Do not change the 20 upstream repositories or CrystalFab.
- Record licenses and commit pins when a source changes.
- Do not commit API keys.
