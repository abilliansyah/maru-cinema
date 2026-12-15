/**
 * Pure drift-tolerant playback sync and share-link helpers for Nobar watch parties.
 */

/**
 * Computes the expected playback position (in seconds) for a Nobar room state
 * at `nowMs`, accounting for elapsed wall-clock time while playing.
 */
export function computeTargetPlaybackTime(state, nowMs = Date.now()) {
  if (!state || typeof state.position_sec !== 'number' || !Number.isFinite(state.position_sec)) {
    return 0;
  }

  const pos = Math.max(0, state.position_sec);
  const isPlaying = Boolean(state.playing ?? state.is_playing);
  if (!isPlaying) {
    return pos;
  }

  const updatedAtMs = state.updated_at ? Date.parse(state.updated_at) : Number.NaN;
  if (!Number.isFinite(updatedAtMs) || !Number.isFinite(nowMs)) {
    return pos;
  }

  const elapsed = Math.max(0, (nowMs - updatedAtMs) / 1000);
  return pos + elapsed;
}

/**
 * Returns true when `currentTime` drifts from `targetTime` beyond `thresholdSec`.
 */
export function shouldSeekForSync(currentTime, targetTime, thresholdSec = 1.5) {
  if (!Number.isFinite(currentTime) || !Number.isFinite(targetTime)) {
    return false;
  }
  return Math.abs(currentTime - targetTime) > thresholdSec;
}

/**
 * Formats an invite URL for a Nobar watch-party room.
 */
export function formatNobarRoomShareUrl(origin, code) {
  const cleanOrigin = String(origin || '').trim().replace(/\/+$/, '');
  const cleanCode = String(code || '').trim().toUpperCase();
  if (!cleanCode) return '';
  return `${cleanOrigin}/nobar/${encodeURIComponent(cleanCode)}`;
}
