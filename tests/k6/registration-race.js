import http from "k6/http";
import { check } from "k6";
import { Counter } from "k6/metrics";

const enrolled = new Counter("enrolled_200_201");
const rejected = new Counter("rejected_409");

export const options = {
  scenarios: {
    race_last_seat: {
      executor: "per-vu-iterations",
      vus: 50,
      iterations: 1,
      maxDuration: "30s",
    },
  },
  thresholds: {
    checks: ["rate==1"],
    enrolled_200_201: ["count==1"],
  },
};

const BASE = __ENV.GATEWAY_URL || "http://127.0.0.1:8080";
const SECTION_ID = String(__ENV.SECTION_ID || "1");

function loginToken(identifier) {
  const res = http.post(
    `${BASE}/api/auth/login`,
    JSON.stringify({ identifier, password: "portal67" }),
    { headers: { "Content-Type": "application/json" } },
  );
  if (res.status !== 200 || !res.json("access_token")) {
    throw new Error(`setup login failed for ${identifier} with status ${res.status}`);
  }
  return `Bearer ${res.json("access_token")}`;
}

export function setup() {
  return {
    tokens: [
      loginToken("24120001"),
      loginToken("24120002"),
    ],
  };
}

export default function (data) {
  const authorization = data.tokens[(__VU - 1) % data.tokens.length];
  const res = http.post(
    `${BASE}/api/registration/enrollments`,
    JSON.stringify({ section_id: SECTION_ID }),
    {
      headers: { "Content-Type": "application/json", Authorization: authorization },
    },
  );
  if (res.status === 200 || res.status === 201) enrolled.add(1);
  if (res.status === 409) rejected.add(1);
  check(res, { "status is 200/201 or 409": (r) => r.status === 200 || r.status === 201 || r.status === 409 });
}
