#!/bin/sh
# Submit a published release to microsoft/winget-pkgs.
# Usage: sh scripts/submit-winget.sh vX.Y.Z
# Requires komac 2.x (https://github.com/russellbanks/Komac) and KOMAC_TOKEN.
set -eu
tag=$1
test -n "$tag"
version=$(expr "$tag" : 'v\(.*\)')
base="https://github.com/zozo123/boat-factory/releases/download/$tag"
x64="$base/boatfactory-windows-amd64.exe|x64"
arm="$base/boatfactory-windows-arm64.exe|arm64"
if curl -fsS -o /dev/null "https://api.github.com/repos/microsoft/winget-pkgs/contents/manifests/z/Zozo123"; then
  komac update Zozo123.Boatfactory -v "$version" -u "$x64" "$arm"
else
  komac new "$x64" "$arm" --id Zozo123.Boatfactory --version "$version" --name Boatfactory --description "Fix coding tasks in disposable Boat sandboxes." --type portable --publisher zozo123 --license Proprietary --moniker boatfactory
fi
