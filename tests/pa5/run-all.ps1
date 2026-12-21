param([switch]$Quick, [switch]$Local, [switch]$Load)
if ($Load -and !$Local) { throw 'Use -Load with -Local' }
if ($Quick -and $Local) { throw 'Choose either -Quick or -Local' }
$ErrorActionPreference = 'Stop'
Push-Location (Join-Path $PSScriptRoot '../..')
$oldPath = $env:NODE_PATH
$oldPassword = $env:PA5_PASSWORD
try {
  if (!(Test-Path 'src/frontend/node_modules/.bin/vp.cmd')) {
    pnpm --dir src/frontend install --frozen-lockfile
    if ($LASTEXITCODE) { throw 'Frontend dependency installation failed' }
  }
  if (!$Quick) {
    $tools = Join-Path ([IO.Path]::GetTempPath()) 'portal67-pa5-tools'
    npm.cmd install --prefix $tools --no-save playwright-core@1.66.1 axe-core@4 lighthouse@13
    if ($LASTEXITCODE) { throw 'Test dependency installation failed' }
    $env:NODE_PATH = Join-Path $tools 'node_modules'
    if (!$env:PA5_PASSWORD) { $env:PA5_PASSWORD = Read-Host 'Local seed password' -MaskInput }
    if ($Load) { node tests/pa5/run-all.mjs --local --load }
    elseif ($Local) { node tests/pa5/run-all.mjs --local }
    else { node tests/pa5/run-all.mjs }
  } else {
    node tests/pa5/run-all.mjs --quick
  }
  $status = $LASTEXITCODE
} finally {
  $env:NODE_PATH = $oldPath
  $env:PA5_PASSWORD = $oldPassword
  Pop-Location
}
exit $status
