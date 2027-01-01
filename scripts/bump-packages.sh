#!/bin/sh
# Generate Homebrew, Scoop, Nix and WinGet package data from a published release, and optionally publish Homebrew and Scoop.
# Usage: sh scripts/bump-packages.sh [vX.Y.Z] [output-dir]
# Without output-dir, updates zozo123/homebrew-tap and zozo123/scoop-bucket with gh.
set -eu
tag=${1:-}
if [ -z "$tag" ]; then
  tag=$(curl -fsSL https://api.github.com/repos/zozo123/boat-factory/releases/latest | sed -n 's/^  "tag_name": "\([^"]*\)".*/\1/p')
fi
case "$tag" in v[0-9]*.[0-9]*.[0-9]*) ;; *) echo "Expected a release tag like v12.1.0" >&2; exit 1 ;; esac
case "$tag" in *[!v0-9.]*) echo "Invalid release tag: $tag" >&2; exit 1 ;; esac
version=${tag#v}
base="https://github.com/zozo123/boat-factory/releases/download/$tag"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' 0
out=${2:-$tmp/out}
mkdir -p "$out"
curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt"

sum() {
  h=$(awk -v a="$1" '$2 == a {print $1}' "$tmp/checksums.txt")
  if [ "${#h}" -ne 64 ]; then echo "Missing checksum for $1" >&2; exit 1; fi
  case "$h" in *[!0-9a-f]*) echo "Invalid checksum for $1" >&2; exit 1 ;; esac
  printf '%s' "$h"
}
mac_arm=$(sum boatfactory-darwin-arm64)
mac_x64=$(sum boatfactory-darwin-amd64)
linux_arm=$(sum boatfactory-linux-arm64)
linux_x64=$(sum boatfactory-linux-amd64)
win_arm=$(sum boatfactory-windows-arm64.exe)
win_x64=$(sum boatfactory-windows-amd64.exe)
latest=https://github.com/zozo123/boat-factory/releases/download

cat > "$out/boatfactory.rb" <<EOF
class Boatfactory < Formula
  desc "Fix coding tasks in disposable Boat sandboxes"
  homepage "https://github.com/zozo123/boat-factory"
  license "MIT"
  version "$version"

  on_macos do
    on_arm do
      url "$base/boatfactory-darwin-arm64"
      sha256 "$mac_arm"
    end
    on_intel do
      url "$base/boatfactory-darwin-amd64"
      sha256 "$mac_x64"
    end
  end

  on_linux do
    on_arm do
      url "$base/boatfactory-linux-arm64"
      sha256 "$linux_arm"
    end
    on_intel do
      url "$base/boatfactory-linux-amd64"
      sha256 "$linux_x64"
    end
  end

  def install
    bin.install Dir["boatfactory-*"].fetch(0) => "boatfactory"
  end

  test do
    assert_match "boatfactory v#{version}", shell_output("#{bin}/boatfactory version")
  end
end
EOF

cat > "$out/boatfactory.json" <<EOF
{
  "version": "$version",
  "description": "Fix coding tasks in disposable Boat sandboxes",
  "homepage": "https://github.com/zozo123/boat-factory",
  "license": "MIT",
  "architecture": {
    "64bit": {
      "url": "$base/boatfactory-windows-amd64.exe",
      "hash": "$win_x64",
      "bin": [["boatfactory-windows-amd64.exe", "boatfactory"]]
    },
    "arm64": {
      "url": "$base/boatfactory-windows-arm64.exe",
      "hash": "$win_arm",
      "bin": [["boatfactory-windows-arm64.exe", "boatfactory"]]
    }
  },
  "checkver": "github",
  "autoupdate": {
    "architecture": {
      "64bit": {
        "url": "$latest/v\$version/boatfactory-windows-amd64.exe",
        "hash": { "url": "\$baseurl/checksums.txt" }
      },
      "arm64": {
        "url": "$latest/v\$version/boatfactory-windows-arm64.exe",
        "hash": { "url": "\$baseurl/checksums.txt" }
      }
    }
  }
}
EOF

cat > "$out/nix-release.json" <<EOF
{
  "version": "$version",
  "assets": {
    "aarch64-darwin": { "file": "boatfactory-darwin-arm64", "sha256": "$mac_arm" },
    "x86_64-darwin": { "file": "boatfactory-darwin-amd64", "sha256": "$mac_x64" },
    "aarch64-linux": { "file": "boatfactory-linux-arm64", "sha256": "$linux_arm" },
    "x86_64-linux": { "file": "boatfactory-linux-amd64", "sha256": "$linux_x64" }
  }
}
EOF

mkdir -p "$out/winget"
cat > "$out/winget/Zozo123.Boatfactory.yaml" <<EOF
PackageIdentifier: Zozo123.Boatfactory
PackageVersion: $version
DefaultLocale: en-US
ManifestType: version
ManifestVersion: 1.6.0
EOF
cat > "$out/winget/Zozo123.Boatfactory.installer.yaml" <<EOF
PackageIdentifier: Zozo123.Boatfactory
PackageVersion: $version
InstallerType: portable
Commands:
- boatfactory
Installers:
- Architecture: x64
  InstallerUrl: $base/boatfactory-windows-amd64.exe
  InstallerSha256: $win_x64
- Architecture: arm64
  InstallerUrl: $base/boatfactory-windows-arm64.exe
  InstallerSha256: $win_arm
ManifestType: installer
ManifestVersion: 1.6.0
EOF
cat > "$out/winget/Zozo123.Boatfactory.locale.en-US.yaml" <<EOF
PackageIdentifier: Zozo123.Boatfactory
PackageVersion: $version
PackageLocale: en-US
Publisher: zozo123
PublisherUrl: https://github.com/zozo123
PackageName: Boatfactory
PackageUrl: https://github.com/zozo123/boat-factory
License: MIT
ShortDescription: Fix coding tasks in disposable Boat sandboxes.
Moniker: boatfactory
Tags:
- cli
- coding
ManifestType: defaultLocale
ManifestVersion: 1.6.0
EOF

cat > "$out/PKGBUILD" <<EOF
# Maintainer: zozo123 <https://github.com/zozo123>
pkgname=boatfactory-bin
pkgver=$version
pkgrel=1
pkgdesc="Fix coding tasks in disposable Boat sandboxes"
arch=('x86_64' 'aarch64')
url="https://github.com/zozo123/boat-factory"
license=('MIT')
depends=('glibc' 'curl' 'git')
provides=('boatfactory')
conflicts=('boatfactory')
options=('!strip' '!debug')
source_x86_64=("boatfactory-linux-amd64-$version::$base/boatfactory-linux-amd64")
source_aarch64=("boatfactory-linux-arm64-$version::$base/boatfactory-linux-arm64")
sha256sums_x86_64=('$linux_x64')
sha256sums_aarch64=('$linux_arm')

package() {
  local binary
  case "\$CARCH" in
    x86_64) binary="boatfactory-linux-amd64-$version" ;;
    aarch64) binary="boatfactory-linux-arm64-$version" ;;
    *) return 1 ;;
  esac
  install -Dm755 "\$srcdir/\$binary" "\$pkgdir/usr/bin/boatfactory"
}
EOF

[ -z "${2:-}" ] || exit 0

publish() {
  repo=$1; path=$2; file=$3
  encoding=$(base64 < "$file")
  content=$(printf '%s' "$encoding" | tr -d '\r' | awk '{printf "%s", $0}')
  if existing=$(gh api "repos/$repo/contents/$path" --jq .sha 2>/dev/null); then
    gh api "repos/$repo/contents/$path" -H 'Accept: application/vnd.github.raw+json' > "$tmp/current"
    if cmp -s "$tmp/current" "$file"; then echo "$repo already up to date"; return; fi
    gh api -X PUT "repos/$repo/contents/$path" -f message="boatfactory $tag" \
      -f content="$content" -f sha="$existing" >/dev/null
  else
    gh api -X PUT "repos/$repo/contents/$path" -f message="boatfactory $tag" \
      -f content="$content" >/dev/null
  fi
  echo "Updated $repo to $tag"
}
publish zozo123/homebrew-tap Formula/boatfactory.rb "$out/boatfactory.rb"
publish zozo123/scoop-bucket boatfactory.json "$out/boatfactory.json"
