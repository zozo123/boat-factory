#!/bin/sh
# Check that the static site has the pages, metadata, and local files it claims.
set -eu

ROOT="${1:-.}"
SITE="$ROOT/site"
BASE="https://zozo123.github.io/boat-factory"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

test -f "$SITE/index.html" || fail "missing site/index.html"
test -f "$SITE/sitemap.xml" || fail "missing sitemap.xml"
test -f "$SITE/robots.txt" || fail "missing robots.txt"

grep -q 'Allow: /' "$SITE/robots.txt" || fail "robots.txt does not allow crawling"
grep -q "Sitemap: $BASE/sitemap.xml" "$SITE/robots.txt" || fail "robots.txt does not point at the sitemap"

pages="
index.html
demos/index.html
how-it-works/index.html
results/index.html
cost/index.html
compare/index.html
paradigms/index.html
why/index.html
grid/index.html
blog/launch/index.html
"

for page in $pages; do
  file="$SITE/$page"
  test -f "$file" || fail "missing $page"
  grep -q '<title>' "$file" || fail "$page has no title"
  grep -q 'name="description"' "$file" || fail "$page has no meta description"
  grep -q 'rel="canonical"' "$file" || fail "$page has no canonical URL"
  grep -q 'property="og:title"' "$file" || fail "$page has no Open Graph title"
  grep -q 'property="og:image"' "$file" || fail "$page has no Open Graph image"
  grep -q 'name="twitter:card"' "$file" || fail "$page has no Twitter card"
  grep -q 'name="twitter:image"' "$file" || fail "$page has no Twitter image"
  grep -q 'application/ld+json' "$file" || fail "$page has no JSON-LD"

  if [ "$page" = "index.html" ]; then
    loc="$BASE/"
  else
    loc="$BASE/${page%index.html}"
  fi
  grep -q "<loc>$loc</loc>" "$SITE/sitemap.xml" || fail "sitemap missing $loc"
done

# Local links and images must exist. External URLs are checked separately.
python3 - "$SITE" << 'PY'
import json, os, re, sys
from html.parser import HTMLParser
from pathlib import Path

site = Path(sys.argv[1])

class Page(HTMLParser):
    def __init__(self):
        super().__init__()
        self.refs = []
        self.jsonld = []
        self._in_ld = False
        self._buf = []
    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "script" and attrs.get("type") == "application/ld+json":
            self._in_ld = True
            self._buf = []
        for key in ("href", "src"):
            if key in attrs:
                self.refs.append(attrs[key])
        if tag == "source" and "srcset" in attrs:
            self.refs.append(attrs["srcset"].split()[0])
    def handle_endtag(self, tag):
        if tag == "script" and self._in_ld:
            self._in_ld = False
            self.jsonld.append("".join(self._buf))
    def handle_data(self, data):
        if self._in_ld:
            self._buf.append(data)

errors = []
for html in site.rglob("*.html"):
    if "node_modules" in html.parts:
        continue
    parser = Page()
    parser.feed(html.read_text())
    if not parser.jsonld and html.name != "404.html":
        errors.append(f"{html.relative_to(site)} has no JSON-LD block")
    for block in parser.jsonld:
        try:
            json.loads(block)
        except json.JSONDecodeError as exc:
            errors.append(f"{html.relative_to(site)} JSON-LD is invalid: {exc}")
    for ref in parser.refs:
        if ref.startswith(("http://", "https://", "mailto:", "#")):
            continue
        target = (html.parent / ref.split("#")[0]).resolve()
        if ref.endswith("/") or target.is_dir():
            target = target / "index.html" if target.is_dir() or ref.endswith("/") else target
            if ref.endswith("/"):
                candidate = (html.parent / ref / "index.html").resolve()
                if not candidate.exists():
                    errors.append(f"{html.relative_to(site)} missing {ref}")
                continue
        if not target.exists():
            errors.append(f"{html.relative_to(site)} missing {ref}")

if errors:
    print("\n".join(errors), file=sys.stderr)
    sys.exit(1)
print("PASS: local pages, metadata, JSON-LD, and files")
PY
