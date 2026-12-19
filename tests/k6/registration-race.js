import http from "k6/http";
import { check, fail, sleep } from "k6";
import exec from "k6/execution";
import { Counter, Trend } from "k6/metrics";

const cases = {
  last: { vus: 50, committed: 1 },
  full: { vus: 50, committed: 0 },
  writes: { vus: 100, committed: 100 },
};
const mode = __ENV.RACE_CASE || "last";
const scenario = cases[mode];
if (!scenario || !__ENV.SECTION_ID || !__ENV.RACE_RUN) {
  throw new Error("Set RACE_CASE (last, full, writes), SECTION_ID and RACE_RUN for a fresh fixture.");
}

const accepted = new Counter("registration_accepted");
const capacityRejected = new Counter("registration_capacity_rejected");
const committed = new Counter("registration_committed");
const commitTime = new Trend("registration_commit_ms", true);
const expectedWrite = http.expectedStatuses(202, 409);

export const options = {
  setupTimeout: "2m",
  scenarios: {
    registration: {
      executor: "per-vu-iterations",
      vus: scenario.vus,
      iterations: 1,
      maxDuration: "45s",
    },
  },
  thresholds: {
    checks: ["rate==1"],
    registration_accepted: [`count==${scenario.committed}`],
    registration_capacity_rejected: [`count==${scenario.vus - scenario.committed}`],
    registration_committed: [`count==${scenario.committed}`],
    "http_req_duration{phase:write}": ["p(95)<=300", "max<=800"],
    "http_req_failed{phase:write}": ["rate==0"],
  },
  summaryTrendStats: ["avg", "min", "med", "max", "p(95)", "p(99)"],
};

const base = __ENV.GATEWAY_URL || "http://127.0.0.1:8080";
const sectionID = __ENV.SECTION_ID;
const runnerSubnet = Array.from(__ENV.RACE_RUN).reduce(
  (hash, character) => (hash * 31 + character.charCodeAt(0)) % 512, 0,
);

function login(index) {
  const res = http.post(
    `${base}/api/auth/login`,
    JSON.stringify({ identifier: String(99000000 + index), password: "portal67" }),
    {
      headers: {
        "Content-Type": "application/json",
        // The disposable benchmark gateway trusts its local runner.
        "X-Forwarded-For": `198.${18 + (runnerSubnet >> 8)}.${runnerSubnet % 256}.${index}`,
      },
      tags: { phase: "setup" },
    },
  );
  if (res.status !== 200 || !res.json("access_token")) {
    fail(`fixture login ${index} failed with HTTP ${res.status}`);
  }
  return `Bearer ${res.json("access_token")}`;
}

function register(authorization, key, phase) {
  return http.post(
    `${base}/api/registration/sections/register`,
    JSON.stringify({ section_id: sectionID, idempotency_key: key }),
    {
      headers: { "Content-Type": "application/json", Authorization: authorization },
      responseCallback: expectedWrite,
      tags: { phase },
    },
  );
}

function awaitOperation(authorization, id) {
  const deadline = Date.now() + 20000;
  while (Date.now() < deadline) {
    const response = http.get(`${base}/api/registration/operations/${id}`, {
      headers: { Authorization: authorization },
      tags: { phase: "poll" },
    });
    if (response.status !== 200) return null;
    const operation = response.json();
    if (operation.status !== "PENDING") return operation;
    sleep(0.1);
  }
  return null;
}

export function setup() {
  if (mode === "full") {
    const authorization = login(101);
    const res = register(authorization, `perf-${__ENV.RACE_RUN}-full-fixture`, "setup");
    const op = res.status === 202 && awaitOperation(authorization, res.json("operation_id"));
    if (!op || op.status !== "COMMITTED" || !op.enrollment) {
      fail("could not commit the enrollment that fills the full-section fixture");
    }
  }
  const tokens = [];
  for (let i = 1; i <= scenario.vus; i++) tokens.push(login(i));
  return { tokens };
}

export default function (data) {
  const student = exec.vu.idInTest;
  const authorization = data.tokens[student - 1];
  const started = Date.now();
  const res = register(authorization, `perf-${__ENV.RACE_RUN}-${mode}-${student}`, "write");
  const acceptedResponse = res.status === 202;
  const capacityResponse = res.status === 409 && res.json("code") === "SECTION_CAPACITY_EXCEEDED";
  accepted.add(acceptedResponse ? 1 : 0);
  capacityRejected.add(capacityResponse ? 1 : 0);
  check(res, { "accepted or refused by hard capacity": () => acceptedResponse || capacityResponse });
  let committedResult = false;
  if (acceptedResponse) {
    const id = res.json("operation_id");
    const op = id && awaitOperation(authorization, id);
    committedResult = !!op && op.status === "COMMITTED" && op.enrollment?.section_id === sectionID;
    check(op, { "accepted operation committed the requested enrollment": () => committedResult });
    if (committedResult) commitTime.add(Date.now() - started);
  }
  committed.add(committedResult ? 1 : 0);
}
