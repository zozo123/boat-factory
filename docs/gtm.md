# Boat factory — Go-To-Market (GTM) Plan

**GTM** (go-to-market) is the plan for reaching the first wave of real users.
**Tagline:** Boat factory is your low-maintenance, affordable BFF.

## 1. Ideal Customer Profile (ICP)

**ICP** (ideal customer profile) defines the specific engineers who feel this problem today:

1. **Platform and infrastructure engineers** running AI coding agents (Codex, Claude Code) across many repos who need clean isolation and verifiable test runs before code touches main.
2. **Solo builders and staff/principal engineers** using coding agents daily who are tired of agents claiming tests pass on dirty laptops, skipping tests, or editing test files to make checks go green.
3. **Teams with flaky or slow CI (continuous integration)** who want parallel, disposable Linux VMs (virtual machines) to verify agent patches before opening pull requests.

## 2. Core Message

**Agents shouldn't grade their own homework.**

One Boat (a temporary Linux VM on [boat.dev](https://boat.dev)) writes the patch. Two separate, fresh Boats without agent credentials apply that patch to a clean copy of your repo and run your test command. A human reviews and approves the exact verified version (`--human-ok`). VM compute costs pennies per run.

## 3. Top Objections & Honest Answers

| Objection | Answer |
| --- | --- |
| **Why not just CI?** | CI runs after you push and often shares caches or waits in slow queues. Boat factory checks patches *before* they touch a branch, blocks edits to tests/CI by default, and runs independent parallel grids from your terminal. |
| **Why not run the agent locally?** | Local runs share your laptop's dirty state, secrets, and environment. An agent can accidentally rely on untracked files or pass tests that fail on a clean machine. Fresh Boats have zero agent credentials and start from a clean commit. |
| **What does it cost?** | Small Boats cost $0.018/hr (billed per second). Our 6-task parallel grid run cost ~$0.0013 in VM compute; a single demo run (4 Boats, 39 Boat-seconds) cost $0.000195. Your model provider (OpenAI, Anthropic, etc.) bills separately. Use `--dry` and `--wallet-floor` before spending anything. |
| **Aren't I locked into boat.dev?** | Boat factory targets boat.dev for fast, disposable Linux VMs with per-second billing and clean API cleanup. Your code, git commits, test commands, and receipts stay standard Git and plain JSON on your machine—nothing proprietary touches your repo. |
| **Is it secure?** | Checker Boats run with `noEnv: true` (no API keys or agent credentials). Patches are checked for path traversal and protected-path edits (tests/CI), and `promote`/`apply` verify SHA-256 hashes and never auto-commit or push. |

## 4. Channels (Ranked by Expected Reach for a Solo Dev Tool)

1. **Show HN (Hacker News)** — Highest signal-to-noise for CLI tools, build-system ideas (Bazel/Spark/TAP), and honest benchmark numbers.
2. **X (@YossiEliaz)** — Direct reach to AI-agent builders and infra engineers; demo GIF + real numbers perform best without hype.
3. **Reddit (`r/LocalLLaMA`, `r/ChatGPTCoding`, `r/programming`)** — Strong developer reach *if* each sub's self-promotion rule is respected (technical write-up / benchmark focus, mod approval or weekly thread where required).
4. **Newsletters (Console.dev, TLDR, Changelog News)** — High-intent developer clicks; Console.dev and Changelog News explicitly welcome solo open-source tools.
5. **Awesome Lists** — Steady long-tail discovery (PRs already open on `awesome-agent-sandboxes` and `awesome-harness-engineering`).
6. **dev.to / Hashnode** — Good SEO (search engine optimization) and secondary distribution via cross-posting the launch blog post with a canonical URL.
7. **Product Hunt** — Moderate reach for CLIs, useful as a credibility badge and secondary spike.
8. **LinkedIn** — Reaches engineering managers and platform leads who care about governance, audit receipts, and cost control.
9. **Discords (AI coding, Blood, DevOps/Platform communities)** — High-feedback early adopters; share only in designated showcase channels.
10. **lobste.rs** — High-quality systems audience, but invite-only (submit only if invited or shared organically by a member).

## 5. Launch Sequencing

- **Day 0 (Launch Day):**
  - Verify `v12.5.0` installs (Homebrew, npm, Docker, GitHub Action, curl/irm) and live site + `/blog/launch/`.
  - Upload the 1280×640 social preview card in GitHub repo settings and submit the sitemap in Google Search Console.
  - Publish Show HN (morning ET, Tue–Thu) and post the X launch thread with the real demo GIF.
  - Stay online 4–6 hours to answer every technical question plainly.
- **Days 1–7 (Follow-Through):**
  - Cross-post the launch blog post to dev.to/Hashnode (canonical URL pointing to `zozo123.github.io/boat-factory/blog/launch/`).
  - Submit to Console.dev, Changelog News, and TLDR.
  - Post tailored benchmark/lesson write-ups on Reddit (following each subreddit's rules) and LinkedIn.
  - Follow up on pending package-manager PRs (winget, aqua, nixpkgs) and awesome-list PRs.
  - Turn real user feedback and bug reports into a crisp `v12.5.1` patch release.
- **Day 30 (Compounding):**
  - Publish a second technical post with real community usage and a multi-repo grid benchmark.
  - Add community-requested harnesses or verification recipes only if they preserve the single-CLI KISS design.
  - Review channel metrics and double down on whichever channel drove actual installs, not just impressions.

## 6. Metrics

Track real adoption, not vanity impressions:

- **GitHub:** stars, clones, issues/PRs opened, and `setup-boatfactory` Action usage.
- **Installs:** npm weekly downloads (`boatfactory`), Homebrew tap installs (`zozo123/tap/boatfactory`), GHCR container pulls (`ghcr.io/zozo123/boatfactory`), and GitHub release binary downloads.
- **Site & Funnel:** visits to `zozo123.github.io/boat-factory/` and `/blog/launch/`, and click-through to install commands.
