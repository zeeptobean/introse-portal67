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
};

const BASE = __ENV.GATEWAY_URL || "http://127.0.0.1:8080";
const SECTION_ID = Number(__ENV.SECTION_ID || 1);

export default function () {
  const login = http.post(
    `${BASE}/api/auth/login`,
    JSON.stringify({ email: "student1@portal67.test", password: "portal67" }),
    { headers: { "Content-Type": "application/json" } },
  );
  if (login.status !== 200) return;

  const res = http.post(
    `${BASE}/api/enrollments`,
    JSON.stringify({ section_id: SECTION_ID }),
    { headers: { "Content-Type": "application/json" } },
  );
  if (res.status === 200 || res.status === 201) enrolled.add(1);
  if (res.status === 409) rejected.add(1);
  check(res, { "status is 200/201 or 409": (r) => r.status === 200 || r.status === 201 || r.status === 409 });
}
