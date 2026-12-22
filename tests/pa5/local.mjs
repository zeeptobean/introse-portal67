import { execFileSync, spawn } from "node:child_process";
import { mkdtempSync, writeFileSync, rmSync, openSync, closeSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { randomBytes } from "node:crypto";
import { createServer, connect } from "node:net";
import { setTimeout as delay } from "node:timers/promises";

const host = "127.0.0.1";
const portFree = port => new Promise((ok, fail) => {
  const server = createServer();
  server.once("error", fail).listen(port, host, () => server.close(ok));
});
async function ready(probe, children) {
  for (let i=0;i<100;i++) {
    for (const child of children) if (child.failure || child.exitCode !== null) throw child.failure || Error(child.spawnfile+" exited early");
    try { if (await probe()) return; } catch {}
    await delay(250);
  }
  throw Error("Local service readiness timeout");
}
export async function localStack({ env, run, exercise }) {
  for (const port of [3000,8080,8081,8082,8083,8084,8085,8086,56521,56522]) await portFree(port);
  const cwd = resolve("src/backend");
  const temp = mkdtempSync(join(tmpdir(),"portal67-"));
  const pg = join(temp,"pg");
  const children = [];
  let started = false;
  const exec = (bin,args,extra={}) => execFileSync(bin,args,{cwd,env,encoding:"utf8",windowsHide:true,timeout:180000,...extra});
  function start(bin,args,vars={},folder=cwd) {
    const fd=openSync(join(temp,"services.log"),"a");
    const child=spawn(bin,args,{cwd:folder,env:{...env,...vars},windowsHide:true,stdio:["ignore",fd,fd]});
    closeSync(fd);
    child.on("error",e=>{child.failure=e;});
    children.push(child);
  }
  const secret = () => randomBytes(18).toString("hex");
  const password = secret();
  const db = (user,pw) => "postgres://"+user+":"+pw+"@127.0.0.1:56521/postgres?sslmode=disable";
  const admin = db("postgres",password);
  const redis = "redis://127.0.0.1:56522";
  const exe = name => join(temp,name+(process.platform==="win32"?".exe":""));
  const services=["gateway","identity","academic","affairs","notification","registration","grades"];
  try {
    writeFileSync(join(temp,"pw"),password+"\n",{mode:0o600});
    exec("initdb",["-D",pg,"-U","postgres","--auth=scram-sha-256","--pwfile="+join(temp,"pw"),"--encoding=UTF8","--locale=C"]);
    // The background postgres process must not inherit the runner's output pipes.
    exec("pg_ctl",["-D",pg,"-l",join(temp,"postgres.log"),"-o","-p 56521 -h 127.0.0.1","-w","start"],{stdio:"ignore"});
    started=true;
    start("redis-server",["--bind",host,"--port","56522","--appendonly","no"],{},temp);
    await ready(()=>new Promise(ok=>{
      const client=connect(56522,host,()=>{client.destroy();ok(true);});
      client.on("error",()=>ok(false));
    }),children);
    const profile=join(temp,"coverage.out");
    const goEnv={...env,PORTAL67_TEST_DATABASE_URL:admin,PORTAL67_SPLIT_TEST_ADMIN_URL:admin,PORTAL67_TEST_REDIS_URL:redis+"/0"};
    run("go","go",["test","-p=1","-tags=pa5","-count=1","-v","-coverprofile="+profile,"-coverpkg=./internal/auth,./internal/academics,./internal/documents,./internal/gateway,./internal/service","./..."],{cwd,env:goEnv});
    run("coverage","go",["tool","cover","-func="+profile],{cwd});
    run("coverage-html","go",["tool","cover","-html="+profile,"-o",join(env.PA5_RESULTS,"coverage.html")],{cwd});
    run("vet","go",["vet","-p=1","./..."],{cwd});
    if (!run("binaries","go",["build","-p=1","-o",temp,"./cmd/..."],{cwd})) throw Error("Go build failed");
    const urls={}, credentials={};
    for(const [i,name] of services.entries()) if(i) {
      urls[name.toUpperCase()+"_URL"]="http://"+host+":"+(8080+i);
      credentials[name.toUpperCase()+"_DATABASE_URL"]=db("portal67_"+name,secret());
    }
    exec(exe("portalctl"),["migrate"],{env:{...env,...credentials,PORTAL67_ADMIN_DATABASE_URL:admin}});
    const keys=Object.fromEntries(exec(exe("portalctl"),["keygen"]).trim().split(/\r?\n/).map(line=>[line.slice(0,line.indexOf("=")),line.slice(line.indexOf("=")+1)]));
    for(const [i,name] of services.entries()) {
      start(exe(i?name+"-service":name),[],{...urls,JWT_PUBLIC_KEYS:keys.JWT_PUBLIC_KEYS,
        JWT_SIGNING_KEY:i===1?keys.JWT_SIGNING_KEY:"",DATABASE_URL:credentials[name.toUpperCase()+"_DATABASE_URL"]||"",
        SERVICE_ADDR:host+":"+(8080+i),REDIS_URL:redis+"/1",REDIS_KEY_PREFIX:"pa5demo",
        TRUSTED_PROXY_CIDRS:i?"127.0.0.1/32":"",CORS_ALLOWED_ORIGINS:"http://127.0.0.1:3000"});
    }
    start(process.execPath,["build/index.js"],{HOST:host,PORT:"3000",ORIGIN:"http://127.0.0.1:3000"},resolve("src/frontend"));
    for (const path of ["8080/api/ready","3000/login"]) await ready(async()=> (await fetch("http://"+host+":"+path,{signal:AbortSignal.timeout(1500)})).ok,children);
    run("health",process.execPath,["tests/pa5/health.mjs"]);
    exercise();
  } finally {
    for(const child of children.reverse()) if(child.pid && child.exitCode===null) child.kill();
    await delay(750);
    if(started) exec("pg_ctl",["-D",pg,"stop","-m","fast"]);
    rmSync(temp,{recursive:true,force:true,maxRetries:5,retryDelay:300});
  }
}
