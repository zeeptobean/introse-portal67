import { spawnSync, execFileSync } from "node:child_process";
import { mkdirSync, readFileSync, writeFileSync, existsSync, cpSync } from "node:fs";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";


process.chdir(fileURLToPath(new URL("../../", import.meta.url)));
const quick = process.argv.includes("--quick");
const local = process.argv.includes("--local");
if (local && (quick || process.argv.includes("--performance"))) throw Error("Select one execution mode");
const perf = process.argv.includes("--performance");
if (perf && (quick || process.platform !== "linux")) throw Error("Use Linux full mode for k6");
const stamp = Date.now();
const dir = resolve("test-results", String(stamp));
mkdirSync(dir, { recursive: true });
const write = (name, content) => writeFileSync(resolve(dir, name), content);
const revision = execFileSync("git", ["rev-parse", "HEAD"], {encoding:"utf8"}).trim();
const suites = {};
const env = { ...process.env, PA5_RESULTS: dir, COMPOSE_PROJECT_NAME: "pa5demo" + stamp, PORTAL67_SEED_DEMO: "1" };
const password = env.PA5_PASSWORD;
delete env.PA5_PASSWORD;
if (local) env.BACKEND_URL = "http://127.0.0.1:8080";
if (!quick && (!password || !env.NODE_PATH)) throw Error("Use the run-all wrapper with a local seed password");
if (!quick && Object.keys(env).some(k=>/^(COMPOSE_FILE|GATEWAY_URL|GATEWAY_PORT|FRONTEND_PORT|DATABASE_URL|.*_DATABASE_URL|PORTAL67_REDIS_URL|PERF_.*CONTAINER)$/.test(k))) {
  throw Error("Remove external database, port, Compose and performance overrides before the disposable run");
}
env.COMPOSE_DISABLE_ENV_FILE = "1";
function run(name, command, args, options = {}) {
  const start = Date.now();
  const login = ["api", "browser", "system"].includes(name);
  const child = spawnSync(command, args, { encoding:"utf8", maxBuffer: 64*1024*1024,
    timeout: 1200000, env: login ? {...env, PA5_PASSWORD: password} : env, ...options });
  let log = [child.stdout, child.stderr, child.error?.message].filter(Boolean).join("\n");
  log = log.replace(/(postgres(?:ql)?:\/\/[^:\s]+:)[^@\s]+@/gi,"$1[redacted]@");
  if (password) log = log.replaceAll(password, "[redacted]");
  log = log.replace(/Bearer [\w.-]+/gi,"Bearer [redacted]").replace(/eyJ[\w-]+\.[\w-]+\.[\w-]+/g,"[JWT]");
  write(name+".log", log);
  const ms = Date.now() - start;
  const ok = child.status === 0 && (name !== "startup" || ms <= 60000)
    && (name !== "go" || !/--- SKIP:/.test(log))
    && (name !== "coverage" || Number(log.match(/total:.*?([\d.]+)%/)?.[1]) >= 70);
  suites[name] = { result:ok ? "PASS" : "FAIL", ms, exit:child.status };
  console.log(name, suites[name].result, ms+"ms");
  return child.status === 0;
}
const node = (name,file) => run(name,process.execPath,["--test","tests/pa5/"+file]);
function exercise() {
  env.PA5_RUN_ID = String(stamp);
  env.PA5_DEMO_WRITES = "1";
  node("api","student-api.test.mjs");
  node("browser","role-browser.test.cjs");
  node("system","system.test.cjs");
  run("lighthouse",process.execPath,["tests/pa5/lighthouse.cjs"]);
  if (local && process.argv.includes("--load")) {
    for (const sustained of ["0","1"]) run("reads-"+sustained,"k6",["run","--quiet","-e","SUSTAINED="+sustained,"--summary-export",resolve(dir,"reads-"+sustained+".json"),"tests/k6/load-latency.js"]);
  }
}
const compose = (name,...args) => run(name,"docker",["compose",...args]);
const testStack = ["-p","pa5go"+stamp,"-f","tests/pa5/compose.go.yaml"];
try {
  node("grades","grades.test.mjs");
  const npm = process.platform === "win32" ? ["cmd.exe", "/d", "/c", "npm.cmd"] : ["npm"];
  for (const task of ["test","check","build"]) {
    run(task==="test"?"frontend":task,npm[0],[...npm.slice(1),"run",task],{cwd:"src/frontend"});
  }
  if (local) {
    if (suites.build.result !== "PASS") throw Error("Frontend build failed");
    const { localStack } = await import("./local.mjs");
    await localStack({ env, run, exercise });
  } else if (!quick && run("engine","docker",["info","--format","{{.ServerVersion}}"],{timeout:30000})) {
    try { compose("go", ...testStack,"up","--exit-code-from","suite"); }
    finally { compose("go-cleanup", ...testStack,"down","-v"); }
    try {
      const list = execFileSync("docker",["compose","config","--services"],{env,encoding:"utf8"}).trim().split(/\s+/);
      const built = list.filter(s=>!["db","redis-v2"].includes(s)).every(s=>compose("build-"+s,"build",s));
      if (built && compose("startup","up","--no-build","-d","--wait","--wait-timeout","180")) {
        if (!run("ready",process.execPath,["-e","fetch('http://127.0.0.1:3000/login').then(r=>{if(!r.ok)process.exit(1)})"])) throw Error("Frontend unavailable");
        exercise();
        if (perf) {
          run("health","bash",["tests/k6/service-health.sh"]);
          for (const sustained of ["0","1"]) run("reads-"+sustained,"k6",["run","-e","SUSTAINED="+sustained,"--summary-export",resolve(dir,"reads-"+sustained+".json"),"tests/k6/load-latency.js"]);
          if (existsSync("perf-results")) throw Error("Move existing perf-results before running performance tests");
          if (run("registration","bash",["tests/k6/run-registration.sh"])) run("isolation","bash",["tests/k6/run-isolation.sh"]);
          if (existsSync("perf-results")) cpSync("perf-results",resolve(dir,"perf-results"),{recursive:true});
        }
      }
    } finally { compose("cleanup","down","-v"); }
  }
} catch (error) {
  suites.runner = {result:"FAIL"};
  write("runner.log",error.message.replace(/(postgres(?:ql)?:\/\/[^:\s]+:)[^@\s]+@/gi,"$1[redacted]@"));
}
const rows = readFileSync("docs/test/traceability-matrix.md","utf8").split(/\r?\n/).filter(l=>l.startsWith("| TC-")).map(l=>{
  const [,id,requirement,sources,expected] = l.split("|").map(v=>v.trim());
  const perfLogs = {"TC-36":["reads-0","reads-1","registration"],"TC-37":["isolation"],"TC-45":["health"]};
  const logs = sources.split(", ").flatMap(s=>s==="performance"?perfLogs[id]:[s]).filter(s=>suites[s]).map(s=>s+".log");
  return {id, requirement, expected, status:id==="TC-40"?"BLOCKED":logs.length?"REVIEW":"NOT RUN", evidence:logs.join(" "), actual:"", issue:""};
});
if (rows.length!==45 || new Set(rows.map(r=>r.id)).size!==45) throw Error("Invalid PA04 catalog");
const quote = v=>'"'+v.replaceAll('"','""')+'"';
const escape = s=>s.replaceAll("&","&amp;").replaceAll("<","&lt;").replaceAll(">","&gt;");
write("cases.csv",[Object.keys(rows[0]),...rows.map(Object.values)].map(row=>row.map(quote).join(",")).join("\r\n"));
write("summary.json", JSON.stringify({revision,started:new Date(stamp),platform:process.platform,node:process.version,quick,local,perf,suites,rows},null,2));
write("report.html",'<!DOCTYPE html><meta charset="utf-8"><title>PA5 results</title><h1>PA5 suite results</h1>'+revision+
  '<p>REVIEW indicates candidate logs only. Record observed values and verdicts in cases.csv.</p>'+
  Object.entries(suites).map(([name,s])=>'<p><a href="'+name+'.log">'+name+'</a> '+s.result+' '+(s.ms??0)+' ms</p>').join("")+
  rows.map(row=>'<p>'+row.id+' '+row.status+' '+escape(row.expected)+'</p>').join(""));
console.log(dir);
if (process.platform==="win32") {
  const archive = spawnSync("powershell.exe",["-NoProfile","-Command",'Compress-Archive -LiteralPath $env:PA5_RESULTS -DestinationPath ($env:PA5_RESULTS + ".zip")'],{env});
  if (archive.status!==0) process.exitCode=1;
} else if (spawnSync("tar",["-czf",dir+".tar.gz","-C",dir,"."]).status!==0) process.exitCode=1;
if (Object.values(suites).some(s=>s.result==="FAIL")) process.exitCode=1;
