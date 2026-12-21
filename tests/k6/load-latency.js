import http from "k6/http";
import { check } from "k6";

const sustained = __ENV.SUSTAINED === "1";
const latency = ["p(95)<=300", "p(99)<=800"];
export const options = {
  scenarios: {
    reads: sustained
      ? { executor: "constant-arrival-rate", rate: 55, timeUnit: "1s", duration: "3m",
          preAllocatedVUs: 60, maxVUs: 150 }
      : { executor: "shared-iterations", vus: 100, iterations: 1000, maxDuration: "60s" },
  },
  thresholds: {
    "http_req_failed{scenario:reads}": ["rate<0.001"],
    "checks{scenario:reads}": ["rate>0.999"],
    "http_req_duration{endpoint:sections}": latency,
    "http_req_duration{endpoint:grades}": latency,
    "http_reqs{scenario:reads}": sustained ? ["rate>=100", "count>=18000"] : ["count==2000"],
    ...(sustained ? { dropped_iterations: ["count==0"] } : {}),
  },
  summaryTrendStats: ["avg", "min", "med", "max", "p(95)", "p(99)"],
};

const BASE = __ENV.GATEWAY_URL || "http://127.0.0.1:8080";

export function setup() {
  const res = http.post(
    `${BASE}/api/auth/login`,
    JSON.stringify({ identifier: "24120001", password: "portal67" }),
    { headers: { "Content-Type": "application/json" } },
  );
  if (res.status !== 200 || !res.json("access_token")) {
    throw new Error(`setup login failed with status ${res.status}`);
  }
  // Access tokens last 15 minutes, longer than any scenario here.
  return { authorization: `Bearer ${res.json("access_token")}` };
}

export default function (data) {
  for (const [endpoint, path] of [["sections", "/api/registration/sections"], ["grades", "/api/grades/mine"]]) {
    const res = http.get(BASE + path, {
      headers: { Authorization: data.authorization },
      tags: { endpoint },
    });
    check(res, { [endpoint + " status 200"]: (r) => r.status === 200 });
  }
}
