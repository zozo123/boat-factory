# Stage 2 results

We compared three modes of boatfactory v6.3.0 on 7 real bugs, once per mode, with a cap of 8 Boats (sandbox virtual machines) per task. A solve is a patch that passed the visible checks and the hidden upstream tests. Plan: [PLAN.md](PLAN.md), committed as 5a58cbb. Data: [results.json](results.json).

| Mode | Solved | Wrong but passed visible check | Boats | Agent time (s) | Wall time (s) |
|---|---:|---:|---:|---:|---:|
| loop | 4/7 | 1 | 23 | 2221.6 | 2378.3 |
| yolo | 5/7 | 1 | 46 | 1811.4 | 2494.5 |
| run | 6/7 | 1 | 28 | 889.4 | 1048.7 |

Agent time and wall time are sums over the 7 tasks. Agent time was estimated differently by mode: loop used the time between its prompt log and patch extraction (recording the full 240 seconds for each timeout), while yolo and run used the time between each finished attempt's files, which includes its checker and excludes attempts stopped at a deadline. These columns are only approximate.

## Conclusion

This does **not** show that run is better than loop. Both loop losses were timeouts, and each loop attempt was limited to 4 minutes while a run writer could take most of 10 minutes. run never escalated, so every run used a single writer and the comparison says nothing about whether more agents help.

## Notes

- **Loop timeouts:** On md_links_parens and md_html_comments, all three loop attempts were still prompting the agent when the test driver forcefully killed them after 240 seconds. On the same two tasks, run finished in 366 and 131 seconds. The pilot had already seen loop attempts on both tasks exceed 360 seconds. On md_links_brackets, loop also lost its first two attempts to the 4-minute limit and solved the task on the third. Equal time per attempt could account for the entire 6 versus 4 difference, although md_html_comments varied a lot between attempts even within run's limit.
- **yolo:** The 8-Boat cap allowed only one Liquid writer, followed by one writer in each later phase, so its normal parallel form was not tested. yolo continues into later phases even after finding a passing patch. Its search deadline is 8 minutes of the 10-minute limit; four yolo runs ended at about 503–507 seconds after later attempts were cut off at that deadline. On md_html_unclosed, the Crystal attempt was cut off, the first final checker passed, and the second final checker returned exit code -1 without confirming its credential isolation. That points to a checker or infrastructure error. The receipt does not record the exact cause. The rejected patch passes both the visible and hidden tests locally.
- **bottle_headers:** Both the visible test and the task description were too weak. The task only said to handle malformed HTTP header parameters "gracefully", and the visible test checked one parameter without an equals sign. The hidden tests also required specific results for trailing semicolons and parameters with an empty name, which the task did not state.
- **Pilot (20 Boats, not scored):** One single-iteration loop ran on each of 8 local candidates. Five solved the task, bottle_headers passed only the visible check, and md_links_parens and md_html_comments were killed after 360 seconds while still prompting the agent. We kept all four performance bugs and the misleading bottle_headers task to get harder tasks, and kept two of three easy Mistune tasks for a lower-difficulty contrast, dropping mistune_ref_img to save budget. The choice was not aimed at a particular mode, but keeping the two tasks that timed out, combined with the shorter loop limit, could favour run. Pilot data are reconstructed from the remaining run records and the outcome observed at the time, because the pilot driver crashed on the first timeout before saving its summary.
- **Escalation:** No natural first-agent failure occurred in run during the scored runs, so recovery to held was not observed.
- **Limits:** One repeat per task, 7 tasks, 3 Python projects, and one model (codex/gpt-6.3-astra). Models may have seen these public fixes in training.

## Deviations from the plan

- The plan is unchanged, but its md_html_comments base commit is wrong: it lists f725dd1570, while the actual parent of the fix, used by every mode, is 479b67ede4.
- The plan said at most 3–4 scored runs would run at once. The driver allowed 6, and up to 6 ran together.
- The work was interrupted after all 21 scored runs finished and before the write-up. No scored run was repeated.

## Product bugs (not fixed)

1. **Killed loops leave Boats and an unfinished ledger entry.** Reproduction: start `boatfactory loop --max-iters 1 ...` on a slow task and force-kill the local process while the agent is working, as happened after 360 seconds in the pilot. Both pilot Boats (bx_6dv5pvrx, bx_ankg3x93) remained until deleted manually, and the local record still said `running`. The same happened in scored loop timeouts; the test driver then deleted those Boats. A forced kill cannot be handled by the process itself, so cleanup depends on another sweep or the Boat's lifetime limit.
2. **yolo discards the reason a final checker failed.** Reproduction: `yolo-1798672817-305810` rejected md_html_unclosed with only `final dual noEnv=true checkers did not both pass (c1=0, c2=-1)`. The checker had recorded a more specific error, but the receipt omitted it and no other final checker was retried.
3. **yolo can launch another phase just before its search deadline.** Reproduction: in `md_links_parens` yolo, a Fleets writer started when about 50 seconds remained before the 8-minute search deadline, and it was cut off without a result. Four of seven yolo runs cut off a later phase this way.

## All scored runs

| Task | Mode | Result | Run id | Boats | Agent s | Wall s |
|---|---|---|---|---:|---:|---:|
| md_links_brackets | loop | solved | loop-1798672629-42049 | 5 | 625.9 | 659.7 |
| md_links_brackets | yolo | solved | yolo-1798672147-566213 | 5 | 200.9 | 505.2 |
| md_links_brackets | run | solved | run-1798672147-160092 | 4 | 256.0 | 278.5 |
| md_links_parens | loop | timeout | loop-1798673815-719538 | 3 | 720.3 | 722.8 |
| md_links_parens | yolo | solved | yolo-1798673334-72590 | 5 | 429.7 | 504.9 |
| md_links_parens | run | solved | run-1798673333-781581 | 4 | 342.5 | 366.4 |
| md_html_comments | loop | timeout | loop-1798673815-699318 | 3 | 720.3 | 722.8 |
| md_html_comments | yolo | solved | yolo-1798673334-94146 | 5 | 352.7 | 502.7 |
| md_html_comments | run | solved | run-1798673333-782362 | 4 | 107.2 | 130.7 |
| md_html_unclosed | loop | solved | loop-1798672817-78687 | 3 | 83.2 | 116.8 |
| md_html_unclosed | yolo | rejected | yolo-1798672817-305810 | 7 | 422.9 | 506.9 |
| md_html_unclosed | run | solved | run-1798672816-985458 | 4 | 71.7 | 94.0 |
| bottle_headers | loop | wrong (visible pass) | loop-1798672147-331200 | 3 | 23.0 | 63.0 |
| bottle_headers | yolo | wrong (visible pass) | yolo-1798672147-536503 | 8 | 153.7 | 184.4 |
| bottle_headers | run | wrong (visible pass) | run-1798672147-154543 | 4 | 44.1 | 76.5 |
| mistune_empty_list | loop | solved | loop-1798672211-99543 | 3 | 22.8 | 44.1 |
| mistune_empty_list | yolo | solved | yolo-1798672224-894412 | 8 | 113.6 | 132.3 |
| mistune_empty_list | run | solved | run-1798672256-21310 | 4 | 30.8 | 49.3 |
| mistune_codespan | loop | solved | loop-1798672816-970622 | 3 | 26.1 | 49.1 |
| mistune_codespan | yolo | solved | yolo-1798672817-204752 | 8 | 137.9 | 158.1 |
| mistune_codespan | run | solved | run-1798672816-945859 | 4 | 37.1 | 53.3 |

For loop, the run id is the final attempt; all attempts are in results.json. Total Boats created: 117 (20 pilot, 97 scored). All 117 were confirmed deleted (HTTP 404). Wallet: $69.32 before and after.
