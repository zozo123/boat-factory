# Changelog

## v12.6.1

- If a Boat label cannot be read, cleanup still tries to delete Boats this run created. Deletion still needs `BOAT_API_KEY`. A Boat labelled `job=followups-3225` is never deleted. If the label cannot be looked up, cleanup skips only Boats this run did not create.
- The website and README are shorter: current release, swarm, best-of-N, measured results, and install. Old site URLs redirect to the home page.

## v12.6.0

- `--swarm` splits one task into independent subtasks, runs those writers on parallel Boats, merges the patches, and checks the merged result. Numbered or bulleted lines in the task are used as the split. Otherwise a planner Boat proposes 2 to 5 subtasks.
- `--best-of N` runs N writers on the same task (N from 2 to 8) and keeps the candidate whose independent check scores highest. Losing patches are not grafted together.
- Swarm and best-of-N stay flags of `boatfactory run`. A run starts at most 20 Boats and deletes only the Boats it created. Two fresh final checkers still must pass. A person still approves with `--human-ok`.

## v12.5.1

- Windows binaries now show Product name "Boat factory" and the release version in their file properties.
- Each release adds a SHA256SUMS file (same list as checksums.txt) and a GitHub build provenance attestation for every binary, so a download can be checked with gh attestation verify.
- The README and website list every install channel in one table and explain how to verify a download.
- The pending winget submission is updated to the latest release automatically.

## v12.5.0

- Run `boatfactory` for a three-step quickstart. `boatfactory init` creates a tiny Git demo with a failing shell test, ready for a zero-spend `run --dry`.
- Missing-key errors now explain where to get a key and how to set it. Terminal colors stay out of pipes and JSON.
- Use `--json` with `init`, `version`, and `promote`. Approval still requires a verified receipt and `--human-ok`.

## v12.4.0

- Measured live grid proof: 6 independent Python tasks with `--parallel 6 --size small --effort low --smoke` held 6/6 patches for human review in 52s wall time (264 Boat-seconds, 24 Boats created and 24 deleted with 404 verification, est. $0.00132 VM cost at $0.018/hr).

- Run a grid of independent coding tasks with `boatfactory run --tasks jobs.txt --parallel 8` or several quoted tasks. The default is two tasks at once. The upper limit is 20 or a smaller account limit.
- Check Git, the test command, writer tool, Boat size, and wallet before starting a Boat, a temporary Linux machine. Use `doctor --workspace .` for suggested fixes. Use `run --smoke` to try the test command locally for up to 30 seconds.
- Preview a single task or a grid with `--dry`. The plan estimates virtual machine costs and starts zero Boats. Set a minimum wallet balance with `--wallet-floor` or `BOATFACTORY_WALLET_FLOOR`.
- Follow each start, check, and confirmed deletion. The summary shows elapsed time, Boat-seconds (time added across all Boats), cost, and the next command for each task.
- CrystalFab remains the default engine. Two fresh, independent final checkers must pass. A person reviews the patch and supplies `--human-ok` to approve it.

## v12.3.0

- The recorded 15-task benchmark held 14 patches for human review, all on the first try. It used 58 Boats over 1,042 seconds. One task still failed.
- Initial checks could reuse a saved result for matching inputs. Both final checks still ran on fresh Boats.

## v12.0.0

- Classified writer failures as limits, stalls, crashes, or timeouts. Added retries on the same Boat for temporary service failures.
- Recorded elapsed time, Boat-seconds, and retries in each receipt, the saved record of a run. Added a short writer summary for review.
- Held 14 of 15 benchmark tasks for human review, up from 11 of 15 in v10.1.0.
