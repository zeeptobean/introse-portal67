# Portal67 PA5 test guide

Use branch `test/pa5-execution`. Run commands from the repository root in PowerShell 7. Use Node 24, pnpm as pinned in src/frontend/package.json, Microsoft Edge and Docker Desktop in Linux container mode. Use disposable demo data only. Never point these tests at a shared environment.

## 1. Fast checks without Docker

```powershell
git switch test/pa5-execution
git pull --ff-only
node --test tests/pa5/grades.test.mjs
Push-Location src/frontend
pnpm install --frozen-lockfile
pnpm test
pnpm check
pnpm build
Pop-Location
```

The grade tests exercise submission validation. They do not establish whether saving a draft rounds a score. With Go 1.26 installed, run `go test -v ./...` from src/backend for a quick check. Database and Redis cases can skip here.

## 2. Full Go suite in isolation

```powershell
docker info
docker compose -p pa5-ci -f tests/pa5/compose.go.yaml up --exit-code-from suite
$goResult = $LASTEXITCODE
docker compose -p pa5-ci -f tests/pa5/compose.go.yaml down -v
"Go suite exit code = $goResult"
```

Wait until docker info shows the server. The command starts a private PostgreSQL 18 and Redis 7.2 network. Only the suite can download dependencies. It runs vet, race detection and coverage. A nonzero result means setup failed, a check failed, a test skipped or core coverage fell below 70%. Cleanup deletes only this disposable project's volumes. Keep the console output before cleanup.

## 3. Start a fresh demo stack

Stop any other Portal67 stack first. The project uses a fixed subnet and needs ports 3000, 5432 and 8080 free. Run builds one at a time on memory-constrained machines.

```powershell
$env:COMPOSE_PROJECT_NAME = "pa5-demo"
$env:PORTAL67_SEED_DEMO = "1"
foreach ($service in (docker compose config --services)) {
  if ($service -in "db","redis-v2") { continue }
  docker compose build $service
  if ($LASTEXITCODE) { throw "Build failed for $service" }
}
docker compose up -d --no-build --wait --wait-timeout 180
docker compose ps -a
Invoke-RestMethod http://127.0.0.1:8080/api/ready
Invoke-WebRequest http://127.0.0.1:3000/login | Select-Object StatusCode
```

A successful migration job exits with code 0. Inspect `docker compose logs --tail 60` if readiness fails. Keep this terminal open for the remaining commands.

## 4. Gateway and browser regression

Read the demo password in [the frontend guide](../../src/frontend/README.md). Enter it at the prompt. The browser suite uses Edge through playwright-core. Install the dependency outside the checkout.

```powershell
$env:PA5_PASSWORD = Read-Host "Local seed password" -MaskInput
$tools = Join-Path ([IO.Path]::GetTempPath()) "portal67-pa5-tools"
npm install --prefix $tools --no-save playwright-core@1.66.1
$env:NODE_PATH = Join-Path $tools "node_modules"
node --test tests/pa5/student-api.test.mjs
$apiResult = $LASTEXITCODE
node --test tests/pa5/role-browser.test.cjs
$browserResult = $LASTEXITCODE
Remove-Item Env:PA5_PASSWORD
"API = $apiResult, browser = $browserResult"
```

Expect zero for both. Record any failing assertion, including the disputed TC-02 email requirement, without changing the expected value. A 429 after repeated logins may require waiting for the 15-minute rate window. Use the original seed, including the voided payment and conflicting exams. The browser suite checks four accounts and three viewport widths. It checks navigation and selected content, not every write operation.

## 5. Performance and isolation

Run on a disposable Linux Docker host with Bash, k6, Python 3, curl and awk. Start the demo stack on that host first. Run from the root in Bash. These scripts create registration data and temporarily change service CPU limits. Run isolation only after registration succeeds.

```bash
export COMPOSE_PROJECT_NAME=pa5-demo
bash tests/k6/service-health.sh
k6 run tests/k6/load-latency.js
k6 run -e SUSTAINED=1 tests/k6/load-latency.js
bash tests/k6/run-registration.sh && bash tests/k6/run-isolation.sh
```

Save k6 thresholds and perf-results outside Git. Docker Desktop on Windows cannot normally reach internal bridge IPs directly.

## 6. Record results and stop

Record the commit from `git rev-parse HEAD`, environment, case IDs, observed values and failures. Compare with [the original 45 cases](test-execution-report.md) and [open findings](defect-report.md). Manually check SSO with a provisioned account, keyboard navigation, Lighthouse 4G, cold startup and any remaining partial cases. Automated success alone does not close acceptance.

```powershell
docker compose -p pa5-demo down
Remove-Item Env:COMPOSE_PROJECT_NAME,Env:PORTAL67_SEED_DEMO
```

To discard demo data for a fresh run, use `docker compose -p pa5-demo down -v` only if the project contains exclusively disposable test data.
