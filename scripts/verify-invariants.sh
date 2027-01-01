#!/bin/sh
set -eu

BIN="${1:-}"
ROOT="${2:-.}"

# Extract the command table directly from main.blood's public_commands()
CMDS=$(awk '/pub fn public_commands\(\)/,/^}/' "$ROOT/boatfactory/main.blood" | grep -o '"[a-z0-9_-]*"' | tr -d '"' | tr '\n' ' ')
if [ -z "$CMDS" ]; then
  echo "FAIL: could not extract public_commands() from boatfactory/main.blood" >&2
  exit 1
fi
echo "Command table from main.blood: $CMDS"

in_cmds() {
  for c in $CMDS; do
    [ "$c" = "$1" ] && return 0
  done
  return 1
}

check_doc_cmds() {
  file="$1"
  stop_pat="${2:-}"
  if [ -n "$stop_pat" ]; then
    text=$(awk -v pat="$stop_pat" '$0 ~ pat {exit} {print}' "$file")
  else
    text=$(cat "$file")
  fi
  found=$(printf '%s\n' "$text" | grep -oE 'boatfactory [a-z][a-z0-9_-]*' | awk '{print $2}' | sort -u || true)
  for cmd in $found; do
    case "$cmd" in
      is|saves|confirms|v[0-9]*) continue ;;
    esac
    if ! in_cmds "$cmd"; then
      echo "FAIL: $file references non-existent command 'boatfactory $cmd'" >&2
      exit 1
    fi
  done
}

# 1. Static policy checks: command table, CrystalFab pin, tagline, no islo
check_doc_cmds "$ROOT/README.md" "^## What was removed"
check_doc_cmds "$ROOT/skills/boatfactory/SKILL.md" "^Removed in"
check_doc_cmds "$ROOT/AGENTS.md" ""
check_doc_cmds "$ROOT/docs/ROADMAP.md" "^Removed:"

# Check release.yml smoke commands against the command table
rel_cmds=$(grep -oE '(/tmp/bf-rel|boatfactory-darwin-amd64|\$exe) [a-z][a-z0-9_-]*' "$ROOT/.github/workflows/release.yml" | awk '{print $2}' | sort -u || true)
for cmd in $rel_cmds; do
  if ! in_cmds "$cmd"; then
    echo "FAIL: release.yml references non-existent command '$cmd'" >&2
    exit 1
  fi
done

# CrystalFab pin consistency
lock_pin=$(grep '"commit"' "$ROOT/engine.lock.json" | head -1 | awk -F'"' '{print $4}')
code_pin=$(grep '"commit"' "$ROOT/boatfactory/engine.blood" | head -1 | awk -F'"' '{print $4}')
if [ -z "$lock_pin" ] || [ "$lock_pin" != "$code_pin" ]; then
  echo "FAIL: CrystalFab pin mismatch (engine.lock.json=$lock_pin vs engine.blood=$code_pin)" >&2
  exit 1
fi

# Exact tagline
TAGLINE="Boat factory is your low-maintenance, affordable BFF"
grep -Fq "$TAGLINE" "$ROOT/boatfactory/util.blood" || { echo "FAIL: tagline missing from util.blood" >&2; exit 1; }
grep -Fq "$TAGLINE" "$ROOT/README.md" || { echo "FAIL: tagline missing from README.md" >&2; exit 1; }

# No mention of islo
if git -C "$ROOT" grep -qi 'islo' -- ':!scripts/verify-invariants.sh'; then
  echo "FAIL: forbidden term found in repository" >&2
  exit 1
fi

echo "PASS: static command-table, engine-pin, tagline, and policy checks"

# 1b. "All in Blood, all CLI, all for Boat, as a boatfactory"
# - Product code in boatfactory/ must be 100% .blood (no Python, JS, TS, shell, HTML, or CSS)
bad_prod=$(git -C "$ROOT" ls-files --cached --others --exclude-standard boatfactory/ | grep -vE '\.blood$' || true)
if [ -n "$bad_prod" ]; then
  echo "FAIL: non-Blood file(s) in boatfactory/: $bad_prod" >&2
  exit 1
fi
# site/ is the public documentation website, not product code. Product files stay Blood-only.
# packaging/npm/boatfactory.js is only a distribution wrapper: it downloads, verifies and runs
# the released Blood CLI for npm users. The CLI itself remains 100% Blood.
bad_lang=$(git -C "$ROOT" ls-files --cached --others --exclude-standard | grep -E '\.(py|js|ts|tsx|jsx|html|css)$' | grep -vE '^site/' | grep -vxF packaging/npm/boatfactory.js || true)
if [ -n "$bad_lang" ]; then
  echo "FAIL: forbidden non-Blood product/UI file(s) in repo: $bad_lang" >&2
  exit 1
fi
# - CLI only: no web server / HTTP listener / UI framework in boatfactory/
if grep -rnE 'TcpListener|http\.server|HttpServer|axum|actix|express\(|flask|fastapi' "$ROOT/boatfactory/" >/dev/null 2>&1; then
  echo "FAIL: web server / UI code found in boatfactory/" >&2
  exit 1
fi
# - Boat-only sandbox backend: no docker/e2b/modal/daytona/kubectl backend code in boatfactory/
if grep -rniE 'api\.e2b\.dev|modal\.com|daytona|docker|kubectl' "$ROOT/boatfactory/" --include='*.blood' >/dev/null 2>&1; then
  echo "FAIL: non-Boat sandbox backend found in boatfactory/" >&2
  exit 1
fi
# - CrystalFab not vendored
if git -C "$ROOT" ls-files | grep -qiE '(^|/)crystalfab/'; then
  echo "FAIL: CrystalFab source appears vendored in repo" >&2
  exit 1
fi
# The CLI in boatfactory/ remains 100% Blood. The two root installers are excluded
# only because they download and verify the CLI before it is installed; they are not product code.
# scripts/bump-packages.sh is a maintainer script that updates the Homebrew and Scoop packages.
# scripts/check-site.sh checks the static documentation site. It is not product code.
bad_scripts=$(git -C "$ROOT" ls-files --cached --others --exclude-standard | grep -E '\.(sh|ps1)$' | grep -vxF -e install.sh -e install.ps1 -e scripts/verify-invariants.sh -e scripts/bump-packages.sh -e scripts/submit-winget.sh -e scripts/check-site.sh -e packaging/chocolatey/tools/chocolateyinstall.ps1 -e scripts/pack-chocolatey.ps1 -e scripts/set-windows-version.ps1 || true)
if [ -n "$bad_scripts" ]; then
  echo "FAIL: unexpected script(s): $bad_scripts" >&2
  exit 1
fi
if grep -q 'install\.ps1' "$ROOT/README.md" && [ ! -f "$ROOT/install.ps1" ]; then
  echo "FAIL: README.md mentions install.ps1 but the file does not exist" >&2
  exit 1
fi
if grep -q 'install\.sh' "$ROOT/README.md" && [ ! -f "$ROOT/install.sh" ]; then
  echo "FAIL: README.md mentions install.sh but the file does not exist" >&2
  exit 1
fi
for asset in boatfactory-darwin-arm64 boatfactory-darwin-amd64 boatfactory-windows-amd64.exe boatfactory-windows-arm64.exe boatfactory-linux-amd64 boatfactory-linux-arm64; do
  grep -Fq "$asset" "$ROOT/README.md" || { echo "FAIL: README.md install table missing $asset" >&2; exit 1; }
done
echo "PASS: all-in-Blood, CLI-only, Boat-only, CrystalFab-unvendored invariants"


# If no binary was supplied, stop after static checks
if [ -z "$BIN" ]; then
  exit 0
fi

# 2. Help output matches command table
help_cmds=$("$BIN" help | grep -oE 'boatfactory [a-z][a-z0-9_-]*' | awk '{print $2}' | sort -u || true)
for cmd in $help_cmds; do
  case "$cmd" in v[0-9]*) continue ;; esac
  if ! in_cmds "$cmd"; then
    echo "FAIL: '$BIN help' references non-existent command '$cmd'" >&2
    exit 1
  fi
done
echo "PASS: help output matches command table"

# 3. End-to-end binary invariant tests in an isolated temp workspace & ledger
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
export BOATFACTORY_HOME="$WORK/home"
REPO="$WORK/repo"
mkdir -p "$REPO/src" "$REPO/tests" "$REPO/.github/workflows"
git -C "$REPO" init -q
git -C "$REPO" config user.email "ci@boatfactory.test"
git -C "$REPO" config user.name "CI"
git -C "$REPO" config core.autocrlf false
printf 'def add(a, b):
    return a - b
' > "$REPO/src/app.py"
printf 'def test_add():
    assert True
' > "$REPO/tests/test_app.py"
printf 'name: ci
' > "$REPO/.github/workflows/ci.yml"
git -C "$REPO" add .
git -C "$REPO" commit -q -m "base"
BASE_SHA=$(git -C "$REPO" rev-parse HEAD)

RID="inv-run-1"
RDIR="$BOATFACTORY_HOME/runs/$RID"
mkdir -p "$RDIR"
PATCH="$RDIR/patch.diff"
cat > "$PATCH" <<'EOF'
diff --git a/src/app.py b/src/app.py
--- a/src/app.py
+++ b/src/app.py
@@ -1,2 +1,2 @@
 def add(a, b):
-    return a - b
+    return a + b
EOF

if command -v sha256sum >/dev/null 2>&1; then
  PSHA=$(sha256sum "$PATCH" | awk '{print $1}')
else
  PSHA=$(shasum -a 256 "$PATCH" | awk '{print $1}')
fi

cat > "$RDIR/meta.json" <<EOF
{"run_id":"$RID","status":"held","workspace":"$REPO","base_sha":"$BASE_SHA","patch_path":"$PATCH","patch_sha256":"$PSHA","boats_created":["w1","c1","c2"],"boats_stopped":["w1","c1","c2"]}
EOF

GOOD_REC="$RDIR/receipt.json"
cat > "$GOOD_REC" <<EOF
{
  "kind": "run",
  "run_id": "$RID",
  "dry": false,
  "workspace": "$REPO",
  "base_sha": "$BASE_SHA",
  "verify_cmd": "python3 -m unittest discover",
  "decision": "held",
  "patch_path": "$PATCH",
  "patch_sha256": "$PSHA",
  "writer_boat": "w1",
  "checker_boat": "c1",
  "second_checker_boat": "c2",
  "checker_exit_code": 0,
  "second_checker_exit_code": 0,
  "compute_ok": true,
  "second_check_ok": true,
  "distinct_checkers": true,
  "no_credentials": true,
  "sec_ok": true,
  "gate_leak_clean": true,
  "boats_created": ["w1", "c1", "c2"],
  "boats_stopped": ["w1", "c1", "c2"],
  "evidence_summary": "# Evidence",
  "error": ""
}
EOF

expect_fail() {
  label="$1"; shift
  if "$@" >/dev/null 2>&1; then
    echo "FAIL: expected failure for: $label" >&2
    exit 1
  fi
}

# 3a. Forged, legacy, and missing-field receipts refused by promote and apply
printf '{"compute_ok":true,"sec_ok":true,"boats_created":["w1","c1"],"boats_stopped":["w1","c1"]}
' > "$WORK/nokind.json"
printf '{"kind":"fleet","compute_ok":true,"sec_ok":true,"boats_created":3,"boats_stopped":3}
' > "$WORK/fleet.json"
printf '{"kind":"store","compute_ok":true,"sec_ok":true,"boats_created":2,"boats_stopped":2}
' > "$WORK/store.json"
printf '{"all_ok":true,"boats_created":6,"boats_stopped":6}
' > "$WORK/grid.json"
sed 's/"kind": "run"/"kind": "yolo"/' "$GOOD_REC" > "$WORK/yolo.json"
grep -v '"second_check_ok"' "$GOOD_REC" > "$WORK/missing_second.json"
sed 's/"checker_boat": "c1"/"checker_boat": "w1"/' "$GOOD_REC" > "$WORK/writer_as_checker.json"
sed 's/"second_checker_boat": "c2"/"second_checker_boat": "c1"/' "$GOOD_REC" > "$WORK/same_checker.json"
sed 's/"no_credentials": true/"no_credentials": false/' "$GOOD_REC" > "$WORK/with_creds.json"

for f in nokind fleet store grid yolo missing_second writer_as_checker same_checker with_creds; do
  expect_fail "promote $f" "$BIN" promote --receipt "$WORK/$f.json" --human-ok
  expect_fail "apply $f" "$BIN" apply "$WORK/$f.json" --human-ok
done
expect_fail "promote flag-only without --receipt" "$BIN" promote --compute-ok --proof-present --human-ok
echo "PASS: forged, legacy, missing-field, writer-as-checker, non-distinct, and noEnv=false receipts refused"

# 3b. promote and apply never run without --human-ok
expect_fail "promote without --human-ok" "$BIN" promote --receipt "$GOOD_REC"
expect_fail "apply without --human-ok" "$BIN" apply "$GOOD_REC"
grep -q 'return a - b' "$REPO/src/app.py" || { echo "FAIL: repo mutated without --human-ok" >&2; exit 1; }
echo "PASS: promote and apply held without --human-ok"

# 3c. Tampered patch refused by promote and apply
printf '
# tampered
' >> "$PATCH"
expect_fail "promote tampered patch" "$BIN" promote --receipt "$GOOD_REC" --human-ok
expect_fail "apply tampered patch" "$BIN" apply "$GOOD_REC" --human-ok
grep -q 'return a - b' "$REPO/src/app.py" || { echo "FAIL: tampered patch mutated repo" >&2; exit 1; }
echo "PASS: tampered patch refused"

# 3d. Protected file edits (tests, CI workflow, rename into tests, C-quoted path) refused by apply
make_bad_patch() {
  name="$1"
  pfile="$WORK/$name.diff"
  cat > "$pfile"
  if command -v sha256sum >/dev/null 2>&1; then
    sha=$(sha256sum "$pfile" | awk '{print $1}')
  else
    sha=$(shasum -a 256 "$pfile" | awk '{print $1}')
  fi
  rid="bad-$name"
  mkdir -p "$BOATFACTORY_HOME/runs/$rid"
  cat > "$BOATFACTORY_HOME/runs/$rid/meta.json" <<EOF
{"run_id":"$rid","status":"held","workspace":"$REPO","base_sha":"$BASE_SHA","patch_path":"$pfile","patch_sha256":"$sha","boats_created":["w1","c1","c2"],"boats_stopped":["w1","c1","c2"]}
EOF
  sed -e "s|$RID|$rid|g" -e "s|$PATCH|$pfile|g" -e "s|$PSHA|$sha|g" "$GOOD_REC" > "$WORK/$name.receipt.json"
  expect_fail "apply protected $name" "$BIN" apply "$WORK/$name.receipt.json" --human-ok
}

make_bad_patch edit_test <<'EOF'
diff --git a/tests/test_app.py b/tests/test_app.py
--- a/tests/test_app.py
+++ b/tests/test_app.py
@@ -1,2 +1,2 @@
 def test_add():
-    assert True
+    assert 1 == 1
EOF

make_bad_patch edit_ci <<'EOF'
diff --git a/.github/workflows/ci.yml b/.github/workflows/ci.yml
--- a/.github/workflows/ci.yml
+++ b/.github/workflows/ci.yml
@@ -1 +1 @@
-name: ci
+name: hacked
EOF

make_bad_patch rename_to_test <<'EOF'
diff --git a/src/app.py b/tests/sneaky.py
similarity index 100%
rename from src/app.py
rename to tests/sneaky.py
EOF

make_bad_patch cquoted_test <<'EOF'
diff --git "a/tests/test_app.py" "b/tests/test_app.py"
--- "a/tests/test_app.py"
+++ "b/tests/test_app.py"
@@ -1,2 +1,2 @@
 def test_add():
-    assert True
+    assert 1 == 1
EOF
echo "PASS: edits to tests, CI, renames into tests, and C-quoted test paths refused end to end"

# 3e. Restore good patch -> promote --human-ok and apply --human-ok succeed without committing
cat > "$PATCH" <<'EOF'
diff --git a/src/app.py b/src/app.py
--- a/src/app.py
+++ b/src/app.py
@@ -1,2 +1,2 @@
 def add(a, b):
-    return a - b
+    return a + b
EOF
"$BIN" promote --receipt "$GOOD_REC" --human-ok | grep -q '"decision":"promoted"'
"$BIN" apply "$GOOD_REC" --human-ok >/dev/null
grep -q 'return a + b' "$REPO/src/app.py" || { echo "FAIL: valid patch not applied" >&2; exit 1; }
[ "$(git -C "$REPO" rev-parse HEAD)" = "$BASE_SHA" ] || { echo "FAIL: apply moved HEAD" >&2; exit 1; }
echo "PASS: valid kind=run receipt promoted and applied cleanly without committing"


# 3f. Multi-task run: 2 positional tasks produce 2 independent run dirs and a summary table
MT_OUT=$("$BIN" run "fix task A" "fix task B" --workspace "$REPO" --verify-cmd "git status --short" --dry || true)
printf '%s\n' "$MT_OUT" | grep -q "Multi-Task Summary" || { echo "FAIL: multi-task summary missing" >&2; exit 1; }
printf '%s\n' "$MT_OUT" | grep -q "fix task A" || { echo "FAIL: task A missing from summary" >&2; exit 1; }
printf '%s\n' "$MT_OUT" | grep -q "fix task B" || { echo "FAIL: task B missing from summary" >&2; exit 1; }
MT_RUNS=$(ls -d "$BOATFACTORY_HOME"/runs/run-t* 2>/dev/null | wc -l | tr -d ' ')
[ "$MT_RUNS" -ge 2 ] || { echo "FAIL: expected >=2 independent run dirs, got $MT_RUNS" >&2; exit 1; }
echo "PASS: multi-task run produces 2 independent runs and summary table"
# 3g. Every "boatfactory ..." command line in README.md, SKILL.md, and help must be accepted by the binary
# (usage errors exit 2). Placeholders are filled with the fixture run; run commands use --dry.
DOC_FAIL=0
grep -hoE '^[[:space:]]*(boatfactory|\./boatfactory) [^#]*' "$ROOT/README.md" "$ROOT/skills/boatfactory/SKILL.md" "$ROOT/AGENTS.md" \
  | sed -E 's/^[[:space:]]*(\.\/)?//' | sed -E 's/[[:space:]]+(—|#).*$//' > "$WORK/doc-cmds.txt"
"$BIN" help | grep -oE '^[[:space:]]+boatfactory [a-z].*' | sed -E 's/^[[:space:]]+//' | sed -E 's/[[:space:]]{2,}[A-Z].*$//' >> "$WORK/doc-cmds.txt"
case "$BIN" in
  /*) DOC_BIN="$BIN" ;;
  *) DOC_BIN="$(pwd)/$BIN" ;;
esac
printf 'fix task A\nfix task B\n' > "$REPO/tasks.txt"
DOC_N=0
while IFS= read -r line; do
  line=$(printf '%s' "$line" | sed -e "s|<run-id receipt.json>|$RID|g" -e "s|<run-id>|$RID|g" -e "s|<receipt.json>|$GOOD_REC|g" -e "s|<id>|$RID|g" -e "s|<dir>|$REPO|g" -e 's|<[^>]*>|x|g' -e 's/\[[^]]*\]//g' -e 's/\.\.\.//g')
  case "$line" in
    "boatfactory run "*) case "$line" in *--dry*) ;; *) line="$line --dry" ;; esac ;;
    "boatfactory engine install"*|"boatfactory crystalfab install"*) continue ;;
    "boatfactory logs"*"-f"*) continue ;;
  esac
  DOC_N=$((DOC_N + 1))
  set +e
  OUT=$(cd "$REPO" && sh -c 'doc_bin=$1; eval "set -- $2"; exec "$doc_bin" "$@"' doc "$DOC_BIN" "${line#boatfactory }" 2>&1)
  RC=$?
  set -e
  if [ "$RC" -eq 2 ] || [ "$RC" -eq 127 ] || [ "$RC" -eq 126 ]; then
    echo "FAIL: documented command rejected by binary or not found (exit $RC): $line" >&2
    printf '%s\n' "$OUT" | head -3 >&2
    DOC_FAIL=1
  fi
done < "$WORK/doc-cmds.txt"
[ "$DOC_FAIL" -eq 0 ] || exit 1
[ "$DOC_N" -ge 10 ] || { echo "FAIL: only $DOC_N documented commands checked" >&2; exit 1; }
echo "PASS: $DOC_N documented command lines from README, SKILL.md, AGENTS.md, and help accepted by the binary"

# 3h. promote and apply by run id use the same verification as --receipt
"$BIN" promote "$RID" --human-ok | grep -q '"decision":"promoted"' || { echo "FAIL: promote <run-id> --human-ok did not promote a valid receipt" >&2; exit 1; }
expect_fail "promote unknown run id" "$BIN" promote no-such-run --human-ok
echo "PASS: promote <run-id> resolves to the run receipt with the same verification"

# 3i. multi-task run refuses --detach clearly
set +e
MTD=$("$BIN" run "fix task A" "fix task B" --workspace "$REPO" --verify-cmd "git status --short" --detach 2>&1)
RC=$?
set -e
[ "$RC" -eq 2 ] && printf '%s\n' "$MTD" | grep -q -- "--detach is not supported with multiple tasks" || { echo "FAIL: multi-task --detach not refused clearly" >&2; exit 1; }
echo "PASS: multi-task --detach refused with a clear message"

# 3j. Every public command rejects unknown flags with exit 2 (including promote --broken-flag <id>)
for cmd in $CMDS; do
  set +e
  "$BIN" "$cmd" --no-such-flag >/dev/null 2>&1
  RC=$?
  set -e
  [ "$RC" -eq 2 ] || { echo "FAIL: '$BIN $cmd --no-such-flag' exited $RC (expected 2)" >&2; exit 1; }
done
set +e
"$BIN" promote --broken-flag "$RID" >/dev/null 2>&1
RC=$?
set -e
[ "$RC" -eq 2 ] || { echo "FAIL: 'promote --broken-flag <id>' exited $RC (expected 2)" >&2; exit 1; }
echo "PASS: every public command rejects unknown flags with exit 2"
