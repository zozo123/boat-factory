# Boat factory

This private repository is a software factory for Yossi Eliaz.
It takes in 20 public GitHub repositories from [this X post](https://x.com/0xMovez/status/2136121766472827077) and runs work through [CrystalFab](https://github.com/zozo123/crystalfab), Yossi's evidence-gated factory.

A **software factory** here means a fixed path from a work order to a reviewed change: agents may propose and test, and a person still decides whether to merge.

**CrystalFab** turns a GitHub issue into a reviewed pull request. Agents work in sandboxes. A human approves the plan, inspects the tests, and decides whether to merge. This repository pins CrystalFab at commit `ce48e61502e5e88cb57483df5eacae41c02d31fb` and uses that lifecycle as the default engine. It does not add a second scheduler.

A **Boat** is a cloud Linux virtual machine from [boat.dev](https://boat.dev). CrystalFab already has a Boat adapter (`src/swfactory/boat.py` on the pinned commit). That adapter creates a credential-free VM: compute and tests, no model login inside the VM.

## How the pieces fit

1. **Rules.** Every agent reads setup, test, and pull-request rules first. The 20 source repos are pinned in `sources.lock.json` with commit and license.
2. **Split.** CrystalFab turns one issue into intent, spec, and plan, then one workspace for the build.
3. **Build and isolated test.** CrystalFab runs the build. Tests run in a sandbox. Two Boat modes exist:
   - **Boat-only:** compute with no model inference. This is CrystalFab's Boat adapter (`--sandbox boat`).
   - **Boat with inference:** a separate Boat that can run a model through Boat's prompt API. CrystalFab's pinned adapter still refuses to put a Claude login inside a Boat cell, so inference stays on its own VM. The compute Boat still checks the result.
4. **Review.** CrystalFab reviews the diff against the plan and tests.
5. **Ship gate.** CrystalFab writes a pull request and evidence. GitHub is where the work lands. Yossi remains the person who promotes or merges.

The local demo is a scripted CrystalFab replay. It uses fixtures, not a live model. Demo approvals are replay approvals, not Yossi's.

## How to run it

You need Git, Python 3.12, and [uv](https://docs.astral.sh/uv/).

```bash
python -m unittest discover -s tests -v
python -m factory demo
python -m factory proof
```

`python -m factory demo` clones the pinned CrystalFab commit, runs `crystalfab demo`, and writes `proof/PROOF.md`.

The pinned CrystalFab demo blueprint still names `zozo123/ariflow-swfactory`, and that repository no longer contains `demo/target`. For the Boat-only demo, this factory points that blueprint at `zozo123/crystalfab` for the duration of the run, then restores it.

If `BOAT_API_KEY` is set, the same command also tries:

```bash
# inside the pinned CrystalFab checkout
uv run crystalfab demo --sandbox boat
```

and a Boat prompt for the inference mode. If the key is missing, those steps are listed under **Not executed** in the proof. This repository does not invent Boat results.

Optional: `python -m factory sources` prints the 20 pins. `python -m factory engine` only installs CrystalFab.

## What we can do with this

- Run CrystalFab on one of Yossi's own repositories: write a `factory.toml` test contract, open an issue, let CrystalFab propose a pull request, then review and merge by hand.
- Prepare an upstream pull request: pin the upstream commit, let a Boat build and test the patch, and keep the human merge.
- Re-run a failing change in a fresh Boat so the test log is independent of the machine that wrote the patch.
- Use Boat-only when the job is compile and test. Use Boat with inference when a model needs to edit code, then send the result back through the compute check.
- Watch usage before a long run. CodexBar is pinned for that; this factory does not scrape live quota numbers.
- Keep a proof with each run: pins, commands, exit codes, and the CrystalFab report path.

## What this is not

This is not a claim that the 20 upstream tools are installed or that Boat ran in this environment unless `proof/PROOF.md` says so. CrystalFab is alpha software. A green demo replay is evidence that the pinned engine ran, not that a live model wrote production code.
