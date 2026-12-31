& {
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
if ([Environment]::OSVersion.Platform -ne 'Win32NT') { throw 'This installer is for Windows. On macOS and Linux, use install.sh.' }
$cpu = "$([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture)"
switch ($cpu) {
  'X64' { $arch = 'amd64' }
  'Arm64' { $arch = 'arm64' }
  default { throw "Unsupported CPU: $cpu" }
}
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$asset = "boatfactory-windows-$arch.exe"
$url = 'https://github.com/zozo123/boat-factory/releases/latest/download'
$dir = Join-Path $env:LOCALAPPDATA 'boatfactory'
New-Item -ItemType Directory -Force -Path $dir | Out-Null
$tmp = Join-Path $dir (".boatfactory-" + [guid]::NewGuid().ToString('N') + '.exe')
try {
  Invoke-WebRequest -UseBasicParsing "$url/$asset" -OutFile $tmp
  $sums = "$(Invoke-RestMethod -Uri "$url/checksums.txt")"
  $expected = @($sums -split '\r?\n' | ForEach-Object {
    $f = $_ -split '\s+'
    if ($f.Count -ge 2 -and $f[1] -ceq $asset) { $f[0] }
  })
  $actual = (Get-FileHash -Algorithm SHA256 -LiteralPath $tmp).Hash
  if ($expected.Count -ne 1 -or $expected[0] -ine $actual) { throw "Checksum verification failed for $asset; nothing was installed." }
  Move-Item -Force -LiteralPath $tmp -Destination (Join-Path $dir 'boatfactory.exe')
} finally {
  Remove-Item -Force -LiteralPath $tmp -ErrorAction SilentlyContinue
}
$userPath = @("$( [Environment]::GetEnvironmentVariable('Path', 'User') )" -split ';' | Where-Object { $_ })
if (-not ($userPath | Where-Object { $_.TrimEnd([char]92) -ieq $dir })) {
  [Environment]::SetEnvironmentVariable('Path', (($userPath + $dir) -join ';'), 'User')
}
if (-not (($env:Path -split ';') | Where-Object { $_.TrimEnd([char]92) -ieq $dir })) { $env:Path = "$dir;$env:Path" }
Write-Host "Installed $(Join-Path $dir 'boatfactory.exe')"
Write-Host 'Next, in your git repository run:'
Write-Host '  boatfactory doctor'
Write-Host '  boatfactory run "fix a bug" --verify-cmd "pytest -q" --dry'
}
