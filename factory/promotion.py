"""Promotion gate: the rule that decides whether a change may move forward.

A change is promoted only when all of these hold:
- the compute check passed (a credential-free Boat re-ran the check and got the expected output),
- a proof is present (a record of the commands that ran),
- a human said OK,
- the test result is a real pass: it exists, is not empty, reports passed, and has exit code 0.

Anything else is rejected, and the decision lists every reason.
"""
from __future__ import annotations


def classify_test_result(test_result: object) -> str:
    """Return one of: pass, fail, empty, forged.

    empty: nothing was recorded (None, {}, blank text, or no pass/fail field).
    forged: the record claims a pass but does not back it up, for example
            tests_passed=True with a nonzero or missing exit code, or a pass
            with no output.
    """
    if test_result is None:
        return "empty"
    if isinstance(test_result, str):
        return "empty" if not test_result.strip() else "forged"
    if not isinstance(test_result, dict):
        return "forged"
    if not test_result:
        return "empty"
    passed = test_result.get("tests_passed")
    if passed is None:
        return "empty"
    if passed is not True:
        return "fail"
    exit_code = test_result.get("exit_code")
    if exit_code is None or exit_code != 0:
        return "forged"
    output = test_result.get("output")
    if not isinstance(output, str) or not output.strip():
        return "forged"
    return "pass"


def decide_promotion(
    *,
    compute_ok: object,
    proof_present: object,
    human_ok: object,
    test_result: object,
) -> dict:
    """Decide promotion. Only the boolean True counts as OK for each gate."""
    reasons: list[str] = []
    if compute_ok is not True:
        reasons.append("failed compute check")
    if proof_present is not True:
        reasons.append("missing proof")
    if human_ok is not True:
        reasons.append("missing human OK")
    status = classify_test_result(test_result)
    if status == "empty":
        reasons.append("empty test result")
    elif status == "forged":
        reasons.append("forged test result")
    elif status == "fail":
        reasons.append("failed test result")
    return {"allowed": not reasons, "reasons": reasons, "test_result": status}
