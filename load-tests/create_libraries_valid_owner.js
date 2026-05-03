import { check } from "k6";
import http from "k6/http";

export const options = {
  vus: 100,
  iterations: 1000,

  thresholds: {
    http_req_duration: ["p(95)<200"],
    http_req_failed: ["rate==0"],
  },
};

const BASE_URL = "http://localhost:8080";
const OWNER_ID = "4eae643f-ac81-4bbf-80e3-d5be8eba73dd";

export default function () {
  const uniqueSuffix = `${__VU}-${__ITER}-${Date.now()}`;

  const payload = JSON.stringify({
    owner_id: OWNER_ID,
    name: `Load Test Library ${uniqueSuffix}`,
    description: `Created by k6 ${uniqueSuffix}`,
    is_private: false,
  });

  const params = {
    headers: {
      "Content-Type": "application/json",
    },
  };

  const res = http.post(`${BASE_URL}/api/v1/libraries/create`, payload, params);

  check(res, {
    "status is 200": (r) => r.status === 200,
    "code is 0": (r) => {
      try {
        return r.json("code") === 0;
      } catch {
        return false;
      }
    },
    "no 500 errors": (r) => r.status < 500,
  });
}
