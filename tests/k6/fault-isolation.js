import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  scenarios: {
    registration_load: {
      executor: "constant-vus",
      vus: 60,
      duration: "25s",
      exec: "saturateRegistration",
    },
    grades_and_affairs: {
      executor: "constant-vus",
      vus: 5,
      startTime: "3s",
      duration: "20s",
      exec: "verifyIsolatedServices",
    },
  },
  thresholds: {
    "iterations{scenario:grades_and_affairs}": ["count>=50"],
    "checks{scenario:grades_and_affairs}": ["rate==1"],
    "http_req_failed{scenario:grades_and_affairs}": ["rate==0"],
  },
};

const BASE = __ENV.GATEWAY_URL || "http://127.0.0.1:8080";
const SECTION_ID = String(__ENV.SECTION_ID || "1");
const expectedEnrollStatuses = http.expectedStatuses(202, 409);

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

export function saturateRegistration(data) {
  http.get(`${BASE}/api/registration/sections`, { headers: { Authorization: data.authorization } });
  http.post(
    `${BASE}/api/registration/sections/register`,
    JSON.stringify({ section_id: SECTION_ID, idempotency_key: `load-${__VU}-${__ITER}` }),
    {
      headers: { "Content-Type": "application/json", Authorization: data.authorization },
      responseCallback: expectedEnrollStatuses,
    },
  );
}

export function verifyIsolatedServices(data) {
  const results = http.get(`${BASE}/api/grades/mine`, {
    headers: { Authorization: data.authorization },
  });
  const docs = http.post(`${BASE}/api/affairs/requests`,
    JSON.stringify({ request_type_code: "ENROLLMENT_VERIFICATION", purpose: `Isolation test ${__VU}-${__ITER}` }),
    { headers: { "Content-Type": "application/json", Authorization: data.authorization } },
  );
  check(results, { "grades results 200": (r) => r.status === 200 });
  check(docs, { "request created": (r) => r.status === 201 });
  sleep(0.5);
}
