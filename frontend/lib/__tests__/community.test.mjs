import { describe, it, beforeEach, afterEach } from 'node:test';
import assert from 'node:assert/strict';
import {
  formatStarLabel,
  normalizeHistogram,
  getUserInitials,
  getMediaHref,
  formatRelativeDate,
} from '../communityHelpers.js';
import { auth, profile, logs, lists, community } from '../api.js';

describe('formatStarLabel', () => {
  it('formats half-star and whole-star numbers with one decimal place', () => {
    assert.equal(formatStarLabel(4.5), '4.5');
    assert.equal(formatStarLabel(3), '3.0');
    assert.equal(formatStarLabel(0.5), '0.5');
    assert.equal(formatStarLabel(5), '5.0');
    assert.equal(formatStarLabel('3.5'), '3.5');
  });

  it('returns empty string for null, undefined, or invalid values', () => {
    assert.equal(formatStarLabel(null), '');
    assert.equal(formatStarLabel(undefined), '');
    assert.equal(formatStarLabel(''), '');
    assert.equal(formatStarLabel(NaN), '');
    assert.equal(formatStarLabel('abc'), '');
    assert.equal(formatStarLabel(0), '');
    assert.equal(formatStarLabel(-1), '');
  });
});

describe('normalizeHistogram', () => {
  it('always returns 10 entries from 0.5 to 5.0 with 0 heightPct when empty', () => {
    const result = normalizeHistogram([]);
    assert.equal(result.length, 10);
    assert.deepEqual(
      result.map((b) => b.rating),
      [0.5, 1.0, 1.5, 2.0, 2.5, 3.0, 3.5, 4.0, 4.5, 5.0]
    );
    for (const bucket of result) {
      assert.equal(bucket.count, 0);
      assert.equal(bucket.heightPct, 0);
    }
  });

  it('handles null or undefined input safely', () => {
    const result = normalizeHistogram(null);
    assert.equal(result.length, 10);
    assert.equal(result[0].heightPct, 0);
  });

  it('normalizes heightPct against the maximum bucket count', () => {
    const result = normalizeHistogram([
      { rating: 2.5, count: 5 },
      { rating: 4.5, count: 10 },
      { rating: 5.0, count: 2 },
    ]);

    assert.equal(result.length, 10);
    const b25 = result.find((b) => b.rating === 2.5);
    const b45 = result.find((b) => b.rating === 4.5);
    const b50 = result.find((b) => b.rating === 5.0);
    const b10 = result.find((b) => b.rating === 1.0);

    assert.deepEqual(b25, { rating: 2.5, count: 5, heightPct: 50 });
    assert.deepEqual(b45, { rating: 4.5, count: 10, heightPct: 100 });
    assert.deepEqual(b50, { rating: 5.0, count: 2, heightPct: 20 });
    assert.deepEqual(b10, { rating: 1.0, count: 0, heightPct: 0 });
  });
});

describe('getUserInitials', () => {
  it('extracts two-letter initials from multi-word and single-word names', () => {
    assert.equal(getUserInitials('Abil Liansyah'), 'AL');
    assert.equal(getUserInitials('maru'), 'MA');
    assert.equal(getUserInitials('  budi   santoso  '), 'BS');
    assert.equal(getUserInitials('x'), 'X');
  });

  it('returns "U" for empty, whitespace, null, or undefined names', () => {
    assert.equal(getUserInitials(''), 'U');
    assert.equal(getUserInitials('   '), 'U');
    assert.equal(getUserInitials(null), 'U');
    assert.equal(getUserInitials(undefined), 'U');
  });
});

describe('getMediaHref', () => {
  it('returns /series/:slug for series and /film/:slug otherwise', () => {
    assert.equal(getMediaHref('series', 'breaking-bad'), '/series/breaking-bad');
    assert.equal(getMediaHref('film', 'inception'), '/film/inception');
    assert.equal(getMediaHref(undefined, 'dune-part-two'), '/film/dune-part-two');
  });
});

describe('formatRelativeDate', () => {
  it('returns "Hari ini" for today and compact Indonesian date for past dates', () => {
    const todayIso = new Date().toISOString();
    assert.equal(formatRelativeDate(todayIso), 'Hari ini');
    assert.equal(formatRelativeDate('2024-03-15T12:00:00Z'), '15 Mar 2024');
    assert.equal(formatRelativeDate('2025-12-07T12:00:00Z'), '7 Des 2025');
  });

  it('returns empty string for invalid or missing date', () => {
    assert.equal(formatRelativeDate(null), '');
    assert.equal(formatRelativeDate(''), '');
    assert.equal(formatRelativeDate('not-a-date'), '');
  });
});

describe('community API client namespaces', () => {
  let originalFetch;
  let calls;

  beforeEach(() => {
    originalFetch = global.fetch;
    calls = [];
    global.fetch = async (url, config) => {
      calls.push({ url, config });
      return {
        ok: true,
        status: 200,
        headers: {
          get: (name) => (name.toLowerCase() === 'content-type' ? 'application/json' : null),
        },
        json: async () => ({ ok: true }),
      };
    };
  });

  afterEach(() => {
    global.fetch = originalFetch;
  });

  it('calls auth.me and profile endpoints with expected methods and query strings', async () => {
    await auth.me();
    await profile.get('abil_dev');
    await profile.updateMe({ display_name: 'Abil', username: 'abil_dev', bio: 'Halo' });
    await profile.getLogs('abil_dev', { filter: 'rated', media_type: 'film', sort: 'rating_desc', limit: 12, offset: 0 });
    await profile.getLists('abil_dev', { limit: 10, offset: 5 });

    assert.ok(calls[0].url.endsWith('/auth/me'));
    assert.ok(calls[1].url.endsWith('/users/abil_dev'));
    assert.ok(calls[2].url.endsWith('/profile/me'));
    assert.equal(calls[2].config.method, 'PATCH');
    assert.deepEqual(JSON.parse(calls[2].config.body), { display_name: 'Abil', username: 'abil_dev', bio: 'Halo' });
    assert.ok(calls[3].url.endsWith('/users/abil_dev/logs?filter=rated&media_type=film&sort=rating_desc&limit=12&offset=0'));
    assert.ok(calls[4].url.endsWith('/users/abil_dev/lists?limit=10&offset=5'));
  });

  it('calls logs and reviews endpoints with expected methods', async () => {
    await logs.getCommunity('film', 'inception');
    await logs.getReviews('series', 'dark', { sort: 'popular', limit: 5, offset: 0 });
    await logs.upsert('film', 'inception', { watched: true, rating: 4.5 });
    await logs.remove('film', 'inception');
    await logs.likeReview(42);
    await logs.unlikeReview(42);

    assert.ok(calls[0].url.endsWith('/media/film/inception/community'));
    assert.ok(calls[1].url.endsWith('/media/series/dark/reviews?sort=popular&limit=5&offset=0'));
    assert.ok(calls[2].url.endsWith('/logs/film/inception'));
    assert.equal(calls[2].config.method, 'PUT');
    assert.ok(calls[3].url.endsWith('/logs/film/inception'));
    assert.equal(calls[3].config.method, 'DELETE');
    assert.ok(calls[4].url.endsWith('/reviews/42/like'));
    assert.equal(calls[4].config.method, 'POST');
    assert.ok(calls[5].url.endsWith('/reviews/42/like'));
    assert.equal(calls[5].config.method, 'DELETE');
  });

  it('calls lists and community homepage endpoints with expected methods', async () => {
    await lists.browse({ sort: 'popular', q: 'sci-fi', limit: 20, offset: 0 });
    await lists.mine();
    await lists.create({ title: 'Top 10' });
    await lists.get(7);
    await lists.update(7, { title: 'Top 15' });
    await lists.remove(7);
    await lists.addItem(7, { media_type: 'film', media_slug: 'dune' });
    await lists.removeItem(7, 'film', 'dune');
    await lists.reorder(7, [{ media_type: 'film', media_slug: 'dune' }]);
    await lists.like(7);
    await lists.unlike(7);
    await community.mostLiked(12);
    await community.recentReviews(4);
    await community.popularLists(4);

    assert.ok(calls[0].url.endsWith('/lists?sort=popular&q=sci-fi&limit=20&offset=0'));
    assert.ok(calls[1].url.endsWith('/lists/me'));
    assert.ok(calls[2].url.endsWith('/lists'));
    assert.equal(calls[2].config.method, 'POST');
    assert.ok(calls[3].url.endsWith('/lists/7'));
    assert.equal(calls[4].config.method, 'PATCH');
    assert.equal(calls[5].config.method, 'DELETE');
    assert.ok(calls[6].url.endsWith('/lists/7/items'));
    assert.equal(calls[6].config.method, 'POST');
    assert.ok(calls[7].url.endsWith('/lists/7/items/film/dune'));
    assert.equal(calls[7].config.method, 'DELETE');
    assert.ok(calls[8].url.endsWith('/lists/7/reorder'));
    assert.equal(calls[8].config.method, 'PUT');
    assert.deepEqual(JSON.parse(calls[8].config.body), { items: [{ media_type: 'film', media_slug: 'dune' }] });
    assert.equal(calls[9].config.method, 'POST');
    assert.equal(calls[10].config.method, 'DELETE');
    assert.ok(calls[11].url.endsWith('/community/most-liked?limit=12'));
    assert.ok(calls[12].url.endsWith('/community/recent-reviews?limit=4'));
    assert.ok(calls[13].url.endsWith('/community/popular-lists?limit=4'));
  });
});
