# Write Boat factory's own Windows version resource (VERSIONINFO) into a built .exe.
# Usage: pwsh scripts/set-windows-version.ps1 <exe> <exe> ...
# Blood 0.0.23 stamps its own metadata (ProductName "Blood", version 0.0.23.0) and ignores the
# package version. This replaces that resource with the version from boatfactory/package.blood,
# so the file properties in Windows Explorer name Boat factory and the release version.
# The version is read before the file is opened, and the result is read back and checked.
param([Parameter(Mandatory = $true, ValueFromRemainingArguments = $true)][string[]]$Path)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$pkg = Get-Content (Join-Path $root 'boatfactory/package.blood') -Raw
$version = ([regex]::Match($pkg, 'version:\s*"([^"]+)"')).Groups[1].Value
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw "Bad version '$version' in package.blood" }
$parts = $version.Split('.') | ForEach-Object { [int]$_ }

function Pad4([System.IO.MemoryStream]$s) { while ($s.Length % 4) { $s.WriteByte(0) } }
function Utf16Z([string]$t) { [System.Text.Encoding]::Unicode.GetBytes($t + [char]0) }

# One VERSIONINFO node: wLength, wValueLength, wType, key, value, children.
# $children is a List[byte[]]; a plain array parameter would unroll the byte arrays into single bytes.
function Node([string]$key, [byte[]]$value, [int]$valueLen, [int]$type, $children) {
  $body = New-Object System.IO.MemoryStream
  $b = Utf16Z $key; $body.Write($b, 0, $b.Length)
  if ($value) { Pad4 $body; $body.Write($value, 0, $value.Length) }
  foreach ($c in $children) { Pad4 $body; $body.Write($c, 0, $c.Length) }
  $out = New-Object System.IO.MemoryStream
  $w = New-Object System.IO.BinaryWriter($out)
  $w.Write([uint16](6 + $body.Length)); $w.Write([uint16]$valueLen); $w.Write([uint16]$type)
  $body.Position = 0; $body.CopyTo($out)
  return , $out.ToArray()
}
function NoKids { New-Object 'System.Collections.Generic.List[byte[]]' }
function Kids([object[]]$items) { $l = NoKids; foreach ($i in $items) { $l.Add([byte[]]$i) }; return ,$l }
function Str([string]$key, [string]$val) { Node $key (Utf16Z $val) ($val.Length + 1) 1 (NoKids) }

$fixed = New-Object System.IO.MemoryStream
$fw = New-Object System.IO.BinaryWriter($fixed)
$fw.Write([uint32]4277077181); $fw.Write([uint32]0x00010000)
$ms = [uint32](($parts[0] -shl 16) -bor $parts[1]); $ls = [uint32](($parts[2] -shl 16))
foreach ($v in @($ms, $ls, $ms, $ls)) { $fw.Write([uint32]$v) }
$fw.Write([uint32]0x3F); $fw.Write([uint32]0)            # flags mask, flags
$fw.Write([uint32]0x00040004); $fw.Write([uint32]1)      # VOS_NT_WINDOWS32, VFT_APP
$fw.Write([uint32]0); $fw.Write([uint32]0); $fw.Write([uint32]0)

$strings = @(
  (Str 'CompanyName' 'Yossi Eliaz'),
  (Str 'FileDescription' 'Boat factory command-line tool'),
  (Str 'FileVersion' $version),
  (Str 'InternalName' 'boatfactory'),
  (Str 'LegalCopyright' 'Copyright (c) 2026 Yossi Eliaz. MIT License.'),
  (Str 'OriginalFilename' 'boatfactory.exe'),
  (Str 'ProductName' 'Boat factory'),
  (Str 'ProductVersion' $version)
)
$table = Node '040904B0' $null 0 1 (Kids $strings)
$sfi = Node 'StringFileInfo' $null 0 1 (Kids @(,$table))
$trans = Node 'Translation' ([byte[]](0x09, 0x04, 0xB0, 0x04)) 4 0 (NoKids)
$vfi = Node 'VarFileInfo' $null 0 1 (Kids @(,$trans))
$res = Node 'VS_VERSION_INFO' $fixed.ToArray() 52 0 (Kids @($sfi, $vfi))

Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class BfRes {
  [DllImport("kernel32.dll", SetLastError = true, CharSet = CharSet.Unicode)]
  static extern IntPtr BeginUpdateResource(string file, bool deleteExisting);
  [DllImport("kernel32.dll", SetLastError = true)]
  static extern bool UpdateResource(IntPtr h, IntPtr type, IntPtr name, ushort lang, byte[] data, uint size);
  [DllImport("kernel32.dll", SetLastError = true)]
  static extern bool EndUpdateResource(IntPtr h, bool discard);
  public static void SetVersion(string file, byte[] data) {
    IntPtr h = BeginUpdateResource(file, false);
    if (h == IntPtr.Zero) throw new Exception("BeginUpdateResource failed: " + Marshal.GetLastWin32Error());
    if (!UpdateResource(h, (IntPtr)16, (IntPtr)1, 0x0409, data, (uint)data.Length))
      throw new Exception("UpdateResource failed: " + Marshal.GetLastWin32Error());
    if (!EndUpdateResource(h, false)) throw new Exception("EndUpdateResource failed: " + Marshal.GetLastWin32Error());
  }
}
'@

foreach ($p in $Path) {
  $full = (Resolve-Path $p).Path
  [BfRes]::SetVersion($full, $res)
  $info = (Get-Item $full).VersionInfo
  if ($info.ProductName -ne 'Boat factory' -or $info.ProductVersion -ne $version -or $info.FileVersion -ne $version) {
    throw "$p version resource not updated: ProductName=$($info.ProductName) ProductVersion=$($info.ProductVersion) FileVersion=$($info.FileVersion)"
  }
  Write-Host "$p : $($info.ProductName) $($info.ProductVersion), $($info.CompanyName)"
}
