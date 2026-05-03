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

const FAKE_OWNER_ID = "4eae643f-ac82-4bbf-80e3-d5be8eba73dd";

export default function () {
  const uniqueSuffix = `${__VU}-${__ITER}-${Date.now()}`;

  const payload = JSON.stringify({
    owner_id: FAKE_OWNER_ID,
    name: `Invalid Library ${uniqueSuffix}`,
    description: `Should not be created`,
    is_private: false,
  });

  const params = {
    headers: {
      "Content-Type": "application/json",
    },
  };

  const res = http.post(`${BASE_URL}/api/v1/libraries/create`, payload, params);

  check(res, {
    "business logic ok": (r) => r.status === 400,
    "code is 400": (r) => {
      try {
        return r.json("code") === 400;
      } catch {
        return false;
      }
    },
    "no 500 errors": (r) => r.status < 500,
  });
}
