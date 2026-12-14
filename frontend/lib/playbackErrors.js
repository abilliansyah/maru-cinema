/**
 * Pure playback error classification & Indonesian message helpers.
 */

const SESSION_EXPIRED_CODE = 'idlix_session_expired';
const LEGACY_SESSION_EXPIRED_RE =
  /verification_required|play-info\s+http\s+(?:401|403)|claim\s+session\s+http\s+(?:401|403)|redeem\s+session\s+http\s+(?:401|403)/i;

/**
 * Returns true if a playback error indicates that the upstream IDLIX session/cookie
 * is expired or requires browser verification.
 */
export function isSessionExpiredPlaybackError(err) {
  if (!err || typeof err !== 'object') return false;
  const code = err.code || (err.data && typeof err.data === 'object' ? err.data.code : null);
  if (code === SESSION_EXPIRED_CODE) return true;
  const msg = typeof err.message === 'string' ? err.message : '';
  return LEGACY_SESSION_EXPIRED_RE.test(msg);
}

/**
 * Returns true only for transient 502 upstream errors when attempts remain.
 * Session-expired 502 errors fail fast without retrying.
 */
export function shouldRetryPlaybackError(err, attempt, maxAttempts = 3) {
  if (!err || typeof err !== 'object') return false;
  if (attempt >= maxAttempts) return false;
  if (err.status !== 502) return false;
  if (isSessionExpiredPlaybackError(err)) return false;
  return true;
}

/**
 * Formats a playback error into a structured Indonesian UI descriptor.
 */
export function formatPlaybackError(err, mediaType = 'film') {
  const isSeries = mediaType === 'series';
  const noun = isSeries ? 'episode ini' : 'film ini';

  if (isSessionExpiredPlaybackError(err)) {
    return {
      title: 'Sesi Sumber Video Kedaluwarsa',
      message:
        'Cookie sesi IDLIX sudah tidak berlaku atau memerlukan verifikasi baru. Silakan perbarui cookie dari browser melalui halaman Admin, lalu coba putar kembali.',
      isSessionExpired: true,
      canRetry: true,
    };
  }

  const status = err?.status;
  if (status === 403) {
    return {
      title: isSeries ? 'Episode Tidak Tersedia' : 'Film Tidak Tersedia',
      message: `Maaf, ${noun} tidak tersedia untuk diputar saat ini.`,
      isSessionExpired: false,
      canRetry: false,
    };
  }

  if (status === 404) {
    return {
      title: isSeries ? 'Stream Episode Tidak Ditemukan' : 'Stream Film Tidak Ditemukan',
      message: `Sumber video untuk ${noun} belum tersedia atau tidak ditemukan.`,
      isSessionExpired: false,
      canRetry: false,
    };
  }

  if (status === 502) {
    return {
      title: 'Server Streaming Sedang Sibuk',
      message:
        'Server sumber video sedang sibuk atau mengalami gangguan sementara. Silakan tunggu beberapa detik lalu coba lagi.',
      isSessionExpired: false,
      canRetry: true,
    };
  }

  const fallbackMsg =
    typeof err?.message === 'string' && err.message.trim()
      ? err.message.trim()
      : `Gagal menyiapkan pemutaran untuk ${noun}. Silakan coba lagi.`;

  return {
    title: 'Tidak Dapat Memutar Video',
    message: fallbackMsg,
    isSessionExpired: false,
    canRetry: true,
  };
}
