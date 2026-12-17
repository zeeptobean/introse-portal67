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

function loginSession(email) {
  const res = http.post(
    `${BASE}/api/auth/login`,
    JSON.stringify({ email, password: "portal67" }),
    { headers: { "Content-Type": "application/json" } },
  );
  if (res.status !== 200 || !res.cookies.session || !res.cookies.session.length) {
    throw new Error(`setup login failed for ${email} with status ${res.status}`);
  }
  return res.cookies.session[0].value;
}

export function setup() {
  return {
    cookies: [
      loginSession("student1@portal67.test"),
      loginSession("student2@portal67.test"),
    ],
  };
}

export default function (data) {
  const session = data.cookies[(__VU - 1) % data.cookies.length];
  const res = http.post(
    `${BASE}/api/registration/enrollments`,
    JSON.stringify({ section_id: SECTION_ID }),
    {
      headers: { "Content-Type": "application/json" },
      cookies: { session },
    },
  );
  if (res.status === 200 || res.status === 201) enrolled.add(1);
  if (res.status === 409) rejected.add(1);
  check(res, { "status is 200/201 or 409": (r) => r.status === 200 || r.status === 201 || r.status === 409 });
}
