# Boat factory rules

Read this file before changing the repository.

## Engine

- CrystalFab is the default factory engine. The pin is in `engine.lock.json`.
- Do not invent a second lifecycle. CrystalFab owns intent, spec, plan, build, review, and deliver.
- A human approves real gates and decides whether to merge.

## Setup

- The CLI `boatfactory` is written in the Blood language (https://blood-lang.org/). Sources are in `boatfactory/`.
- Install Blood and Clang 16+. Then `cd boatfactory && blood build --release -o boatfactory`.
- The product path has no Python on your machine.

## Tests

- `cd boatfactory && blood test`
- `./boatfactory/boatfactory factory`

## Pull requests

- Do not change the 20 upstream repositories or CrystalFab.
- Record licenses and commit pins when a source changes.
- Do not commit API keys or built binaries (releases hold the binaries).
