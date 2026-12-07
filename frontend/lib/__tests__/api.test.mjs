import { describe, it, beforeEach, afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { APIError, auth, catalog, watchlist, mergeSearchResults } from '../api.js';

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

describe('mergeSearchResults', () => {
  it('normalizes film and series results (array or { series } wrapper) with expected fields', () => {
    const films = [{ slug: 'inception', title: 'Inception', poster_url: '/f.jpg', release_year: 2010 }];
    const seriesWrapped = {
      series: [{ slug: 'stranger-things', title: 'Stranger Things', poster_path: '/s.jpg', first_air_year: 2016 }],
    };

    const merged = mergeSearchResults(films, seriesWrapped, 'str');
    assert.equal(merged.length, 2);

    const seriesItem = merged.find((item) => item.slug === 'stranger-things');
    assert.deepEqual(seriesItem, {
      slug: 'stranger-things',
      title: 'Stranger Things',
      poster_path: '/s.jpg',
      first_air_year: 2016,
      type: 'series',
      poster_url: '/s.jpg',
      release_year: 2016,
    });

    const filmItem = merged.find((item) => item.slug === 'inception');
    assert.equal(filmItem.type, 'film');
  });

  it('interleaves films and series so series appear in top 6 even when 6+ films match', () => {
    const films = Array.from({ length: 8 }, (_, i) => ({
      slug: `film-${i + 1}`,
      title: `Film ${i + 1}`,
    }));
    const series = [
      { slug: 'series-1', title: 'Series 1', poster_path: '/s1.jpg', first_air_year: 2020 },
      { slug: 'series-2', title: 'Series 2', poster_path: '/s2.jpg', first_air_year: 2021 },
    ];

    const merged = mergeSearchResults(films, series, 'f');
    const top6 = merged.slice(0, 6);
    assert.equal(top6.filter((x) => x.type === 'series').length, 2);
    assert.equal(top6.filter((x) => x.type === 'film').length, 4);
    assert.equal(merged.length, 10);
  });

  it('prioritizes prefix-matching items first when query matches a title prefix', () => {
    const films = [{ slug: 'the-stranger', title: 'The Stranger' }];
    const series = [{ slug: 'stranger-things', title: 'Stranger Things', poster_path: '/s.jpg', first_air_year: 2016 }];

    const merged = mergeSearchResults(films, series, 'stranger');
    assert.equal(merged[0].slug, 'stranger-things');
    assert.equal(merged[1].slug, 'the-stranger');
  });

  it('handles null, undefined, or non-array inputs gracefully', () => {
    assert.deepEqual(mergeSearchResults(null, undefined), []);
    assert.deepEqual(mergeSearchResults([], { series: [] }), []);
  });
});

describe('watchlist series API', () => {
  let originalFetch;

  beforeEach(() => {
    originalFetch = global.fetch;
  });

  afterEach(() => {
    global.fetch = originalFetch;
  });

  it('listSeries calls GET /watchlist/series', async () => {
    let calledUrl;
    global.fetch = async (url) => {
      calledUrl = url;
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => [{ slug: 'breaking-bad', title: 'Breaking Bad' }],
      };
    };

    const res = await watchlist.listSeries();
    assert.ok(calledUrl.endsWith('/watchlist/series'));
    assert.equal(res.length, 1);
    assert.equal(res[0].slug, 'breaking-bad');
  });

  it('addSeries calls POST /watchlist/series/{slug} and handles 204', async () => {
    let calledUrl;
    let calledMethod;
    global.fetch = async (url, opts) => {
      calledUrl = url;
      calledMethod = opts.method;
      return {
        ok: true,
        status: 204,
        headers: { get: () => null },
      };
    };

    const res = await watchlist.addSeries('breaking-bad');
    assert.ok(calledUrl.endsWith('/watchlist/series/breaking-bad'));
    assert.equal(calledMethod, 'POST');
    assert.equal(res, null);
  });

  it('removeSeries calls DELETE /watchlist/series/{slug} and handles 204', async () => {
    let calledUrl;
    let calledMethod;
    global.fetch = async (url, opts) => {
      calledUrl = url;
      calledMethod = opts.method;
      return {
        ok: true,
        status: 204,
        headers: { get: () => null },
      };
    };

    const res = await watchlist.removeSeries('breaking-bad');
    assert.ok(calledUrl.endsWith('/watchlist/series/breaking-bad'));
    assert.equal(calledMethod, 'DELETE');
    assert.equal(res, null);
  });
});

describe('catalog API skip_total behavior', () => {
  let originalFetch;

  beforeEach(() => {
    originalFetch = global.fetch;
  });

  afterEach(() => {
    global.fetch = originalFetch;
  });

  it('catalog.list includes skip_total=1 by default', async () => {
    let calledUrl;
    global.fetch = async (url) => {
      calledUrl = url;
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => [],
      };
    };

    await catalog.list({ limit: 24, offset: 0, sort: 'recent' });
    const parsed = new URL(calledUrl);
    assert.equal(parsed.pathname, '/films');
    assert.equal(parsed.searchParams.get('limit'), '24');
    assert.equal(parsed.searchParams.get('offset'), '0');
    assert.equal(parsed.searchParams.get('sort'), 'recent');
    assert.equal(parsed.searchParams.get('skip_total'), '1');
  });

  it('catalog.list omits skip_total when params.skip_total === false', async () => {
    let calledUrl;
    global.fetch = async (url) => {
      calledUrl = url;
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => [],
      };
    };

    await catalog.list({ limit: 20, offset: 0, skip_total: false });
    const parsed = new URL(calledUrl);
    assert.equal(parsed.searchParams.has('skip_total'), false);
  });

  it('catalog.listWithPagination does NOT include skip_total', async () => {
    let calledUrl;
    global.fetch = async (url) => {
      calledUrl = url;
      return {
        ok: true,
        status: 200,
        headers: {
          get: (n) => {
            if (n.toLowerCase() === 'content-type') return 'application/json';
            if (n.toLowerCase() === 'x-total-count') return '48';
            return null;
          },
        },
        json: async () => [{ slug: 'film-1' }],
      };
    };

    const result = await catalog.listWithPagination({ limit: 24, page: 1 });
    const parsed = new URL(calledUrl);
    assert.equal(parsed.searchParams.has('skip_total'), false);
    assert.equal(result.total, 48);
    assert.equal(result.totalPages, 2);
  });
});
