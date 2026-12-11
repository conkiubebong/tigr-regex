# Builds and runs the tigr-regex tests from a clean checkout.
#   powershell -NoProfile -File tests/run_tests.ps1                 (Windows x64 native)
#   powershell -NoProfile -File tests/run_tests.ps1 -Target linux-x64   (cross build, runs in WSL)
# Set DAOMAI to the compiler path when daomai is not on PATH.
param([string]$Target = 'windows-x64')
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$daomai = if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }
Push-Location $root
try {
    $bin = Join-Path $root 'tests/_bin'
    New-Item -ItemType Directory -Force $bin | Out-Null
    $failed = 0
    foreach ($test in 'test_api', 'test_replace', 'test_corpus') {
        if ($Target -eq 'linux-x64') {
            & $daomai build "tests/$test.tg" --path . --path tests --release --target linux-x64 -o "tests/_bin/$test"
            if ($LASTEXITCODE -ne 0) { Write-Host "BUILD FAILED $test"; $failed++; continue }
            $wslRoot = (wsl wslpath -a ($root -replace '\\', '/')).Trim()
            wsl bash -c "cd '$wslRoot' && ./tests/_bin/$test | grep -v '^   ' | tail -12; exit `${PIPESTATUS[0]}"
        } else {
            & $daomai build "tests/$test.tg" --path . --path tests --release -o "tests/_bin/$test.exe"
            if ($LASTEXITCODE -ne 0) { Write-Host "BUILD FAILED $test"; $failed++; continue }
            & "tests/_bin/$test.exe" | Select-String -NotMatch '^   '
        }
        if ($LASTEXITCODE -ne 0) { Write-Host "FAILED $test"; $failed++ }
    }
    if ($failed -gt 0) { exit 1 }
    Write-Host 'all tests passed'
} finally { Pop-Location }