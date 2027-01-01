# Boat factory v12.5.0 — Launch Drafts (Drafts Only — Not Posted)

All posts below are **drafts for review**. Nothing has been posted or submitted.
Demo assets: `docs/launch/demo.gif`, `docs/launch/demo.mp4`, `docs/launch/social-card-1280x640.png`.

---

## 1. X Launch Thread (@YossiEliaz)

**Post 1 (attach `docs/launch/demo.gif`):**
built boat factory because coding agents shouldn't grade their own homework.

one disposable linux vm ("boat") writes the patch. two fresh boats with zero agent credentials test it against your real test command. you approve the exact verified diff.

boat factory is your low-maintenance, affordable BFF.

**Post 2:**
the problem with running coding agents locally or in one container is quiet failure: dirty working trees, leftover caches, or an agent editing a test file to make it green.

separate fresh machines fix that. checker boats get `noEnv: true` (no api keys), apply the patch to a clean commit, and run your verify command twice independently.

**Post 3:**
real numbers, no cherry-picking:
- v12.3: 14/15 real bug-fix tasks across 7 open-source python repos, all 14 on the first try (58 boats, 1,042s). the 1 failure was a real utf-8 bug.
- v12.4 grid: 6/6 tasks in parallel in 52s vs 278s sequentially (24 boats created & deleted, ~$0.0013 vm cost).

**Post 4:**
v12.5 focuses on the first 5 minutes:
- `boatfactory init` scaffolds a tiny demo repo with a failing test
- `--dry` previews boat count and vm cost for $0
- `boatfactory doctor` checks repo, test command, and wallet floor before spending a cent
- a full live demo run (4 boats created & deleted) took 41s and $0.000195 in vm compute.

**Post 5:**
written as a single native cli in blood (no python on your machine, MIT licensed). works with codex, claude code, and more.

try it in 60 seconds:
`brew install zozo123/tap/boatfactory` or `npx boatfactory`

site & launch post: https://zozo123.github.io/boat-factory/blog/launch/
repo: https://github.com/zozo123/boat-factory

---

## 2. Show HN (Hacker News)

**Title:**
Show HN: Boat factory – CLI that verifies AI coding agent patches on separate disposable VMs

**First comment:**
Hi HN,

I built Boat factory (https://github.com/zozo123/boat-factory) because I got tired of AI coding agents telling me "all tests pass" on a dirty local checkout or subtly modifying tests to make them green.

The idea is simple: agents shouldn't grade their own homework.

When you run `boatfactory run "task" --verify-cmd "your test command"`:
1. Shift-left preflight checks your Git repo, test command syntax, and wallet floor before spending anything (`--dry` prints the Boat count and estimated VM cost for $0).
2. One disposable Linux VM ("Boat" on boat.dev) runs your chosen agent (Codex, Claude Code, etc.) to propose a patch.
3. Two fresh Boats—started with `noEnv: true` so they have zero agent credentials—apply that exact patch to a clean checkout and run your test command independently. Edits to tests or CI paths are blocked by default.
4. Both final checkers must pass before the patch is "held" with a SHA-256 verified receipt. You inspect it with `boatfactory diff <run-id>` and approve explicitly with `--human-ok`. It never auto-commits or pushes.

Measured numbers so far:
- 14/15 real bug-fix tasks across 7 open-source Python repos passed on the first try (58 Boats, 1,042s; the 1 failure was a real UTF-8 edge case).
- Parallel grid mode (`--tasks jobs.txt --parallel 6`): 6/6 tasks passed in 52s vs 278s sequentially (24 Boats created and deleted, ~$0.0013 VM cost).
- Small demo run (`boatfactory init`): 4 Boats created and deleted in 41s for $0.000195 in VM compute (model API billing is separate).

It's a single native CLI written in Blood (https://blood-lang.org/), MIT-licensed, with no Python required on your machine. Installs via Homebrew, npm (`npx boatfactory`), Scoop, Nix, Docker, or a GitHub Action.

Limits to be upfront about: it relies on boat.dev for the disposable VMs, your model provider bills separately, and tasks without a deterministic test command aren't a good fit.

Happy to answer questions on the verification model, Blood, or the benchmark.

---

## 3. Reddit Posts (Rule-Checked)

### A. r/LocalLLaMA
**Rule note:** `r/LocalLLaMA` requires >=5 Reddit karma to comment and >=5 subreddit karma to post, and allows open-source project showcases when they include real technical substance, benchmarks, and no hype/spam.

**Title:**
I built an open-source CLI that stops coding agents from grading their own homework (14/15 real OSS bugs, 6-task parallel grid in 52s)

**Body:**
When running coding agents (Codex, Claude Code, etc.) on real repos, two things kept biting me:
1. Agents passing tests because of dirty local state or cached artifacts.
2. Agents quietly weakening tests or touching CI config to make a run look green.

So I built **Boat factory** (MIT, single native binary written in Blood, no Python on your machine).

How it works:
- **Writer Boat:** one disposable Linux VM on boat.dev runs the agent and outputs a patch.
- **Two fresh Checker Boats:** started with `noEnv: true` (no API keys or agent credentials). Each applies the patch to a clean commit and runs your test command. Both must pass.
- **Human gate:** every passing run writes a SHA-256 verified receipt. You run `boatfactory diff <run-id>` and `boatfactory apply <run-id> --human-ok`. It never commits or pushes on its own.

Measured results:
- **14/15** real bug-fix tasks across 7 open-source Python repos passed on the first try (58 Boats, 1,042s).
- **Parallel grid (`--parallel 6`):** 6/6 tasks passed in 52s vs 278s sequentially (24 Boats created and deleted, ~$0.0013 VM cost).
- **First-5-min demo (`boatfactory init`):** 4 Boats created and deleted in 41s for $0.000195 VM compute.

Try with zero spend first:
`brew install zozo123/tap/boatfactory && boatfactory init && boatfactory run --workspace ./boatfactory-demo --dry "Fix add in math.sh"`

Repo: https://github.com/zozo123/boat-factory
Launch write-up: https://zozo123.github.io/boat-factory/blog/launch/

### B. r/ChatGPTCoding
**Rule note:** Per `r/ChatGPTCoding/wiki/promotion/`, a standalone finished-tool post requires mod approval first; **OR** a lesson/benchmark/workflow write-up that mentions the project is allowed as a normal post if it passes the "delete-the-link test" (stands on its own as a useful engineering lesson without the link). The draft below is written as a standalone engineering write-up; alternatively, request mod approval before posting a direct tool showcase.

**Title:**
What happened when I stopped letting coding agents grade their own tests (lessons from 15 real OSS bugs + parallel VM grids)

**Body:**
Over the last few weeks I ran a repeatable benchmark of 15 real bug-fix tasks across 7 open-source Python repos to see what actually breaks when you let coding agents run end-to-end.

Three lessons stood out:
1. **Never trust a test run inside the writer's environment.** Separating the writer VM from two fresh, credential-free checker VMs caught both flaky environment assumptions and sneaky edits to test files.
2. **Infrastructure retries matter more than extra agent prompts.** In an early run, only 4/15 tasks passed on the first try because of transient API stalls and timeouts. Adding typed failure handling (stall, limit, timeout, crash) and retrying final checkers jumped first-try passes to **14/15** (with the 1 remaining failure being a genuine UTF-8 bug).
3. **Shift-left preflight saves real money and time.** Validating git state, shell syntax of the verify command, and wallet floors *before* booting a VM eliminates wasted compute. Running 6 independent tasks in parallel across fresh VMs dropped wall time from **278s to 52s** at ~$0.0013 in VM compute.

I packaged this workflow into an open-source CLI called Boat factory (MIT, single binary, works with Codex and Claude Code): https://github.com/zozo123/boat-factory (launch write-up with full numbers: https://zozo123.github.io/boat-factory/blog/launch/).

Curious how others here separate patch generation from verification when running agents on multi-task batches.

### C. r/programming
**Rule note:** `r/programming` requires technical depth (no bare "check out my project" posts or marketing copy; link posts should point to a substantive technical blog post with architecture, measurements, and tradeoffs). Submit as a **link post** to `https://zozo123.github.io/boat-factory/blog/launch/`, not a bare repo link.

**Title (Link post to `https://zozo123.github.io/boat-factory/blog/launch/`):**
Agents shouldn't grade their own homework: verifying AI patches with two fresh disposable VMs, content-addressed check caching, and human SHA-256 receipts

**Comment (optional, plain technical context):**
Author here. This write-up covers the architecture behind Boat factory—borrowing hermetic input recording from Bazel, speculative backup writers from Spark, and strict writer/checker isolation on disposable Linux VMs—along with real benchmark numbers (14/15 OSS Python tasks, 52s vs 278s on a 6-task parallel grid) and where the approach doesn't fit. Happy to discuss tradeoffs.

---

## 4. Product Hunt

**Tagline (<=60 chars):**
Verify AI coding agent patches on separate disposable VMs

**Description:**
Boat factory is your low-maintenance, affordable BFF. Run Codex, Claude Code, or other coding agents in one disposable Linux VM ("Boat"), then automatically verify the resulting patch in two fresh, credential-free Boats using your real test command. A human reviews the exact SHA-256 verified diff before anything touches your repo.

Shipped in v12.5.0:
- Parallel grid mode (6/6 tasks in 52s vs 278s sequentially, ~$0.0013 VM cost)
- Shift-left preflight (`doctor`, `--dry` cost estimate, `--smoke`)
- `boatfactory init` 60-second demo scaffold
- Single native CLI written in Blood (MIT) — install via Homebrew, npm, Scoop, Nix, Docker, or GitHub Actions.

**First comment (Maker comment):**
Hi Product Hunt! I'm Yossi Eliaz.

I built Boat factory because AI coding agents are great at proposing patches, but terrible at grading their own work. Running tests on the same machine where the agent worked hides dirty state, leaked credentials, and accidental edits to tests.

Boat factory splits the job: one disposable Linux VM writes the patch, two fresh VMs with zero agent credentials test it independently, and you approve the exact verified diff with `--human-ok`.

You can try it with zero spend in under a minute:
`npx boatfactory init && npx boatfactory run --workspace ./boatfactory-demo --dry "Fix add in math.sh"`

Full numbers, limits, and how it works: https://zozo123.github.io/boat-factory/blog/launch/
Would love your feedback!

---

## 5. LinkedIn Post

AI coding agents are getting very good at writing patches. They are still bad at grading their own homework.

When an agent runs tests on the same laptop or container where it edited code, it can pass on dirty state, rely on local secrets, or quietly weaken a test file.

I built **Boat factory** (open source, MIT) to fix that workflow with one CLI command:
- **Write:** an agent (Codex, Claude Code, etc.) proposes a patch inside one disposable Linux VM ("Boat").
- **Verify:** two fresh Boats with zero agent credentials apply the patch to a clean commit and run your real test command independently.
- **Approve:** you inspect the SHA-256 verified receipt (`boatfactory diff`) and explicitly approve (`--human-ok`). It never auto-commits or pushes.

Real numbers from our benchmarks:
- **14/15** real bug-fix tasks across 7 open-source Python repos passed on the first try (58 Boats, 1,042s).
- **Parallel grid mode:** 6/6 tasks verified in **52s vs 278s** sequentially (~$0.0013 in VM compute).
- **Shift-left preflight:** `doctor` and `--dry` check your repo, test command, and budget floor before spending a cent.

Boat factory is your low-maintenance, affordable BFF.

Launch post (with real numbers and honest limits): https://zozo123.github.io/boat-factory/blog/launch/
GitHub: https://github.com/zozo123/boat-factory

---

## 6. dev.to / Hashnode Cross-Post Note

- **Canonical URL (REQUIRED):** `https://zozo123.github.io/boat-factory/blog/launch/`
- **Cover image:** `docs/launch/social-card-1280x640.png`
- **Tags:** `#ai`, `#devtools`, `#cli`, `#opensource`
- **Body:** Cross-post the exact text of `site/blog/launch/index.html` in Markdown, embed `docs/launch/demo.gif` right under the intro, and keep the canonical URL pointed at GitHub Pages so search engines index the primary site first.

---

## 7. Newsletter Submission Blurbs

### A. Console.dev
- **Submission URL / Contact:** `hello@console.dev` (selection criteria: https://console.dev/selection-criteria)
- **Blurb:**
  **Boat factory** (https://github.com/zozo123/boat-factory) — MIT-licensed native CLI (written in Blood) that runs AI coding agents (Codex, Claude Code) in one disposable Linux VM ("Boat") and verifies every patch independently in two fresh, credential-free VMs before a human approves with `--human-ok`. Includes parallel grid execution (6/6 tasks in 52s vs 278s sequentially, ~$0.0013 VM cost), shift-left preflight (`doctor`, `--dry`), and installs via Homebrew, npm, Scoop, Nix, and Docker.

### B. Changelog News
- **Submission URL:** https://changelog.com/news/submit
- **Blurb:**
  **Boat factory v12.5.0: Agents shouldn't grade their own homework** — A single native CLI (MIT, written in Blood) that isolates AI coding agent patch generation from verification. One disposable Linux VM writes a patch, two fresh credential-free VMs run your test suite independently, and a human approves the SHA-256 verified receipt. Benchmarked at 14/15 real OSS Python bug fixes on the first try and 6/6 parallel tasks in 52s for ~$0.0013 in VM compute. Launch write-up: https://zozo123.github.io/boat-factory/blog/launch/

### C. TLDR Newsletter
- **Submission URL / Contact:** https://tldr.tech/advertise/ (or editorial tip to `dan@tldrnewsletter.com`)
- **Blurb:**
  **Boat factory (GitHub Repo)** — Open-source CLI that runs coding agents (Codex, Claude Code) in disposable Linux VMs and requires two fresh, credential-free VMs to pass your test suite before human approval. Supports parallel grids (up to 20 VMs), `--dry` cost estimates, and installs via Homebrew, npm, or Docker. https://github.com/zozo123/boat-factory
