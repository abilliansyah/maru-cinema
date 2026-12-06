import { describe, it, beforeEach, afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { APIError, auth, watchlist } from '../api.js';

function makeJwt(payload) {
  const header = Buffer.from(JSON.stringify({ alg: 'HS256', typ: 'JWT' })).toString('base64url');
  const body = Buffer.from(JSON.stringify(payload)).toString('base64url');
  return `${header}.${body}.signature`;
}

describe('APIError', () => {
  it('creates an APIError instance with status and data', () => {
    const err = new APIError('Not Found', 404, { detail: 'Film not found' });
    assert.equal(err.name, 'APIError');
    assert.equal(err.message, 'Not Found');
    assert.equal(err.status, 404);
    assert.deepEqual(err.data, { detail: 'Film not found' });
    assert.ok(err instanceof Error);
  });

  it('handles default error properties cleanly', () => {
    const err = new APIError('Internal Error', 500, null);
    assert.equal(err.status, 500);
    assert.equal(err.data, null);
  });
});

describe('auth.isAuthenticated and 401 handling', () => {
  let originalWindow;
  let originalLocalStorage;
  let originalFetch;
  let store;
  let dispatchedEvents;

  beforeEach(() => {
    originalWindow = global.window;
    originalLocalStorage = global.localStorage;
    originalFetch = global.fetch;

    store = new Map();
    dispatchedEvents = [];

    global.localStorage = {
      getItem: (key) => (store.has(key) ? store.get(key) : null),
      setItem: (key, value) => store.set(key, String(value)),
      removeItem: (key) => store.delete(key),
    };

    global.window = {
      dispatchEvent: (event) => {
        dispatchedEvents.push(event);
        return true;
      },
    };
  });

  afterEach(() => {
    global.window = originalWindow;
    global.localStorage = originalLocalStorage;
    global.fetch = originalFetch;
  });

  it('auth.isAuthenticated() returns false and clears auth_token when JWT exp is in the past', () => {
    const expiredToken = makeJwt({ sub: 'user-1', exp: Math.floor(Date.now() / 1000) - 60 });
    global.localStorage.setItem('auth_token', expiredToken);

    assert.equal(auth.isAuthenticated(), false);
    assert.equal(global.localStorage.getItem('auth_token'), null);
  });

  it('auth.isAuthenticated() returns true when JWT exp is in the future', () => {
    const validToken = makeJwt({ sub: 'user-1', exp: Math.floor(Date.now() / 1000) + 3600 });
    global.localStorage.setItem('auth_token', validToken);

    assert.equal(auth.isAuthenticated(), true);
    assert.equal(global.localStorage.getItem('auth_token'), validToken);
  });

  it('fetchAPI clears auth_token and dispatches auth:unauthorized on 401 for non-auth endpoints', async () => {
    global.localStorage.setItem('auth_token', 'stale-token');
    global.fetch = async () => ({
      ok: false,
      status: 401,
      headers: {
        get: (name) => (name.toLowerCase() === 'content-type' ? 'application/json' : null),
      },
      json: async () => ({ error: 'Unauthorized' }),
    });

    await assert.rejects(() => watchlist.list(), (err) => {
      assert.equal(err.name, 'APIError');
      assert.equal(err.status, 401);
      return true;
    });

    assert.equal(global.localStorage.getItem('auth_token'), null);
    assert.equal(dispatchedEvents.length, 1);
    assert.equal(dispatchedEvents[0].type, 'auth:unauthorized');
  });

  it('auth.login() returning 401 does NOT clear auth_token or dispatch auth:unauthorized', async () => {
    global.localStorage.setItem('auth_token', 'existing-token');
    global.fetch = async () => ({
      ok: false,
      status: 401,
      headers: {
        get: (name) => (name.toLowerCase() === 'content-type' ? 'application/json' : null),
      },
      json: async () => ({ error: 'Invalid credentials' }),
    });

    await assert.rejects(() => auth.login('a@b.com', 'wrong'), (err) => {
      assert.equal(err.name, 'APIError');
      assert.equal(err.status, 401);
      return true;
    });

    assert.equal(global.localStorage.getItem('auth_token'), 'existing-token');
    assert.equal(dispatchedEvents.length, 0);
  });
});
