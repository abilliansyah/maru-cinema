const YOUTUBE_SEARCH_TIMEOUT_MS = 3000;
const VIDEO_ID_PATTERN = /"videoId":"([a-zA-Z0-9_-]{11})"/;
const YOUTUBE_KEY_PATTERN = /^[a-zA-Z0-9_-]{6,20}$/;
const YOUTUBE_EMBED_HOSTS = new Set([
  'youtube.com',
  'www.youtube.com',
  'm.youtube.com',
  'youtube-nocookie.com',
  'www.youtube-nocookie.com',
  'youtu.be',
]);
const VIMEO_EMBED_HOST = 'player.vimeo.com';
const USER_AGENT =
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36';

function buildYouTubeEmbedUrl(videoId, autoplay = false) {
  return `https://www.youtube-nocookie.com/embed/${videoId}?${autoplay ? 'autoplay=1&' : ''}rel=0`;
}

function extractYouTubeVideoId(parsed) {
  const host = parsed.hostname.toLowerCase();
  const segments = parsed.pathname.split('/').filter(Boolean);

  if (host === 'youtu.be') {
    const candidate = segments.length === 1 ? segments[0] : '';
    return YOUTUBE_KEY_PATTERN.test(candidate) ? candidate : null;
  }

  if (parsed.pathname === '/watch') {
    const candidate = (parsed.searchParams.get('v') || '').trim();
    return YOUTUBE_KEY_PATTERN.test(candidate) ? candidate : null;
  }

  if (
    (segments[0] === 'embed' || segments[0] === 'shorts') &&
    segments.length === 2
  ) {
    const candidate = segments[1];
    return YOUTUBE_KEY_PATTERN.test(candidate) ? candidate : null;
  }

  return null;
}

/**
 * Resolve and harden a trailer embed URL from a TMDB YouTube key or allowlisted video URL.
 */
export function resolveTrailerEmbed({ youtubeKey = null, embedUrl = null, autoplay = false } = {}) {
  if (typeof youtubeKey === 'string') {
    const trimmedKey = youtubeKey.trim();
    if (YOUTUBE_KEY_PATTERN.test(trimmedKey)) {
      return buildYouTubeEmbedUrl(trimmedKey, autoplay);
    }
  }

  if (typeof embedUrl === 'string') {
    const trimmedUrl = embedUrl.trim();
    if (trimmedUrl) {
      let parsed;
      try {
        parsed = new URL(trimmedUrl);
      } catch {
        return null;
      }

      if (parsed.protocol !== 'https:') {
        return null;
      }

      const host = parsed.hostname.toLowerCase();
      if (YOUTUBE_EMBED_HOSTS.has(host)) {
        const videoId = extractYouTubeVideoId(parsed);
        return videoId ? buildYouTubeEmbedUrl(videoId, autoplay) : null;
      }

      if (host === VIMEO_EMBED_HOST) {
        if (parsed.pathname.startsWith('/video/') && parsed.pathname.length > '/video/'.length) {
          return parsed.toString();
        }
        return null;
      }

      return null;
    }
  }

  return null;
}

/**
 * Check whether a valid, allowlisted trailer embed can be resolved.
 */
export function hasValidTrailer({ youtubeKey = null, embedUrl = null } = {}) {
  return Boolean(resolveTrailerEmbed({ youtubeKey, embedUrl }));
}

/**
 * Search YouTube for an official trailer URL when a local item lacks one.
 */
export async function findYouTubeTrailer(title, year, mediaType = 'movie', fetchImpl = fetch) {
  const trimmedTitle = title ? String(title).trim() : '';
  if (!trimmedTitle) {
    return null;
  }

  const query = `${trimmedTitle} ${year ? year + ' ' : ''}${mediaType === 'series' ? 'series ' : ''}official trailer`;
  const url = `https://www.youtube.com/results?search_query=${encodeURIComponent(query)}`;

  const controller = new AbortController();
  const timeoutId = setTimeout(() => controller.abort(), YOUTUBE_SEARCH_TIMEOUT_MS);

  try {
    const res = await fetchImpl(url, {
      signal: controller.signal,
      headers: {
        'User-Agent': USER_AGENT,
      },
    });

    if (!res || !res.ok) {
      return null;
    }

    const html = await res.text();
    const match = VIDEO_ID_PATTERN.exec(html);
    return match ? `https://www.youtube.com/watch?v=${match[1]}` : null;
  } catch {
    return null;
  } finally {
    clearTimeout(timeoutId);
  }
}
