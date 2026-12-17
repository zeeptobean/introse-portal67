import http from "k6/http";
import { check } from "k6";

export const options = {
  scenarios: {
    sustained_reads: {
      executor: "shared-iterations",
      vus: 20,
      iterations: 1000,
      maxDuration: "60s",
    },
  },
  thresholds: {
    http_req_duration: ["p(95)<300"],
    http_req_failed: ["rate<0.01"],
  },
};

const BASE = __ENV.GATEWAY_URL || "http://127.0.0.1:8080";

export default function () {
  const res = http.get(`${BASE}/api/terms`);
  check(res, { "status 200": (r) => r.status === 200 });
}
