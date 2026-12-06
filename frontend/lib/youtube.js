const YOUTUBE_SEARCH_TIMEOUT_MS = 3000;
const VIDEO_ID_PATTERN = /"videoId":"([a-zA-Z0-9_-]{11})"/;
const USER_AGENT =
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36';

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
