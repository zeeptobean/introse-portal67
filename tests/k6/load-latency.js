import http from "k6/http";
import { check } from "k6";

export const options = {
  scenarios: {
    sustained_reads: {
      executor: "shared-iterations",
      vus: 100,
      iterations: 1000,
      maxDuration: "60s",
    },
  },
  thresholds: {
    http_req_duration: ["p(95)<300", "p(99)<800"],
    http_req_failed: ["rate<0.01"],
  },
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
  const res = http.get(`${BASE}/api/academic/terms`, {
    headers: { Authorization: data.authorization },
  });
  check(res, { "status 200": (r) => r.status === 200 });
}
