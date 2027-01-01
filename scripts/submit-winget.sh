#!/bin/sh
# Submit a published release to microsoft/winget-pkgs.
# Usage: sh scripts/submit-winget.sh vX.Y.Z
# Requires komac 2.x (https://github.com/russellbanks/Komac), gh, jq, and KOMAC_TOKEN or GITHUB_TOKEN.
set -eu
tag=$1
test -n "$tag"
version=${tag#v}
base="https://github.com/zozo123/boat-factory/releases/download/$tag"
x64="$base/boatfactory-windows-amd64.exe"
arm="$base/boatfactory-windows-arm64.exe"
if [ -n "${KOMAC_TOKEN:-}" ]; then GITHUB_TOKEN=$KOMAC_TOKEN; fi
GITHUB_TOKEN=${GITHUB_TOKEN:-${GH_TOKEN:-}}
test -n "$GITHUB_TOKEN"
export GITHUB_TOKEN
export GH_TOKEN="$GITHUB_TOKEN"
user=$(gh api user --jq .login)
branch="Zozo123.Boatfactory-$version"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' 0

upstream() {
  status=$(gh api -i "repos/microsoft/winget-pkgs/contents/manifests/z/Zozo123/Boatfactory$1" 2>/dev/null | sed -n '1s/^HTTP[^ ]* *\([0-9][0-9][0-9]\).*/\1/p' || true)
  case "$status" in
    200) return 0 ;;
    404) return 1 ;;
    *) echo "Could not read WinGet manifests (HTTP $status)" >&2; exit 1 ;;
  esac
}

open_prs() {
  gh pr list --repo microsoft/winget-pkgs --author "$user" --state open --limit 100 --json title,url,headRefName |
    jq -r '.[] | select((.headRefName | startswith("Zozo123.Boatfactory")) or (.title | contains("Zozo123.Boatfactory"))) | [.headRefName,.title,.url] | @tsv'
}

find_pr() {
  prs=$(open_prs) || return 1
  echo "$prs" | awk -F "$(printf '	')" -v v="$version" -v b="$branch" '
    $1 == b { print $3; next }
    { n=split($2, a, " "); for (i=1;i<=n;i++) if (a[i] == v) { print $3; break } }
  '
}

if upstream "/$version"; then
  echo "WinGet already contains Zozo123.Boatfactory $version"
  exit 0
fi
existing=$(find_pr)
if [ -n "$existing" ]; then echo "WinGet PR already open: $existing"; exit 0; fi

if upstream ""; then initial=0; else initial=1; fi
if [ "$initial" = 1 ]; then
  pending=$(open_prs)
  if [ -n "$pending" ]; then
    # Update the pending new-package PR in place, so it offers the latest release when reviewed.
    count=$(printf '%s\n' "$pending" | wc -l)
    branch=$(printf '%s\n' "$pending" | head -1 | cut -f1)
    pr=$(printf '%s\n' "$pending" | head -1 | cut -f3)
    if [ "$count" -ne 1 ] || [ -z "$branch" ]; then
      echo "::notice::The initial WinGet submission is still awaiting review; not changing it:"
      printf '%s\n' "$pending"
      exit 0
    fi
    sh "$(dirname "$0")/bump-packages.sh" "$tag" "$tmp/out"
    fork="$user/winget-pkgs"
    gh api -X POST "repos/$fork/merge-upstream" -f branch=master >/dev/null 2>&1 || true
    head_sha=$(gh api "repos/$fork/git/ref/heads/$branch" --jq .object.sha)
    base_tree=$(gh api "repos/$fork/git/commits/$head_sha" --jq .tree.sha)
    entries=$(mktemp)
    for f in "$tmp"/out/winget/*; do
      jq -n --arg path "manifests/z/Zozo123/Boatfactory/$version/$(basename "$f")" --rawfile content "$f" '{path:$path,mode:"100644",type:"blob",content:$content}'
    done > "$entries"
    for d in $(gh api "repos/$fork/contents/manifests/z/Zozo123/Boatfactory?ref=$branch" --jq '.[].path'); do
      if [ "$d" != "manifests/z/Zozo123/Boatfactory/$version" ]; then
        for f in $(gh api "repos/$fork/contents/$d?ref=$branch" --jq '.[].path'); do
          jq -n --arg path "$f" '{path:$path,mode:"100644",type:"blob",sha:null}'
        done >> "$entries"
      fi
    done
    newtree=$(jq -s --arg base "$base_tree" '{base_tree:$base,tree:.}' "$entries" | gh api -X POST "repos/$fork/git/trees" --input - --jq .sha)
    if [ "$newtree" = "$base_tree" ]; then echo "WinGet PR already offers $version: $pr"; exit 0; fi
    commit=$(jq -n --arg message "Zozo123.Boatfactory $version" --arg tree "$newtree" --arg parent "$head_sha" '{message:$message,tree:$tree,parents:[$parent]}' | gh api -X POST "repos/$fork/git/commits" --input - --jq .sha)
    gh api -X PATCH "repos/$fork/git/refs/heads/$branch" -f sha="$commit" -F force=false >/dev/null
    gh pr edit "$pr" --repo microsoft/winget-pkgs --title "New package: Zozo123.Boatfactory version $version" >/dev/null || true
    echo "Updated pending WinGet PR to $version: $pr"
    exit 0
  fi
fi

sh "$(dirname "$0")/bump-packages.sh" "$tag" "$tmp/out"

if [ "$initial" = 0 ]; then
  set -- update Zozo123.Boatfactory --version "$version" --urls "$x64" "$arm" --submit
else
  set -- new Zozo123.Boatfactory --version "$version" --urls "$x64" "$arm" --package-name Boatfactory --short-description "Fix coding tasks in disposable Boat sandboxes." --publisher zozo123 --publisher-url https://github.com/zozo123 --package-url https://github.com/zozo123/boat-factory --license MIT --moniker boatfactory --submit
fi

# Some komac versions require a terminal even with --submit.
if command -v script >/dev/null 2>&1 && [ "$(uname -s)" = Linux ]; then
  { echo '#!/bin/sh'; printf 'exec komac'; for arg do
      printf " '%s'" "$arg"
    done; echo; } > "$tmp/run-komac"
  timeout 180 script -qefc "sh $tmp/run-komac" /dev/null </dev/null || echo "komac did not complete; checking for a pull request."
else
  komac "$@" </dev/null || echo "komac did not complete; checking for a pull request."
fi

existing=$(find_pr)
if [ -n "$existing" ]; then echo "WinGet PR: $existing"; exit 0; fi

echo "komac did not open a pull request; submitting the generated manifests through the GitHub API."
fork="$user/winget-pkgs"
if ! gh api "repos/$fork" >/dev/null 2>&1; then
  gh api -X POST repos/microsoft/winget-pkgs/forks >/dev/null
fi
i=0
until gh api "repos/$fork/git/ref/heads/master" >/dev/null 2>&1; do
  i=$((i+1))
  [ "$i" -lt 30 ] || { echo "WinGet fork is unavailable" >&2; exit 1; }
  sleep 2
done
gh api -X POST "repos/$fork/merge-upstream" -f branch=master >/dev/null 2>&1 || true

if ! gh api "repos/$fork/git/ref/heads/$branch" >/dev/null 2>&1; then
  sha=$(gh api "repos/$fork/git/ref/heads/master" --jq .object.sha)
  tree=$(gh api "repos/$fork/git/commits/$sha" --jq .tree.sha)
  path="manifests/z/Zozo123/Boatfactory/$version"
  for f in "$tmp"/out/winget/*; do
    jq -n --arg path "$path/$(basename "$f")" --rawfile content "$f" '{path:$path,mode:"100644",type:"blob",content:$content}'
  done | jq -s --arg base "$tree" '{base_tree:$base,tree:.}' > "$tmp/tree.json"
  newtree=$(gh api -X POST "repos/$fork/git/trees" --input "$tmp/tree.json" --jq .sha)
  if [ "$initial" = 1 ]; then title="New package: Zozo123.Boatfactory version $version"; else title="New version: Zozo123.Boatfactory version $version"; fi
  jq -n --arg message "$title" --arg tree "$newtree" --arg parent "$sha" '{message:$message,tree:$tree,parents:[$parent]}' > "$tmp/commit.json"
  commit=$(gh api -X POST "repos/$fork/git/commits" --input "$tmp/commit.json" --jq .sha)
  gh api -X POST "repos/$fork/git/refs" -f ref="refs/heads/$branch" -f sha="$commit" >/dev/null
fi
if [ "$initial" = 1 ]; then title="New package: Zozo123.Boatfactory version $version"; else title="New version: Zozo123.Boatfactory version $version"; fi
gh pr create --repo microsoft/winget-pkgs --head "$user:$branch" --base master --title "$title"   --body "Adds the portable Windows x64 and ARM64 installers from https://github.com/zozo123/boat-factory/releases/tag/$tag."
