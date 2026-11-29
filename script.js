import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '10s', target: 50 },  // ramp up to 50 VUs
    { duration: '50s', target: 100 }, // ramp up to 100 VUs
    { duration: '10s', target: 0 },   // ramp down to 0 VUs
  ],
  thresholds: {
    http_req_duration: ['p(95)<100'], // 95% of requests must finish under 100ms
    http_req_failed: ['rate==0'],     // error rate must be 0%
    checks: ['rate==1'],              // all checks must pass
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  const payload = JSON.stringify({
    email: 'argon@gmail.com',
    password: 'hashedargon',
  });

  const params = {
    headers: { 'Content-Type': 'application/json' },
  };

  const res = http.post(`${BASE_URL}/api/login`, payload, params);

  check(res, {
    'status is 200': (r) => r.status === 200,
    'response time < 100ms': (r) => r.timings.duration < 100,
  });

  // sleep(1);
}
