import { describe, it, beforeEach } from 'node:test';
import assert from 'node:assert/strict';
import { TMDBKeyManager, upgradeTMDBImageUrl, pickBestLogoUrl } from '../tmdb.js';

describe('TMDBKeyManager', () => {
  beforeEach(() => {
    delete process.env.TMDB_API_KEYS;
    delete process.env.TMDB_API_KEY;
  });

  it('initializes and returns the first active key', () => {
    process.env.TMDB_API_KEYS = 'key_alpha,key_beta';
    const km = new TMDBKeyManager();
    assert.equal(km.getActiveKey(), 'key_alpha');
  });

  it('rotates to next key on HTTP 429 rate limit', () => {
    process.env.TMDB_API_KEYS = 'key_primary,key_backup';
    const km = new TMDBKeyManager();
    assert.equal(km.getActiveKey(), 'key_primary');

    km.reportFailure('key_primary', 429);
    assert.equal(km.getActiveKey(), 'key_backup');
  });

  it('marks key invalid on HTTP 401 expiration', () => {
    process.env.TMDB_API_KEYS = 'expired_key,valid_key';
    const km = new TMDBKeyManager();
    assert.equal(km.getActiveKey(), 'expired_key');

    km.reportFailure('expired_key', 401);
    const status = km.getStatus();
    const badKeyEntry = status.keys.find((k) => k.keyMasked.includes('expired_key'.slice(-4)));
    assert.ok(badKeyEntry, 'expected to find bad key in status');
    assert.equal(badKeyEntry.status, 'invalid');
    assert.equal(km.getActiveKey(), 'valid_key');
  });

  it('records successful requests properly', () => {
    process.env.TMDB_API_KEYS = 'test_key';
    const km = new TMDBKeyManager();
    km.reportSuccess('test_key');
    const status = km.getStatus();
    assert.equal(status.keys[0].successCount, 1);
  });
});

describe('upgradeTMDBImageUrl', () => {
  it('upgrades w500 TMDB URLs to original by default', () => {
    assert.equal(
      upgradeTMDBImageUrl('https://image.tmdb.org/t/p/w500/abc.jpg'),
      'https://image.tmdb.org/t/p/original/abc.jpg'
    );
  });

  it('upgrades w780 TMDB URLs to original by default', () => {
    assert.equal(
      upgradeTMDBImageUrl('https://image.tmdb.org/t/p/w780/xyz.png'),
      'https://image.tmdb.org/t/p/original/xyz.png'
    );
  });

  it('supports custom target size like w1280', () => {
    assert.equal(
      upgradeTMDBImageUrl('https://image.tmdb.org/t/p/w500/abc.jpg', 'w1280'),
      'https://image.tmdb.org/t/p/w1280/abc.jpg'
    );
  });

  it('leaves non-TMDB URLs untouched', () => {
    const ytUrl = 'https://img.youtube.com/vi/dQw4w9WgXcQ/maxresdefault.jpg';
    assert.equal(upgradeTMDBImageUrl(ytUrl), ytUrl);
  });

  it('handles empty, null, and undefined inputs safely', () => {
    assert.equal(upgradeTMDBImageUrl(''), '');
    assert.equal(upgradeTMDBImageUrl(null), '');
    assert.equal(upgradeTMDBImageUrl(undefined), '');
  });
});

describe('pickBestLogoUrl', () => {
  it('returns null for null, undefined, or empty array', () => {
    assert.equal(pickBestLogoUrl(null), null);
    assert.equal(pickBestLogoUrl(undefined), null);
    assert.equal(pickBestLogoUrl([]), null);
  });

  it('prefers English PNG logo over non-English and SVG logos', () => {
    const logos = [
      { file_path: '/fr-high.png', iso_639_1: 'fr', vote_average: 9.5, vote_count: 50 },
      { file_path: '/en-vector.svg', iso_639_1: 'en', vote_average: 9.0, vote_count: 40 },
      { file_path: '/en-low.png', iso_639_1: 'en', vote_average: 5.0, vote_count: 10 },
      { file_path: '/en-best.png', iso_639_1: 'en', vote_average: 8.2, vote_count: 25 },
    ];
    assert.equal(
      pickBestLogoUrl(logos),
      'https://image.tmdb.org/t/p/original/en-best.png'
    );
  });

  it('prefers null/empty language PNG over other languages when no English logo exists', () => {
    const logos = [
      { file_path: '/ja.png', iso_639_1: 'ja', vote_average: 8.0, vote_count: 20 },
      { file_path: '/neutral.png', iso_639_1: null, vote_average: 5.0, vote_count: 5 },
    ];
    assert.equal(
      pickBestLogoUrl(logos),
      'https://image.tmdb.org/t/p/original/neutral.png'
    );
  });

  it('returns null when entries lack file_path', () => {
    assert.equal(pickBestLogoUrl([{ iso_639_1: 'en', file_path: '' }]), null);
  });
});
