import http from "k6/http";
import { check } from "k6";

export const options = {
  scenarios: {
    registration_load: {
      executor: "constant-vus",
      vus: 30,
      duration: "15s",
      exec: "saturateRegistration",
    },
    grades_and_affairs: {
      executor: "constant-vus",
      vus: 5,
      duration: "15s",
      exec: "verifyIsolatedServices",
    },
  },
  thresholds: {
    "checks{scenario:grades_and_affairs}": ["rate==1"],
    "http_req_failed{scenario:grades_and_affairs}": ["rate==0"],
  },
};

const BASE = __ENV.GATEWAY_URL || "http://127.0.0.1:8080";
const SECTION_ID = String(__ENV.SECTION_ID || "1");
const expectedEnrollStatuses = http.expectedStatuses(200, 201, 409);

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

export function saturateRegistration(data) {
  http.get(`${BASE}/api/registration/sections`, { cookies: { session: data.cookie } });
  http.post(
    `${BASE}/api/registration/enrollments`,
    JSON.stringify({ section_id: SECTION_ID }),
    {
      headers: { "Content-Type": "application/json" },
      cookies: { session: data.cookie },
      responseCallback: expectedEnrollStatuses,
    },
  );
}

export function verifyIsolatedServices(data) {
  const results = http.get(`${BASE}/api/grades/me/results`, {
    cookies: { session: data.cookie },
  });
  const docs = http.get(`${BASE}/api/affairs/document-requests`, {
    cookies: { session: data.cookie },
  });
  check(results, { "grades results 200": (r) => r.status === 200 });
  check(docs, { "document requests 200": (r) => r.status === 200 });
}
