# OpenAI Repository Insights for the Boat Factory

Short, plain-words ideas drawn from the 10 pinned OpenAI repositories in `sources.lock.json`.
Only ideas that make the Boat factory simpler, safer, and easier to run are kept here.

## 1. Rules (read before running)
- **openai/openai-cookbook** (`ce19386f1233`): Keep short, reusable goal and repair-loop recipes next to the code so agents follow fixed patterns instead of improvising.
- **openai/plugins** (`e9ae26d8afef`): Package each tool capability with a small manifest and local skills or hooks so rules and tools stay scoped and discoverable.

## 2. Split (one task, one isolated workspace)
- **openai/symphony** (`be10a1b79df7`): Turn each work item into its own isolated autonomous run that returns proof of work (CI, review, checks) so people manage work instead of babysitting agents.
- **openai/openai-agents-python** (`46167fb392dd`): Pair agents with explicit instructions, guardrails, handoffs, and isolated sandbox workspaces for multi-step runs.
- **openai/openai-agents-js** (`66f7599b8481`): Keep the same lightweight agent, guardrail, handoff, and sandbox-workspace contract across languages.

## 3. Build (propose small patches in a reproducible box)
- **openai/codex** (`1c48bf80c587`): Use a single CLI coding agent (`codex exec`) to propose small, verifiable patches from a clear task spec.
- **openai/codex-universal** (`47f4f0eb5337`): Run builds and tests inside a pinned, reproducible base environment so candidate checks match across machines.

## 4. Review (verify real behavior and scan before human review)
- **openai/codex-security** (`5535211f92ac`): Run an automated security scan and emit a clear report before human review, keeping credentials out of shared logs.
- **openai/openai-cua-sample-app** (`6dd34b40acc1`): Close the loop with an inspect-act-check cycle in a persistent runtime so the agent verifies real output instead of guessing.

## 5. Ship (least-privilege gate, human merges)
- **openai/codex-action** (`72a8252ca7bc`): Gate pull-request review in CI with least-privilege credentials and no raw secrets exposed to untrusted steps.

## What the `boatfactory` CLI implements directly
- **Stage contract (`rules -> split -> build -> review -> ship`):** Shown in `boatfactory` and mapped to CrystalFab (default engine) without adding a second scheduler.
- **Pre-run rules & security check (`boatfactory check`):** Verifies the pinned CrystalFab commit, all 20 pinned sources, and scans for accidental secret leaks before a run.
- **Closed-loop search & verification (`boatfactory anneal`):** Runs candidate pieces against isolated compute checks (local or live `noEnv=true` Boat VM) and holds every passing result at the human promotion gate.
- **Least-privilege separation:** Compute-only Boats run with `noEnv=true` (zero model credentials); inference stays on separate `compute+inference` Boats.
