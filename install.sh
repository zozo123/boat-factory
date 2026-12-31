#!/bin/sh
install_boatfactory() (
  set -eu
  case "$(uname -s)" in Darwin) os=darwin ;; Linux) os=linux ;; *) echo "Unsupported OS: $(uname -s). On Windows, use install.ps1." >&2; exit 1 ;; esac
  case "$(uname -m)" in x86_64|amd64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;; *) echo "Unsupported CPU: $(uname -m)" >&2; exit 1 ;; esac
  if [ "$os" = darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || true)" = 1 ]; then arch=arm64; fi
  asset="boatfactory-$os-$arch"
  url=https://github.com/zozo123/boat-factory/releases/latest/download
  dir="$HOME/.local/bin"
  mkdir -p "$dir"
  tmp=$(mktemp -d "$dir/.boatfactory.XXXXXX")
  trap 'rm -rf "$tmp"' 0
  trap 'exit 1' 1 2 15
  curl -fsSL "$url/$asset" -o "$tmp/boatfactory"
  curl -fsSL "$url/checksums.txt" -o "$tmp/checksums.txt"
  expected=$(awk -v a="$asset" '$2 == a {print $1}' "$tmp/checksums.txt")
  if command -v sha256sum >/dev/null 2>&1; then sum=$(sha256sum "$tmp/boatfactory"); else sum=$(shasum -a 256 "$tmp/boatfactory"); fi
  if [ -z "$expected" ] || [ "$expected" != "${sum%% *}" ]; then echo "Checksum verification failed for $asset; nothing was installed." >&2; exit 1; fi
  chmod 755 "$tmp/boatfactory"
  [ ! -d "$dir/boatfactory" ] || { echo "$dir/boatfactory is a directory." >&2; exit 1; }
  mv -f "$tmp/boatfactory" "$dir/boatfactory"
  echo "Installed $dir/boatfactory"
  cmd=boatfactory
  case ":$PATH:" in
    *":$dir:"*) ;;
    *) echo 'Add this line to your shell profile: export PATH="$HOME/.local/bin:$PATH"'; cmd='"$HOME/.local/bin/boatfactory"' ;;
  esac
  echo "Next, in your git repository run:"
  printf '  %s doctor\n  %s run "fix a bug" --verify-cmd "pytest -q" --dry\n' "$cmd" "$cmd"
)
install_boatfactory
