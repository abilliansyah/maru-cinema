/**
 * Shares a link via Web Share API when available, falling back to clipboard copy.
 * Returns 'shared' | 'copied' | 'cancelled' | 'error'.
 */
export async function shareOrCopyLink({ title = '', text = '', url = '' } = {}, env = globalThis) {
  const targetUrl = typeof url === 'string' ? url.trim() : '';
  if (!targetUrl) return 'error';

  const nav = env?.navigator;
  if (nav && typeof nav.share === 'function') {
    try {
      await nav.share({ title, text, url: targetUrl });
      return 'shared';
    } catch (err) {
      if (err && err.name === 'AbortError') {
        return 'cancelled';
      }
      // Fall through to clipboard copy when native share fails
    }
  }

  if (nav?.clipboard && typeof nav.clipboard.writeText === 'function') {
    try {
      await nav.clipboard.writeText(targetUrl);
      return 'copied';
    } catch {
      return 'error';
    }
  }

  return 'error';
}
