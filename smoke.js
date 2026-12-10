import http from 'k6/http';
import { check } from 'k6';

export default function () {
  const response = http.get('http://127.0.0.1:3333/api/quotes');

  check(response, {
    'GET /api/quotes returns 200': (r) => r.status === 200,
    'quotes is a non-empty array': (r) => {
      const quotes = r.json('quotes');
      return Array.isArray(quotes) && quotes.length > 0;
    },
  });
}