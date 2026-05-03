import { check } from "k6";
import http from "k6/http";

export const options = {
  vus: 100,
  iterations: 1000,

  thresholds: {
    http_req_duration: ["p(95)<200"],
    checks: ["rate>0.99"],
  },
};

const BASE_URL = "http://localhost:8080";

export default function () {
  const payload = JSON.stringify({
    email: "load-test-duplicate@test.com",
    name: "Load Test User",
  });

  const params = {
    headers: {
      "Content-Type": "application/json",
    },
  };

  const res = http.post(`${BASE_URL}/api/v1/users/create`, payload, params);

  check(res, {
    "business logic ok": (r) => r.status === 200 || r.status === 400,
    "no 500 errors": (r) => r.status < 500,
  });
}
