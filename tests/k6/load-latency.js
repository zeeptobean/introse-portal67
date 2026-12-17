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
    JSON.stringify({ email: "student1@portal67.test", password: "portal67" }),
    { headers: { "Content-Type": "application/json" } },
  );
  if (res.status !== 200 || !res.cookies.session || !res.cookies.session.length) {
    throw new Error(`setup login failed with status ${res.status}`);
  }
  return { cookie: res.cookies.session[0].value };
}

export default function (data) {
  const res = http.get(`${BASE}/api/academic/terms`, {
    cookies: { session: data.cookie },
  });
  check(res, { "status 200": (r) => r.status === 200 });
}
