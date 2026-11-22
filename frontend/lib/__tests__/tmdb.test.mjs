import { describe, it, beforeEach } from 'node:test';
import assert from 'node:assert/strict';
import { TMDBKeyManager } from '../tmdb.js';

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
