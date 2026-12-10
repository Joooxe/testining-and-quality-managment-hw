import http from 'k6/http';
import { check } from 'k6';

const baseUrl = 'http://127.0.0.1:3333';
const jsonHeaders = { 'Content-Type': 'application/json' };

function capacityStages(rates) {
    const stages = [{ duration: '25s', target: rates[0] }];

    for (const rate of rates.slice(1)) {
        stages.push({ duration: '1s', target: rate });
        stages.push({ duration: '25s', target: rate });
    }

    return stages;
}

export const options = {
    scenarios: {
        read: {
            executor: 'ramping-arrival-rate',
            exec: 'readQuotesAndRatings',
            startRate: 4,
            timeUnit: '1s',
            stages: capacityStages([4, 80, 100, 120, 140]),
            preAllocatedVUs: 20,
            maxVUs: 80,
        },
        write: {
            executor: 'ramping-arrival-rate',
            exec: 'writePizzaRating',
            startRate: 1,
            timeUnit: '1s',
            stages: capacityStages([1, 20, 25, 30, 35]),
            preAllocatedVUs: 10,
            maxVUs: 80,
        },
    },
    thresholds: {
        http_req_duration: ['p(95)<150', 'p(99)<300'],
        http_req_failed: ['rate<0.01'],
        checks: ['rate>0.99'],
    },
    summaryTrendStats: ['avg', 'med', 'p(95)', 'p(99)', 'max'],
};

export function setup() {
    const credentials = JSON.stringify({
        username: `jooxeek${randomInt(100000, 999999)}`,
        password: 'testfrfr123',
    });

    const registration = http.post(`${baseUrl}/api/users`, credentials, {
        headers: jsonHeaders,
        tags: { name: 'register' },
    });
    const registered = check(registration, {
        'register: status 201': (r) => r.status === 201,
        'register: positive integer id': (r) => {
            const id = r.json('id');
            return Number.isInteger(id) && id > 0;
        },
        'register: correct username': (r) => r.json('username') === JSON.parse(credentials).username,
    });

    if (!registered) {
        throw new Error(`Registration check failed (HTTP ${registration.status})`);
    }

    const login = http.post(`${baseUrl}/api/users/token/login`, credentials, {
        headers: jsonHeaders,
        tags: { name: 'login' },
    });
    const loggedIn = check(login, {
        'login: status 200': (r) => r.status === 200,
        'login: non-empty token': (r) => {
            const token = r.json('token');
            return typeof token === 'string' && token.length > 0;
        },
    });

    if (!loggedIn) {
        throw new Error(`Login check failed (HTTP ${login.status})`);
    }

    return { token: login.json('token') };
}

function randomInt(min, max) {
    return Math.floor(Math.random() * (max - min + 1)) + min;
}

function authParams(token, name) {
    return {
        headers: { ...jsonHeaders, Authorization: `Token ${token}` },
        tags: { name },
    };
}

export function readQuotesAndRatings(data) {
    const quotes = http.get(`${baseUrl}/api/quotes`, { tags: { name: 'get_quotes' } });
    check(quotes, {
        'get quotes: status 200': (r) => r.status === 200,
        'get quotes: non-empty array': (r) => {
            const items = r.json('quotes');
            return Array.isArray(items) && items.length > 0;
        },
    });

    const ratings = http.get(`${baseUrl}/api/ratings`, authParams(data.token, 'get_ratings'));
    check(ratings, {
        'get ratings: status 200': (r) => r.status === 200,
        'get ratings: array': (r) => Array.isArray(r.json('ratings')),
    });
}

export function writePizzaRating(data) {
    const pizzaBody = JSON.stringify({
        maxCaloriesPerSlice: randomInt(400, 1200),
        mustBeVegetarian: Math.random() < 0.5,
        minNumberOfToppings: 2,
        maxNumberOfToppings: randomInt(2, 6),
    });

    const pizza = http.post(`${baseUrl}/api/pizza`, pizzaBody, authParams(data.token, 'create_pizza'));
    const pizzaOk = check(pizza, {
        'create pizza: status 200': (r) => r.status === 200,
        'create pizza: positive integer id': (r) => {
            const id = r.json('pizza.id');
            return Number.isInteger(id) && id > 0;
        },
    });

    if (!pizzaOk) return;

    const pizzaId = pizza.json('pizza.id');
    const stars = randomInt(1, 5);
    const ratingBody = JSON.stringify({ pizza_id: pizzaId, stars });
    const rating = http.post(`${baseUrl}/api/ratings`, ratingBody, authParams(data.token, 'create_rating'));

    check(rating, {
        'create rating: status 201': (r) => r.status === 201,
        'create rating: correct pizza id': (r) => r.json('pizza_id') === pizzaId,
        'create rating: correct stars': (r) => r.json('stars') === stars,
    });
}