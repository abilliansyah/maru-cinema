import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  computeTargetPlaybackTime,
  shouldSeekForSync,
  formatNobarRoomShareUrl,
} from '../nobarSync.js';

describe('computeTargetPlaybackTime', () => {
  it('returns 0 for missing state or invalid position_sec', () => {
    assert.equal(computeTargetPlaybackTime(null, 1000), 0);
    assert.equal(computeTargetPlaybackTime(undefined, 1000), 0);
    assert.equal(computeTargetPlaybackTime({}, 1000), 0);
    assert.equal(computeTargetPlaybackTime({ position_sec: '42', is_playing: true }, 1000), 0);
    assert.equal(computeTargetPlaybackTime({ position_sec: Number.NaN, is_playing: true }, 1000), 0);
    assert.equal(computeTargetPlaybackTime({ position_sec: Number.POSITIVE_INFINITY, is_playing: true }, 1000), 0);
  });

  it('clamps negative position_sec to 0', () => {
    assert.equal(computeTargetPlaybackTime({ position_sec: -5, is_playing: false }, 1000), 0);
  });

  it('returns paused position without adding elapsed time when is_playing is false', () => {
    const updatedAt = '2026-12-15T10:00:00.000Z';
    const nowMs = Date.parse(updatedAt) + 15_000;
    const target = computeTargetPlaybackTime(
      { position_sec: 120.5, is_playing: false, updated_at: updatedAt },
      nowMs
    );
    assert.equal(target, 120.5);
  });

  it('adds elapsed seconds since updated_at when is_playing is true', () => {
    const updatedAt = '2026-12-15T10:00:00.000Z';
    const nowMs = Date.parse(updatedAt) + 4_500;
    const target = computeTargetPlaybackTime(
      { position_sec: 30, is_playing: true, updated_at: updatedAt },
      nowMs
    );
    assert.equal(target, 34.5);
  });

  it('supports Go DTO playing field in addition to is_playing', () => {
    const updatedAt = '2026-12-15T10:00:00.000Z';
    const nowMs = Date.parse(updatedAt) + 5_000;
    assert.equal(
      computeTargetPlaybackTime(
        { playing: true, position_sec: 10, updated_at: updatedAt },
        nowMs
      ),
      15
    );
    assert.equal(
      computeTargetPlaybackTime(
        { playing: false, position_sec: 10, updated_at: updatedAt },
        nowMs
      ),
      10
    );
  });

  it('clamps elapsed time to 0 when nowMs is earlier than updated_at', () => {
    const updatedAt = '2026-12-15T10:00:10.000Z';
    const nowMs = Date.parse(updatedAt) - 3_000;
    const target = computeTargetPlaybackTime(
      { position_sec: 45, is_playing: true, updated_at: updatedAt },
      nowMs
    );
    assert.equal(target, 45);
  });

  it('falls back to base position when is_playing is true but updated_at is missing or invalid', () => {
    assert.equal(computeTargetPlaybackTime({ position_sec: 55, is_playing: true }, 10_000), 55);
    assert.equal(
      computeTargetPlaybackTime({ position_sec: 55, is_playing: true, updated_at: 'not-a-date' }, 10_000),
      55
    );
  });
});

describe('shouldSeekForSync', () => {
  it('returns false when currentTime or targetTime is not finite', () => {
    assert.equal(shouldSeekForSync(Number.NaN, 10), false);
    assert.equal(shouldSeekForSync(10, Number.POSITIVE_INFINITY), false);
    assert.equal(shouldSeekForSync(null, 10), false);
    assert.equal(shouldSeekForSync(10, undefined), false);
  });

  it('returns false when drift is within or equal to default 1.5s threshold', () => {
    assert.equal(shouldSeekForSync(10, 10), false);
    assert.equal(shouldSeekForSync(10, 11.2), false);
    assert.equal(shouldSeekForSync(11.5, 10), false);
  });

  it('returns true when drift exceeds threshold in either direction', () => {
    assert.equal(shouldSeekForSync(10, 11.6), true);
    assert.equal(shouldSeekForSync(12, 10), true);
  });

  it('respects custom thresholdSec', () => {
    assert.equal(shouldSeekForSync(10, 10.8, 0.5), true);
    assert.equal(shouldSeekForSync(10, 12.5, 3), false);
  });
});

describe('formatNobarRoomShareUrl', () => {
  it('strips trailing slashes from origin and uppercases/encodes room code', () => {
    assert.equal(
      formatNobarRoomShareUrl('https://maru.example///', ' ab3k9z '),
      'https://maru.example/nobar/AB3K9Z'
    );
    assert.equal(
      formatNobarRoomShareUrl('http://localhost:3000', 'x7p 2q'),
      'http://localhost:3000/nobar/X7P%202Q'
    );
  });

  it('returns empty string when code is empty', () => {
    assert.equal(formatNobarRoomShareUrl('https://maru.example', '   '), '');
  });
});
