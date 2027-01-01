# Boat factory

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme-hero-dark.svg">
  <img src="assets/readme-hero-light.svg" alt="Boat factory: a small boat at a harbor workshop, with the product name." width="1200" height="360">
</picture>

**Boat factory is your low-maintenance, affordable BFF**

[![Release](https://img.shields.io/github/v/release/zozo123/boat-factory)](https://github.com/zozo123/boat-factory/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/zozo123/boat-factory/ci.yml?branch=main&label=CI)](https://github.com/zozo123/boat-factory/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/github/license/zozo123/boat-factory)](LICENSE)

A command-line tool that writes a code change in a temporary Linux machine, tests that change on other machines, and waits for you to approve it.

![Boat factory v12.6.1 terminal: install, version, doctor, and a swarm dry run](docs/launch/demo.gif)

## Quickstart

```sh
curl -fsSL https://raw.githubusercontent.com/zozo123/boat-factory/main/install.sh | sh
boatfactory doctor --offline
boatfactory run "Fix the parser" --workspace . --verify-cmd "npm test" --dry
```

A **Boat** is a temporary Linux virtual machine on [boat.dev](https://boat.dev). A **writer** proposes a **patch**, a set of file changes. A **checker** tests that patch on a different Boat. Two fresh final checkers must pass before the patch is **held** for a person to review.

Boat factory runs work on boat.dev sandboxes, which need a boat.dev account; boat.dev offers a 7-day free trial, then paid plans (see https://boat.dev/pricing).

## Install

| Channel | Command |
| --- | --- |
| macOS / Linux | `curl -fsSL https://raw.githubusercontent.com/zozo123/boat-factory/main/install.sh \| sh` |
| Windows PowerShell | `irm https://raw.githubusercontent.com/zozo123/boat-factory/main/install.ps1 \| iex` |
| Homebrew | `brew install zozo123/tap/boatfactory` |
| npm | `npx boatfactory` |
| GitHub release | [latest release](https://github.com/zozo123/boat-factory/releases/latest) |

Manual files: `boatfactory-darwin-arm64`, `boatfactory-darwin-amd64`, `boatfactory-windows-amd64.exe`, `boatfactory-windows-arm64.exe`, `boatfactory-linux-amd64`, `boatfactory-linux-arm64`.

More channels and download checks: [website install](https://zozo123.github.io/boat-factory/#install).

## How a run works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="site/diagrams/svg/core-loop-desktop-dark.svg">
  <img src="site/diagrams/svg/core-loop-desktop-light.svg" alt="Task, then a writer Boat, then a separate checker Boat, then two final checks, then a person approves." width="1100">
</picture>

```sh
boatfactory diff <run-id>
boatfactory promote <run-id> --human-ok
boatfactory apply <run-id> --human-ok
```

`promote` and `apply` need `--human-ok`. Applying a patch leaves the changes uncommitted.

## Features

| Feature | Flag or command |
| --- | --- |
| One task | `boatfactory run "Fix the parser" --workspace . --verify-cmd "npm test"` |
| Grid of independent tasks | `boatfactory run --tasks jobs.txt --parallel 8 --dry` |
| Swarm: split, merge, then check | `boatfactory run "Fix add, mul, and greet" --swarm --dry` |
| Best-of-N: keep the best checked patch | `boatfactory run "Fix the parser" --best-of 3 --dry` |
| Setup check | `boatfactory doctor --offline` |

A **swarm** splits one task into independent subtasks, runs those writers on parallel Boats, merges the patches, then checks the merged result. **Best-of-N** runs N writers on the same task (N from 2 to 8) and keeps the candidate whose separate check scores highest. A run starts at most 20 Boats and deletes only the Boats it created.

## Results

| Run | Result |
| --- | --- |
| v12.3.0 benchmark | 14 / 15 first-try passes, 58 Boats, 1,042 seconds |
| v12.4.0 grid | 6 / 6 tasks held in 52 seconds, versus 278 seconds one after another, about $0.0013 machine time |
| Recorded demo | 4 Boats in 41 seconds, $0.000195 machine time |

These are recorded numbers from this repository. Model charges are separate.

## Docs

- [Website](https://zozo123.github.io/boat-factory/)
- [Changelog](CHANGELOG.md)
- [Skill](skills/boatfactory/SKILL.md)
