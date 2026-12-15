import { describe, it, beforeEach, afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { APIError, auth, account, catalog, series, watchlist, history, profile, nobar, mergeSearchResults } from '../api.js';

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
    assert.equal(err.code, null);
  });

  it('extracts structured error code from data.code when present', () => {
    const err = new APIError('Session expired', 502, {
      error: 'Session expired',
      code: 'idlix_session_expired',
    });
    assert.equal(err.code, 'idlix_session_expired');
  });
});

describe('cookie-only auth client and 401 handling', () => {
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

  it('fetchAPI uses /api base and never sends Authorization', async () => {
    global.localStorage.setItem('auth_token', 'leftover-token');
    let calledUrl;
    let calledOptions;
    global.fetch = async (url, options) => {
      calledUrl = url;
      calledOptions = options;
      return {
        ok: true,
        status: 200,
        headers: {
          get: (name) => (name.toLowerCase() === 'content-type' ? 'application/json' : null),
        },
        json: async () => ({ id: 1, email: 'u@example.com', email_verified: true }),
      };
    };

    await auth.me();

    assert.equal(calledUrl, '/api/auth/me');
    assert.equal(calledOptions.credentials, 'include');
    assert.equal(calledOptions.headers['Authorization'], undefined);
    assert.equal(calledOptions.headers['authorization'], undefined);
    assert.equal(auth.isAuthenticated, undefined);
  });

  it('401 on non-auth endpoint dispatches auth:unauthorized', async () => {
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

    assert.equal(dispatchedEvents.length, 1);
    assert.equal(dispatchedEvents[0].type, 'auth:unauthorized');
  });

  it('auth.login() returning 401 does NOT dispatch auth:unauthorized', async () => {
    global.fetch = async () => ({
      ok: false,
      status: 401,
      headers: {
        get: (name) => (name.toLowerCase() === 'content-type' ? 'application/json' : null),
      },
      json: async () => ({ error: 'invalid credentials' }),
    });

    await assert.rejects(() => auth.login('a@b.com', 'wrong'), (err) => {
      assert.equal(err.name, 'APIError');
      assert.equal(err.status, 401);
      return true;
    });

    assert.equal(dispatchedEvents.length, 0);
  });

  it('auth.login sends remember flag', async () => {
    const calls = [];
    global.fetch = async (url, options) => {
      calls.push({ url, options });
      return {
        ok: true,
        status: 200,
        headers: {
          get: (name) => (name.toLowerCase() === 'content-type' ? 'application/json' : null),
        },
        json: async () => ({ status: 'ok' }),
      };
    };

    await auth.login('a@b.com', 'secret123', false);
    assert.equal(calls[0].url, '/api/auth/login');
    assert.deepEqual(JSON.parse(calls[0].options.body), {
      email: 'a@b.com',
      password: 'secret123',
      remember: false,
    });

    await auth.login('a@b.com', 'secret123');
    assert.deepEqual(JSON.parse(calls[1].options.body), {
      email: 'a@b.com',
      password: 'secret123',
      remember: true,
    });
  });

  it('auth and account endpoints call expected /api paths, methods, and payloads', async () => {
    const calls = [];
    global.fetch = async (url, options = {}) => {
      calls.push({ url, options });
      return {
        ok: true,
        status: 200,
        headers: {
          get: (name) => (name.toLowerCase() === 'content-type' ? 'application/json' : null),
        },
        json: async () => ({ status: 'ok' }),
      };
    };

    await auth.register('a@b.com', 'secret123', 'Abil', false);
    await auth.verifyEmail('tok-1');
    await auth.resendVerification();
    await auth.forgotPassword('a@b.com');
    await auth.resetPassword('tok-2', 'newsecret123');
    await account.changePassword('oldpass123', 'newpass123');
    await account.requestEmailChange('pass1234', 'new@b.com');
    await account.confirmEmailChange('tok-3');
    await account.sessions();
    await account.revokeSession(42);
    await account.revokeOtherSessions();
    await account.deleteAccount('pass1234', 'abil');

    assert.equal(calls[0].url, '/api/auth/register');
    assert.deepEqual(JSON.parse(calls[0].options.body), {
      email: 'a@b.com',
      password: 'secret123',
      display_name: 'Abil',
      remember: false,
    });

    assert.equal(calls[1].url, '/api/auth/verify-email');
    assert.equal(calls[1].options.method, 'POST');
    assert.deepEqual(JSON.parse(calls[1].options.body), { token: 'tok-1' });

    assert.equal(calls[2].url, '/api/auth/verify-email/resend');
    assert.equal(calls[2].options.method, 'POST');

    assert.equal(calls[3].url, '/api/auth/forgot-password');
    assert.equal(calls[3].options.method, 'POST');
    assert.deepEqual(JSON.parse(calls[3].options.body), { email: 'a@b.com' });

    assert.equal(calls[4].url, '/api/auth/reset-password');
    assert.equal(calls[4].options.method, 'POST');
    assert.deepEqual(JSON.parse(calls[4].options.body), { token: 'tok-2', new_password: 'newsecret123' });

    assert.equal(calls[5].url, '/api/account/password');
    assert.equal(calls[5].options.method, 'PUT');
    assert.deepEqual(JSON.parse(calls[5].options.body), {
      current_password: 'oldpass123',
      new_password: 'newpass123',
    });

    assert.equal(calls[6].url, '/api/account/email');
    assert.equal(calls[6].options.method, 'POST');
    assert.deepEqual(JSON.parse(calls[6].options.body), {
      password: 'pass1234',
      new_email: 'new@b.com',
    });

    assert.equal(calls[7].url, '/api/account/email/confirm');
    assert.equal(calls[7].options.method, 'POST');
    assert.deepEqual(JSON.parse(calls[7].options.body), { token: 'tok-3' });

    assert.equal(calls[8].url, '/api/account/sessions');
    assert.equal(calls[8].options.method ?? 'GET', 'GET');

    assert.equal(calls[9].url, '/api/account/sessions/42');
    assert.equal(calls[9].options.method, 'DELETE');

    assert.equal(calls[10].url, '/api/account/sessions');
    assert.equal(calls[10].options.method, 'DELETE');

    assert.equal(calls[11].url, '/api/account');
    assert.equal(calls[11].options.method, 'DELETE');
    assert.deepEqual(JSON.parse(calls[11].options.body), {
      password: 'pass1234',
      confirm_username: 'abil',
    });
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
    assert.equal(calledUrl, '/api/watchlist/series');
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
    assert.equal(calledUrl, '/api/watchlist/series/breaking-bad');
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
    assert.equal(calledUrl, '/api/watchlist/series/breaking-bad');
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
    const parsed = new URL(calledUrl, 'http://localhost');
    assert.equal(parsed.pathname, '/api/films');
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
    const parsed = new URL(calledUrl, 'http://localhost');
    assert.equal(parsed.pathname, '/api/films');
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
    const parsed = new URL(calledUrl, 'http://localhost');
    assert.equal(parsed.pathname, '/api/films');
    assert.equal(parsed.searchParams.has('skip_total'), false);
    assert.equal(result.total, 48);
    assert.equal(result.totalPages, 2);
  });
});

describe('discovery catalog and series API', () => {
  let originalFetch;

  beforeEach(() => {
    originalFetch = global.fetch;
  });

  afterEach(() => {
    global.fetch = originalFetch;
  });

  it('catalog.genres hits /api/genres?type=series and defaults to film', async () => {
    const urls = [];
    global.fetch = async (url) => {
      urls.push(url);
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => [{ slug: 'action', name: 'Action', count: 12 }],
      };
    };

    const seriesGenres = await catalog.genres('series');
    const filmGenres = await catalog.genres();

    assert.equal(urls[0], '/api/genres?type=series');
    assert.equal(urls[1], '/api/genres?type=film');
    assert.equal(seriesGenres[0].slug, 'action');
    assert.equal(filmGenres[0].slug, 'action');
  });

  it('catalog.listWithPagination sends page, genre, year_from, year_to, and sort params', async () => {
    let calledUrl;
    global.fetch = async (url) => {
      calledUrl = url;
      return {
        ok: true,
        status: 200,
        headers: {
          get: (n) => {
            if (n.toLowerCase() === 'content-type') return 'application/json';
            if (n.toLowerCase() === 'x-total-count') return '60';
            return null;
          },
        },
        json: async () => [{ slug: 'dune-2021' }],
      };
    };

    await catalog.listWithPagination({
      page: 2,
      genre: 'action',
      year_from: 2020,
      year_to: 2023,
      sort: 'rating',
    });

    const parsed = new URL(calledUrl, 'http://localhost');
    assert.equal(parsed.pathname, '/api/films');
    assert.equal(parsed.searchParams.get('limit'), '24');
    assert.equal(parsed.searchParams.get('offset'), '24');
    assert.equal(parsed.searchParams.get('genre'), 'action');
    assert.equal(parsed.searchParams.get('year_from'), '2020');
    assert.equal(parsed.searchParams.get('year_to'), '2023');
    assert.equal(parsed.searchParams.get('sort'), 'rating');
  });

  it('catalog.related hits /api/films/{slug}/related?limit=...', async () => {
    let calledUrl;
    global.fetch = async (url) => {
      calledUrl = url;
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => [{ slug: 'blade-runner-2049' }],
      };
    };

    const related = await catalog.related('dune-2021', 8);
    assert.equal(calledUrl, '/api/films/dune-2021/related?limit=8');
    assert.equal(related[0].slug, 'blade-runner-2049');
  });

  it('series.related hits /api/series/{slug}/related?limit=...', async () => {
    let calledUrl;
    global.fetch = async (url) => {
      calledUrl = url;
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => [{ slug: '1899-2022' }],
      };
    };

    const related = await series.related('dark-2017', 8);
    assert.equal(calledUrl, '/api/series/dark-2017/related?limit=8');
    assert.equal(related[0].slug, '1899-2022');
  });

  it('series.listWithPagination forwards year_from, year_to, sort, genre, and q', async () => {
    let calledUrl;
    global.fetch = async (url) => {
      calledUrl = url;
      return {
        ok: true,
        status: 200,
        headers: {
          get: (n) => {
            if (n.toLowerCase() === 'content-type') return 'application/json';
            if (n.toLowerCase() === 'x-total-count') return '30';
            return null;
          },
        },
        json: async () => [{ slug: 'dark-2017' }],
      };
    };

    await series.listWithPagination({
      limit: 24,
      page: 2,
      genre: 'sci-fi',
      year_from: 2015,
      year_to: 2022,
      sort: 'rating',
      q: 'dark',
    });

    const parsed = new URL(calledUrl, 'http://localhost');
    assert.equal(parsed.pathname, '/api/series');
    assert.equal(parsed.searchParams.get('limit'), '24');
    assert.equal(parsed.searchParams.get('offset'), '24');
    assert.equal(parsed.searchParams.get('genre'), 'sci-fi');
    assert.equal(parsed.searchParams.get('year_from'), '2015');
    assert.equal(parsed.searchParams.get('year_to'), '2022');
    assert.equal(parsed.searchParams.get('sort'), 'rating');
    assert.equal(parsed.searchParams.get('q'), 'dark');
  });
});

describe('history API', () => {
  let originalFetch;

  beforeEach(() => {
    originalFetch = global.fetch;
  });

  afterEach(() => {
    global.fetch = originalFetch;
  });

  it('history.record forwards season_number and episode_number (defaulting to 0)', async () => {
    const calls = [];
    global.fetch = async (url, options) => {
      calls.push({ url, options });
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => ({ ok: true }),
      };
    };

    await history.record({
      media_type: 'series',
      media_slug: 'dark-2017',
      title: 'Dark',
      poster_url: '/poster.jpg',
      progress_seconds: 120,
      duration_seconds: 3600,
      season_number: 2,
      episode_number: 4,
    });

    await history.record({
      media_type: 'film',
      media_slug: 'dune-2021',
      title: 'Dune',
      poster_url: '/dune.jpg',
      progress_seconds: 60,
      duration_seconds: 7200,
    });

    assert.equal(calls.length, 2);
    assert.equal(calls[0].url, '/api/history');
    assert.equal(calls[0].options.method, 'POST');
    assert.deepEqual(JSON.parse(calls[0].options.body), {
      media_type: 'series',
      media_slug: 'dark-2017',
      title: 'Dark',
      poster_url: '/poster.jpg',
      progress_seconds: 120,
      duration_seconds: 3600,
      season_number: 2,
      episode_number: 4,
    });
    assert.deepEqual(JSON.parse(calls[1].options.body), {
      media_type: 'film',
      media_slug: 'dune-2021',
      title: 'Dune',
      poster_url: '/dune.jpg',
      progress_seconds: 60,
      duration_seconds: 7200,
      season_number: 0,
      episode_number: 0,
    });
  });

  it('history.remove sends DELETE /api/history/{mediaType}/{slug} and handles 204', async () => {
    let calledUrl;
    let calledOptions;
    global.fetch = async (url, options) => {
      calledUrl = url;
      calledOptions = options;
      return {
        ok: true,
        status: 204,
        headers: { get: () => null },
      };
    };

    const res = await history.remove('series', 'dark-2017');
    assert.equal(calledUrl, '/api/history/series/dark-2017');
    assert.equal(calledOptions.method, 'DELETE');
    assert.equal(res, null);
  });

  it('history.getSeriesProgress sends GET /api/history/series/{slug}', async () => {
    let calledUrl;
    global.fetch = async (url) => {
      calledUrl = url;
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => ({ episodes: [{ season_number: 1, episode_number: 2, progress_seconds: 300, duration_seconds: 1800 }] }),
      };
    };

    const res = await history.getSeriesProgress('dark-2017');
    assert.equal(calledUrl, '/api/history/series/dark-2017');
    assert.equal(res.episodes.length, 1);
    assert.equal(res.episodes[0].episode_number, 2);
  });
});

describe('profile API (favorites, diary, stats)', () => {
  let originalFetch;

  beforeEach(() => {
    originalFetch = global.fetch;
  });

  afterEach(() => {
    global.fetch = originalFetch;
  });

  it('profile.updateFavorites sends PUT /api/profile/me/favorites with { items }', async () => {
    let calledUrl;
    let calledOptions;
    const items = [
      { media_type: 'film', media_slug: 'dune-2021' },
      { media_type: 'series', media_slug: 'dark-2017' },
    ];
    const responsePayload = [
      { position: 1, media_type: 'film', media_slug: 'dune-2021', title: 'Dune', poster_url: '/dune.jpg', release_year: 2021 },
      { position: 2, media_type: 'series', media_slug: 'dark-2017', title: 'Dark', poster_url: '/dark.jpg', release_year: 2017 },
    ];
    global.fetch = async (url, options) => {
      calledUrl = url;
      calledOptions = options;
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => responsePayload,
      };
    };

    const res = await profile.updateFavorites(items);
    assert.equal(calledUrl, '/api/profile/me/favorites');
    assert.equal(calledOptions.method, 'PUT');
    assert.equal(calledOptions.credentials, 'include');
    assert.deepEqual(JSON.parse(calledOptions.body), { items });
    assert.deepEqual(res, responsePayload);
  });

  it('profile.getDiary sends GET /api/users/{username}/diary with optional year query', async () => {
    const calls = [];
    global.fetch = async (url) => {
      calls.push(url);
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => ({ entries: [] }),
      };
    };

    await profile.getDiary('andi pratama');
    await profile.getDiary('andi pratama', { year: 2026 });

    assert.equal(calls[0], '/api/users/andi%20pratama/diary');
    assert.equal(calls[1], '/api/users/andi%20pratama/diary?year=2026');
  });

  it('profile.getStats sends GET /api/users/{username}/stats with optional year query', async () => {
    const calls = [];
    global.fetch = async (url) => {
      calls.push(url);
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => ({ total_watched: 10 }),
      };
    };

    await profile.getStats('andi pratama');
    await profile.getStats('andi pratama', { year: 2025 });

    assert.equal(calls[0], '/api/users/andi%20pratama/stats');
    assert.equal(calls[1], '/api/users/andi%20pratama/stats?year=2025');
  });
});

describe('nobar API', () => {
  let originalFetch;

  beforeEach(() => {
    originalFetch = global.fetch;
  });

  afterEach(() => {
    global.fetch = originalFetch;
  });

  it('nobar.createRoom sends POST /api/nobar/rooms with media payload', async () => {
    const calls = [];
    global.fetch = async (url, options) => {
      calls.push({ url, options });
      return {
        ok: true,
        status: 201,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => ({
          state: { code: 'AB3K9Z', playing: false },
          participants: [],
          messages: [],
        }),
      };
    };

    const filmRes = await nobar.createRoom({ media_type: 'film', media_slug: 'dune-2021' });
    const seriesRes = await nobar.createRoom({
      media_type: 'series',
      media_slug: 'dark-2017',
      season_number: 2,
      episode_number: 3,
    });

    assert.equal(filmRes.state.code, 'AB3K9Z');
    assert.equal(seriesRes.state.code, 'AB3K9Z');
    assert.equal(calls[0].url, '/api/nobar/rooms');
    assert.equal(calls[0].options.method, 'POST');
    assert.equal(calls[0].options.credentials, 'include');
    assert.deepEqual(JSON.parse(calls[0].options.body), {
      media_type: 'film',
      media_slug: 'dune-2021',
      season_number: 0,
      episode_number: 0,
    });
    assert.deepEqual(JSON.parse(calls[1].options.body), {
      media_type: 'series',
      media_slug: 'dark-2017',
      season_number: 2,
      episode_number: 3,
    });
  });

  it('nobar.getRoom sends GET /api/nobar/rooms/{code}', async () => {
    let calledUrl;
    global.fetch = async (url) => {
      calledUrl = url;
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => ({
          state: { code: 'AB3K9Z', playing: false },
          participants: [],
          messages: [],
        }),
      };
    };

    const res = await nobar.getRoom('AB3K 9Z');
    assert.equal(calledUrl, '/api/nobar/rooms/AB3K%209Z');
    assert.equal(res.state.code, 'AB3K9Z');
  });

  it('nobar.control sends POST /api/nobar/rooms/{code}/control', async () => {
    let calledUrl;
    let calledOptions;
    global.fetch = async (url, options) => {
      calledUrl = url;
      calledOptions = options;
      return {
        ok: true,
        status: 200,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => ({ code: 'AB3K9Z', playing: true, position_sec: 42.5 }),
      };
    };

    const res = await nobar.control('AB3K9Z', { action: 'seek', position_sec: 42.5 });
    assert.equal(calledUrl, '/api/nobar/rooms/AB3K9Z/control');
    assert.equal(calledOptions.method, 'POST');
    assert.deepEqual(JSON.parse(calledOptions.body), {
      action: 'seek',
      position_sec: 42.5,
      season_number: 0,
      episode_number: 0,
    });
    assert.equal(res.code, 'AB3K9Z');
    assert.equal(res.playing, true);
    assert.equal(res.position_sec, 42.5);
  });

  it('nobar.sendChat sends POST /api/nobar/rooms/{code}/chat with { text }', async () => {
    let calledUrl;
    let calledOptions;
    global.fetch = async (url, options) => {
      calledUrl = url;
      calledOptions = options;
      return {
        ok: true,
        status: 201,
        headers: { get: (n) => (n.toLowerCase() === 'content-type' ? 'application/json' : null) },
        json: async () => ({ id: '1', text: 'Halo!' }),
      };
    };

    const res = await nobar.sendChat('AB3K9Z', 'Halo!');
    assert.equal(calledUrl, '/api/nobar/rooms/AB3K9Z/chat');
    assert.equal(calledOptions.method, 'POST');
    assert.deepEqual(JSON.parse(calledOptions.body), { text: 'Halo!' });
    assert.equal(res.text, 'Halo!');
  });

  it('nobar.eventsUrl returns /api/nobar/rooms/{code}/events', () => {
    assert.equal(nobar.eventsUrl('AB3K9Z'), '/api/nobar/rooms/AB3K9Z/events');
    assert.equal(nobar.eventsUrl('ab 12'), '/api/nobar/rooms/ab%2012/events');
  });
});
