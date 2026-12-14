import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  isSessionExpiredPlaybackError,
  shouldRetryPlaybackError,
  formatPlaybackError,
} from '../playbackErrors.js';

describe('isSessionExpiredPlaybackError', () => {
  it('returns true for structured code idlix_session_expired on err.code or err.data.code', () => {
    assert.equal(
      isSessionExpiredPlaybackError({ status: 502, code: 'idlix_session_expired' }),
      true
    );
    assert.equal(
      isSessionExpiredPlaybackError({
        status: 502,
        data: { code: 'idlix_session_expired' },
      }),
      true
    );
  });

  it('returns true for legacy upstream auth error strings', () => {
    assert.equal(
      isSessionExpiredPlaybackError({ status: 502, message: 'VERIFICATION_REQUIRED' }),
      true
    );
    assert.equal(
      isSessionExpiredPlaybackError({ status: 502, message: 'play-info HTTP 401' }),
      true
    );
    assert.equal(
      isSessionExpiredPlaybackError({ status: 502, message: 'episode play-info HTTP 403' }),
      true
    );
  });

  it('returns false for transient 502, 404, 403, or null/undefined', () => {
    assert.equal(
      isSessionExpiredPlaybackError({
        status: 502,
        code: 'upstream_unavailable',
        message: 'Server sumber video sedang sibuk.',
      }),
      false
    );
    assert.equal(isSessionExpiredPlaybackError({ status: 404, message: 'not found' }), false);
    assert.equal(isSessionExpiredPlaybackError(null), false);
    assert.equal(isSessionExpiredPlaybackError(undefined), false);
  });
});

describe('shouldRetryPlaybackError', () => {
  it('never retries session-expired 502 errors even on attempt 1', () => {
    assert.equal(
      shouldRetryPlaybackError({ status: 502, code: 'idlix_session_expired' }, 1, 3),
      false
    );
    assert.equal(
      shouldRetryPlaybackError({ status: 502, message: 'play-info HTTP 401' }, 1, 3),
      false
    );
  });

  it('retries transient 502 errors while attempt < maxAttempts', () => {
    assert.equal(
      shouldRetryPlaybackError({ status: 502, code: 'upstream_unavailable' }, 1, 3),
      true
    );
    assert.equal(
      shouldRetryPlaybackError({ status: 502, code: 'upstream_unavailable' }, 2, 3),
      true
    );
    assert.equal(
      shouldRetryPlaybackError({ status: 502, code: 'upstream_unavailable' }, 3, 3),
      false
    );
  });

  it('does not retry non-502 statuses', () => {
    assert.equal(shouldRetryPlaybackError({ status: 404 }, 1, 3), false);
    assert.equal(shouldRetryPlaybackError({ status: 403 }, 1, 3), false);
    assert.equal(shouldRetryPlaybackError({ status: 500 }, 1, 3), false);
  });
});

describe('formatPlaybackError', () => {
  it('formats session expired errors in Indonesian with isSessionExpired=true and canRetry=true', () => {
    const filmErr = formatPlaybackError({ status: 502, code: 'idlix_session_expired' }, 'film');
    assert.equal(filmErr.isSessionExpired, true);
    assert.equal(filmErr.canRetry, true);
    assert.ok(filmErr.title.length > 0);
    assert.match(filmErr.message, /cookie|admin/i);

    const seriesErr = formatPlaybackError(
      { status: 502, code: 'idlix_session_expired' },
      'series'
    );
    assert.equal(seriesErr.isSessionExpired, true);
    assert.equal(seriesErr.canRetry, true);
    assert.match(seriesErr.message, /cookie|admin/i);
  });

  it('formats 403 and 404 errors with canRetry=false', () => {
    const forbidden = formatPlaybackError({ status: 403 }, 'film');
    assert.equal(forbidden.isSessionExpired, false);
    assert.equal(forbidden.canRetry, false);
    assert.match(forbidden.message, /tidak tersedia/i);

    const notFound = formatPlaybackError({ status: 404 }, 'series');
    assert.equal(notFound.isSessionExpired, false);
    assert.equal(notFound.canRetry, false);
    assert.match(notFound.message, /tidak ditemukan|belum tersedia/i);
  });

  it('formats transient 502 and unknown errors safely with canRetry=true', () => {
    const busy = formatPlaybackError({ status: 502, code: 'upstream_unavailable' }, 'film');
    assert.equal(busy.isSessionExpired, false);
    assert.equal(busy.canRetry, true);
    assert.match(busy.message, /sibuk|coba lagi/i);

    const unknown = formatPlaybackError({}, 'series');
    assert.equal(unknown.isSessionExpired, false);
    assert.equal(unknown.canRetry, true);
    assert.ok(unknown.title.length > 0);
    assert.ok(unknown.message.length > 0);
  });
});
