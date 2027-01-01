# Write Boat factory's own Windows version resource (VERSIONINFO) into a built .exe.
# Usage: pwsh scripts/set-windows-version.ps1 <exe> <exe> ...
# Blood 0.0.23 stamps its own metadata (ProductName "Blood", version 0.0.23.0). This replaces that
# resource with the version from boatfactory/package.blood, so the file properties in Windows
# Explorer name Boat factory and the release version.
# It edits the .rsrc section bytes directly: the new version block replaces the old one, the
# manifest moves after it, and the resource directory entries are updated. The section has room
# for the larger block without moving any other section.
param([Parameter(Mandatory = $true, ValueFromRemainingArguments = $true)][string[]]$Path)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$pkg = Get-Content (Join-Path $root 'boatfactory/package.blood') -Raw
$version = ([regex]::Match($pkg, 'version:\s*"([^"]+)"')).Groups[1].Value
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw "Bad version '$version' in package.blood" }
$parts = @($version.Split('.') | ForEach-Object { [int]$_ })

function Align4([int]$n) { return ($n + 3) -band (-bnot 3) }
function Utf16Z([string]$t) { return , [System.Text.Encoding]::Unicode.GetBytes($t + [char]0) }

# One VERSIONINFO node: wLength, wValueLength, wType, key, value, children. $children is a list of byte[].
function New-Node([string]$key, [byte[]]$value, [int]$valueLen, [int]$type, $children) {
  $body = New-Object System.Collections.Generic.List[byte]
  $body.AddRange([byte[]](Utf16Z $key))
  if ($null -ne $value) {
    while ((6 + $body.Count) % 4) { $body.Add(0) }
    $body.AddRange($value)
  }
  foreach ($c in $children) {
    while ((6 + $body.Count) % 4) { $body.Add(0) }
    $body.AddRange([byte[]]$c)
  }
  $out = New-Object System.Collections.Generic.List[byte]
  $out.AddRange([BitConverter]::GetBytes([uint16](6 + $body.Count)))
  $out.AddRange([BitConverter]::GetBytes([uint16]$valueLen))
  $out.AddRange([BitConverter]::GetBytes([uint16]$type))
  $out.AddRange($body)
  return , $out.ToArray()
}
function New-Kids([object[]]$items) {
  $l = New-Object System.Collections.Generic.List[byte[]]
  foreach ($i in $items) { $l.Add([byte[]]$i) }
  return , $l
}
function New-NoKids { return , (New-Object System.Collections.Generic.List[byte[]]) }
function New-Str([string]$key, [string]$val) { return , (New-Node $key ([byte[]](Utf16Z $val)) ($val.Length + 1) 1 (New-NoKids)) }

$fixed = New-Object System.Collections.Generic.List[byte]
$ms = [uint32](($parts[0] -shl 16) -bor $parts[1])
$ls = [uint32]($parts[2] -shl 16)
foreach ($v in @([uint32]4277077181, [uint32]0x00010000, $ms, $ls, $ms, $ls, [uint32]0x3F, [uint32]0, [uint32]0x00040004, [uint32]1, [uint32]0, [uint32]0, [uint32]0)) {
  $fixed.AddRange([BitConverter]::GetBytes([uint32]$v))
}
$strings = @(
  (New-Str 'CompanyName' 'Yossi Eliaz'),
  (New-Str 'FileDescription' 'Boat factory command-line tool'),
  (New-Str 'FileVersion' $version),
  (New-Str 'InternalName' 'boatfactory'),
  (New-Str 'LegalCopyright' 'Copyright (c) 2026 Yossi Eliaz. MIT License.'),
  (New-Str 'OriginalFilename' 'boatfactory.exe'),
  (New-Str 'ProductName' 'Boat factory'),
  (New-Str 'ProductVersion' $version)
)
$table = New-Node '040904B0' $null 0 1 (New-Kids $strings)
$sfi = New-Node 'StringFileInfo' $null 0 1 (New-Kids @(, $table))
$trans = New-Node 'Translation' ([byte[]](0x09, 0x04, 0xB0, 0x04)) 4 0 (New-NoKids)
$vfi = New-Node 'VarFileInfo' $null 0 1 (New-Kids @(, $trans))
[byte[]]$res = New-Node 'VS_VERSION_INFO' ([byte[]]$fixed.ToArray()) 52 0 (New-Kids @($sfi, $vfi))

function U16([byte[]]$b, [int]$o) { [BitConverter]::ToUInt16($b, $o) }
function U32([byte[]]$b, [int]$o) { [BitConverter]::ToUInt32($b, $o) }
function SetU32([byte[]]$b, [int]$o, [uint32]$v) { [BitConverter]::GetBytes($v).CopyTo($b, $o) }

# Find the data entry (offset in file) of a resource type/id in the .rsrc directory.
function Find-Entry([byte[]]$b, [int]$dir, [int]$type, [int]$id) {
  $n = (U16 $b ($dir + 12)) + (U16 $b ($dir + 14))
  for ($i = 0; $i -lt $n; $i++) {
    $e = $dir + 16 + 8 * $i
    if ((U32 $b $e) -ne $type) { continue }
    $sub = $dir + [int]((U32 $b ($e + 4)) -band 0x7FFFFFFF)
    $m = (U16 $b ($sub + 12)) + (U16 $b ($sub + 14))
    for ($j = 0; $j -lt $m; $j++) {
      $f = $sub + 16 + 8 * $j
      if ((U32 $b $f) -ne $id) { continue }
      $lang = $dir + [int]((U32 $b ($f + 4)) -band 0x7FFFFFFF)
      return $dir + [int]((U32 $b ($lang + 16 + 4)) -band 0x7FFFFFFF)
    }
  }
  throw "resource type $type id $id not found"
}

foreach ($p in $Path) {
  $full = (Resolve-Path $p).Path
  [byte[]]$b = [IO.File]::ReadAllBytes($full)
  $pe = [int](U32 $b 0x3C)
  $nsec = U16 $b ($pe + 6)
  $optSize = U16 $b ($pe + 20)
  $opt = $pe + 24
  $sect = $opt + $optSize
  $rsrc = -1
  for ($i = 0; $i -lt $nsec; $i++) {
    $h = $sect + 40 * $i
    if ([Text.Encoding]::ASCII.GetString($b, $h, 5) -eq '.rsrc') { $rsrc = $h }
  }
  if ($rsrc -lt 0) { throw "$p has no .rsrc section" }
  $vsize = [int](U32 $b ($rsrc + 8)); $va = [uint32](U32 $b ($rsrc + 12))
  $rawSize = [int](U32 $b ($rsrc + 16)); $raw = [int](U32 $b ($rsrc + 20))

  $verEntry = Find-Entry $b $raw 16 1
  $manEntry = Find-Entry $b $raw 24 1
  $verOff = [int]((U32 $b $verEntry) - $va)
  $verLen = [int](U32 $b ($verEntry + 4))
  $manOff = [int]((U32 $b $manEntry) - $va)
  $manLen = [int](U32 $b ($manEntry + 4))
  if ($manOff -lt $verOff + $verLen) { throw "$p : unexpected resource layout" }
  [byte[]]$manifest = $b[($raw + $manOff)..($raw + $manOff + $manLen - 1)]

  $newManOff = Align4 ($verOff + $res.Length)
  $end = $newManOff + $manLen
  if ($end -gt $rawSize) { throw "$p : .rsrc section too small ($end > $rawSize)" }

  $out = [byte[]]$b.Clone()
  for ($k = $verOff; $k -lt [Math]::Max($vsize, $end); $k++) { $out[$raw + $k] = 0 }
  $res.CopyTo($out, $raw + $verOff)
  $manifest.CopyTo($out, $raw + $newManOff)
  SetU32 $out ($verEntry + 4) ([uint32]$res.Length)
  SetU32 $out $manEntry ([uint32]($va + $newManOff))
  $newVsize = [Math]::Max($vsize, $end)
  SetU32 $out ($rsrc + 8) ([uint32]$newVsize)
  $dd = $opt + 112 + 8 * 2
  SetU32 $out ($dd + 4) ([uint32]$newVsize)
  [IO.File]::WriteAllBytes($full, $out)

  # Read the resource back from the file bytes (works on Windows and on Linux PowerShell).
  $hex = [Convert]::ToHexString([IO.File]::ReadAllBytes($full))
  $product = [Convert]::ToHexString([Text.Encoding]::Unicode.GetBytes('Boat factory'))
  $blood = [Convert]::ToHexString([Text.Encoding]::Unicode.GetBytes('Blood'))
  $ver = [Convert]::ToHexString([Text.Encoding]::Unicode.GetBytes($version))
  if (-not $hex.Contains($product) -or -not $hex.Contains($ver) -or $hex.Contains($blood)) {
    throw "$p version resource not updated"
  }
  if ([Text.Encoding]::ASCII.GetString([IO.File]::ReadAllBytes($full)).IndexOf('<assembly') -lt 0) { throw "$p lost its application manifest" }
  Write-Host "$p : Boat factory $version version resource written ($($res.Length) bytes)"
}
