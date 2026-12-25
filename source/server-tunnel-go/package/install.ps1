# Desk on a Windows computer (amd64 or arm64), in PowerShell as administrator:
#   irm https://desk.real-it.org/download/install.ps1 | iex
# Again to update or repair. Then `desk host <address> <network>` makes it the main node of a network, or
# `desk join <machine code>` and `desk service install` link it to one.
$ErrorActionPreference = 'Stop'
$base = if ($env:DESK_DOWNLOADS_URL) { $env:DESK_DOWNLOADS_URL } else { 'https://desk.real-it.org/download' }

$identity = [Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()
if (-not $identity.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
  throw 'desk: open PowerShell as administrator (right-click, Run as administrator), then run this again.'
}
$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$folder = Join-Path $env:ProgramFiles 'Desk'
$exe = Join-Path $folder 'desk.exe'
New-Item -ItemType Directory -Force $folder | Out-Null

$download = Join-Path $env:TEMP "desk-$arch.exe"
Invoke-WebRequest "$base/desk-windows-$arch.exe" -OutFile $download -UseBasicParsing
$service = Get-Service desk -ErrorAction SilentlyContinue
if ($service) { Stop-Service desk }
Move-Item -Force $download $exe
if ($service) { Start-Service desk }

# desk on the PATH, for every new PowerShell and for this one.
$path = [Environment]::GetEnvironmentVariable('Path', 'Machine')
if (($path -split ';') -notcontains $folder) { [Environment]::SetEnvironmentVariable('Path', "$path;$folder", 'Machine') }
if (($env:Path -split ';') -notcontains $folder) { $env:Path = "$env:Path;$folder" }
Write-Host "desk $(& $exe version) is installed in $folder"
