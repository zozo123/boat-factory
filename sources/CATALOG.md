# Source catalog

These 20 public repositories come from the X post by @0xMovez.
This factory pins each one by commit and records its license.
Histories are not copied into this repository.

CrystalFab (`zozo123/crystalfab` at `ce48e61502e5e88cb57483df5eacae41c02d31fb`) is the default engine.
The 20 repos map onto CrystalFab stages as follows.

| Stage | CrystalFab step | Sources |
| --- | --- | --- |
| Rules | Read before any agent work | 01 AGENTS.md, 02 harness-engineering, 03 openai-cookbook, 04 plugins, 05 agent-scripts |
| Split | Intent, spec, plan, one workspace per ticket | 06 Symphony, 07 Agents SDK Python, 08 Agents SDK JS, 09 acpx |
| Build | `build_and_test` | 10 Codex, 11 codex-universal, 13 MCPorter |
| Isolated test | Compute in a separate sandbox | 12 Crabbox, and CrystalFab's Boat adapter |
| Review | `review` plus bounded repair | 14 Skills, 15 Codex Security, 16 computer-use sample, 17 Oracle |
| Ship | `deliver` writes a PR; a human merges | 18 codex-action, 19 ClawSweeper, 20 CodexBar |

`openai/plugins` has no repository-level license on the pinned commit.
`openai/codex-universal` is MIT according to `LICENSES/LICENSE`, even though GitHub's license detector did not label it.

Fetch a pin with `python -m factory sources` after cloning is not required to run the demo.
To materialize one checkout: see `factory.sources.fetch_one`.
