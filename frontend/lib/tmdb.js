/**
 * TMDB API Client with Auto-Rotation & Failover
 * Supports multiple API key pools. If a key hits rate limiting (429)
 * or expiration (401), automatically rotates to the next backup key without downtime.
 */

import { extractPersonCredits, extractCollectionParts } from './exploreHelpers.js';

const TMDB_BASE_URL = 'https://api.themoviedb.org/3';
export const TMDB_IMAGE_BASE_URL = 'https://image.tmdb.org/t/p';

class TMDBKeyManager {
  constructor() {
    this.keys = this._initKeys();
    this.currentIndex = 0;
  }

  _initKeys() {
    let rawKeys = [];
    if (process.env.TMDB_API_KEYS) {
      rawKeys = process.env.TMDB_API_KEYS.split(',').map((k) => k.trim()).filter(Boolean);
    } else if (process.env.TMDB_API_KEY) {
      rawKeys = [process.env.TMDB_API_KEY.trim()];
    }

    const uniqueKeys = Array.from(new Set(rawKeys));

    if (uniqueKeys.length === 0) {
      console.warn('[TMDB Auto-Rotation] No TMDB API keys configured. Set TMDB_API_KEYS in your environment.');
    }

    return uniqueKeys.map((key) => ({
      key,
      status: 'active', // 'active' | 'rate_limited' | 'invalid'
      rateLimitedUntil: 0,
      successCount: 0,
      errorCount: 0,
      lastUsed: 0,
    }));
  }

  // Get active key that is not currently rate-limited
  getActiveKey() {
    const total = this.keys.length;
    if (total === 0) {
      throw new Error('No TMDB API keys configured. Please set TMDB_API_KEYS in your environment.');
    }

    const now = Date.now();

    for (let i = 0; i < total; i++) {
      const idx = (this.currentIndex + i) % total;
      const entry = this.keys[idx];

      // Reset rate-limited status if cooldown period has passed
      if (entry.status === 'rate_limited' && now > entry.rateLimitedUntil) {
        entry.status = 'active';
        entry.rateLimitedUntil = 0;
      }

      if (entry.status === 'active') {
        this.currentIndex = idx;
        entry.lastUsed = now;
        return entry.key;
      }
    }

    // If all keys are rate-limited, fall back to the first key
    console.warn('[TMDB Auto-Rotation] All TMDB keys are currently rate-limited, using fallback key.');
    return this.keys[0].key;
  }

  // Mark problematic key and rotate to next key
  reportFailure(failedKey, statusCode) {
    if (this.keys.length === 0) return;
    const entry = this.keys.find((k) => k.key === failedKey);
    if (!entry) return;

    entry.errorCount++;
    if (statusCode === 429) {
      // 5-minute cooldown for rate limits
      entry.status = 'rate_limited';
      entry.rateLimitedUntil = Date.now() + 5 * 60 * 1000;
      console.warn(`[TMDB Auto-Rotation] Key ...${failedKey.slice(-4)} hit HTTP 429 (Rate Limit). Rotating to backup key...`);
    } else if (statusCode === 401) {
      // Key expired or invalid
      entry.status = 'invalid';
      console.warn(`[TMDB Auto-Rotation] Key ...${failedKey.slice(-4)} is invalid (HTTP 401). Deactivating key.`);
    }

    // Advance index to next key
    this.currentIndex = (this.currentIndex + 1) % this.keys.length;
  }

  reportSuccess(key) {
    const entry = this.keys.find((k) => k.key === key);
    if (entry) {
      entry.successCount++;
    }
  }

  getStatus() {
    const activeKey = this.keys[this.currentIndex]?.key;
    return {
      activeKeyMasked: activeKey ? `...${activeKey.slice(-4)}` : 'none',
      totalKeys: this.keys.length,
      keys: this.keys.map((k, idx) => ({
        index: idx,
        keyMasked: `...${k.key.slice(-4)}`,
        status: k.status,
        rateLimitedUntil: k.rateLimitedUntil ? new Date(k.rateLimitedUntil).toISOString() : null,
        successCount: k.successCount,
        errorCount: k.errorCount,
        isCurrent: idx === this.currentIndex,
      })),
    };
  }
}

// Singleton key manager
const keyManager = new TMDBKeyManager();

/**
 * Main fetch wrapper with auto-rotation retry
 */
export async function fetchTMDB(endpoint, params = {}, options = {}) {
  const maxAttempts = keyManager.keys.length;
  if (maxAttempts === 0) {
    throw new Error('No TMDB API keys configured. Set TMDB_API_KEYS environment variable.');
  }

  for (let attempt = 0; attempt < maxAttempts; attempt++) {
    const apiKey = keyManager.getActiveKey();
    const queryParams = new URLSearchParams({
      api_key: apiKey,
      ...params,
    });

    const url = `${TMDB_BASE_URL}${endpoint}?${queryParams.toString()}`;

    try {
      const res = await fetch(url, options);

      if (res.status === 429 || res.status === 401) {
        keyManager.reportFailure(apiKey, res.status);
        continue; // Retry with the next key
      }

      if (!res.ok) {
        throw new Error(`TMDB HTTP ${res.status}`);
      }

      keyManager.reportSuccess(apiKey);
      return await res.json();
    } catch (err) {
      if (attempt === maxAttempts - 1) {
        throw err;
      }
      keyManager.reportFailure(apiKey, 500);
    }
  }

  throw new Error('All TMDB API keys failed.');
}

/**
 * Discover movies by year & sort criteria
 */
export async function getDiscoverMovies({ year, sortBy = 'popularity.desc', page = 1 }) {
  return fetchTMDB('/discover/movie', {
    primary_release_year: year,
    sort_by: sortBy,
    page,
  });
}

/**
 * Fetch Movie / TV Details
 */
export async function getMediaDetail(type, id) {
  return fetchTMDB(`/${type}/${id}`, { language: 'en-US' }, { next: { revalidate: 86400 } });
}

/**
 * Fetch Movie / TV Images (Logos & Backdrops)
 */
export async function getMediaImages(type, id) {
  return fetchTMDB(
    `/${type}/${id}/images`,
    { include_image_language: 'en,null,id' },
    { next: { revalidate: 86400 } }
  );
}

/**
 * Fetch Movie / TV Videos (Trailers, Teasers, etc.)
 */
export async function getMediaVideos(type, id) {
  return fetchTMDB(`/${type}/${id}/videos`, { language: 'en-US' }, { next: { revalidate: 86400 } });
}

/**
 * Fetch enriched Movie / TV Details in a single TMDB call via append_to_response
 */
export async function getMediaDetailRich(type, id) {
  const mediaType = type === 'tv' ? 'tv' : 'movie';
  const appendFields =
    mediaType === 'tv'
      ? 'images,credits,videos,content_ratings'
      : 'images,credits,videos,release_dates';

  return fetchTMDB(
    `/${mediaType}/${id}`,
    {
      language: 'en-US',
      append_to_response: appendFields,
      include_image_language: 'en,null,id',
    },
    { next: { revalidate: 86400 } }
  );
}

/**
 * Extract directors (movie) or creators / executive producers (tv) from rich detail payload
 */
export function extractDirectors(detailData, type = 'movie') {
  if (!detailData || typeof detailData !== 'object') return [];

  const uniqueNames = (items) => {
    const seen = new Set();
    const out = [];
    for (const item of items) {
      const name = typeof item?.name === 'string' ? item.name.trim() : '';
      if (name && !seen.has(name)) {
        seen.add(name);
        out.push(name);
      }
    }
    return out;
  };

  if (type === 'tv') {
    const creators = Array.isArray(detailData.created_by)
      ? uniqueNames(detailData.created_by)
      : [];
    if (creators.length > 0) return creators;

    const crew = Array.isArray(detailData.credits?.crew) ? detailData.credits.crew : [];
    return uniqueNames(crew.filter((c) => c?.job === 'Executive Producer')).slice(0, 3);
  }

  const crew = Array.isArray(detailData.credits?.crew) ? detailData.credits.crew : [];
  return uniqueNames(crew.filter((c) => c?.job === 'Director'));
}

/**
 * Extract top billed cast members with w185 profile URLs
 */
export function extractTopCast(detailData, limit = 12) {
  const cast = Array.isArray(detailData?.credits?.cast) ? detailData.credits.cast : [];
  if (cast.length === 0) return [];

  return cast.slice(0, Math.max(0, limit)).map((member) => ({
    id: member.id,
    name: member.name || '',
    character: member.character || '',
    profileUrl: member.profile_path
      ? `${TMDB_IMAGE_BASE_URL}/w185${member.profile_path}`
      : null,
  }));
}

/**
 * Extract age certification / content rating with country priority: ID -> US -> first non-empty
 */
export function extractCertification(detailData, type = 'movie') {
  if (!detailData || typeof detailData !== 'object') return null;

  if (type === 'tv') {
    const results = Array.isArray(detailData.content_ratings?.results)
      ? detailData.content_ratings.results
      : [];
    const getRating = (entry) => (typeof entry?.rating === 'string' ? entry.rating.trim() : '');

    for (const code of ['ID', 'US']) {
      const match = results.find((r) => r?.iso_3166_1 === code && getRating(r));
      if (match) return getRating(match);
    }
    const fallback = results.find((r) => getRating(r));
    return fallback ? getRating(fallback) : null;
  }

  const results = Array.isArray(detailData.release_dates?.results)
    ? detailData.release_dates.results
    : [];
  const getCert = (entry) => {
    if (!Array.isArray(entry?.release_dates)) return '';
    for (const rd of entry.release_dates) {
      if (typeof rd?.certification === 'string' && rd.certification.trim().length > 0) {
        return rd.certification.trim();
      }
    }
    return '';
  };

  for (const code of ['ID', 'US']) {
    const match = results.find((r) => r?.iso_3166_1 === code && getCert(r));
    if (match) return getCert(match);
  }
  const fallback = results.find((r) => getCert(r));
  return fallback ? getCert(fallback) : null;
}

/**
 * Extract best YouTube trailer key: Official Trailer > Trailer > Teaser (ignores non-YouTube sites)
 */
export function extractYouTubeTrailerKey(detailData) {
  const videos = Array.isArray(detailData?.videos?.results) ? detailData.videos.results : [];
  const ytVideos = videos.filter(
    (v) => v && v.site === 'YouTube' && typeof v.key === 'string' && v.key.trim().length > 0
  );
  if (ytVideos.length === 0) return null;

  const picked =
    ytVideos.find((v) => v.type === 'Trailer' && v.official === true) ||
    ytVideos.find((v) => v.type === 'Trailer') ||
    ytVideos.find((v) => v.type === 'Teaser' && v.official === true) ||
    ytVideos.find((v) => v.type === 'Teaser');

  return picked ? picked.key.trim() : null;
}

/**
 * Extract franchise/collection metadata from belongs_to_collection
 */
export function extractCollection(detailData) {
  const col = detailData?.belongs_to_collection;
  if (!col || typeof col !== 'object' || !col.id || !col.name) return null;

  return {
    id: col.id,
    name: col.name,
    posterUrl: col.poster_path ? `${TMDB_IMAGE_BASE_URL}/w500${col.poster_path}` : null,
    backdropUrl: col.backdrop_path ? `${TMDB_IMAGE_BASE_URL}/original${col.backdrop_path}` : null,
  };
}

/**
 * Upgrade a TMDB image URL to a target resolution (default: 'original').
 * Non-TMDB URLs are returned unchanged.
 */
export function upgradeTMDBImageUrl(url, size = 'original') {
  if (!url || typeof url !== 'string') return url || '';
  const match = url.match(/^https?:\/\/image\.tmdb\.org\/t\/p\/[^/]+\/(.+)$/);
  if (!match) return url;
  return `${TMDB_IMAGE_BASE_URL}/${size}/${match[1]}`;
}

/**
 * Pick the highest-quality official title logo from TMDB /images logos array.
 * Prefers PNG over SVG, then English > language-neutral > other languages,
 * tie-breaking by vote_average and vote_count.
 */
export function pickBestLogoUrl(logos) {
  if (!Array.isArray(logos) || logos.length === 0) return null;

  const valid = logos.filter(
    (l) => l && typeof l.file_path === 'string' && l.file_path.trim().length > 0
  );
  if (valid.length === 0) return null;

  const pngs = valid.filter((l) => !l.file_path.toLowerCase().endsWith('.svg'));
  const candidates = pngs.length > 0 ? pngs : valid;

  const langRank = (iso) => {
    if (iso === 'en') return 2;
    if (iso == null || iso === '') return 1;
    return 0;
  };

  candidates.sort((a, b) => {
    const langDiff = langRank(b.iso_639_1) - langRank(a.iso_639_1);
    if (langDiff !== 0) return langDiff;
    const avgDiff = (Number(b.vote_average) || 0) - (Number(a.vote_average) || 0);
    if (avgDiff !== 0) return avgDiff;
    return (Number(b.vote_count) || 0) - (Number(a.vote_count) || 0);
  });

  const best = candidates[0];
  return `${TMDB_IMAGE_BASE_URL}/original${best.file_path}`;
}

/**
 * Search Movie / TV by title
 */
export async function searchMedia({ query, type = 'movie', year }) {
  const params = {
    query,
    include_adult: 'false',
    language: 'en-US',
  };
  if (year && type === 'movie') params.year = year;
  if (year && type === 'tv') params.first_air_date_year = year;

  return fetchTMDB(`/search/${type}`, params, { next: { revalidate: 86400 } });
}

function parsePositiveInt(value) {
  if (value == null || typeof value === 'boolean') return null;
  const str = String(value).trim();
  if (!str) return null;
  const num = Number(str);
  return Number.isInteger(num) && num > 0 ? num : null;
}

/**
 * Fetch TMDB person profile and normalized combined credits for Explore view.
 */
export async function getPersonExploreData(personId, queryName, roleFilter = 'all') {
  let resolvedId = parsePositiveInt(personId);
  const trimmedName = typeof queryName === 'string' ? queryName.trim() : '';

  if (!resolvedId) {
    if (!trimmedName) return null;
    const searchData = await fetchTMDB(
      '/search/person',
      {
        query: trimmedName,
        include_adult: 'false',
        language: 'en-US',
      },
      { next: { revalidate: 86400 } }
    );
    resolvedId = parsePositiveInt(searchData?.results?.[0]?.id);
    if (!resolvedId) return null;
  }

  const person = await fetchTMDB(
    `/person/${resolvedId}`,
    {
      append_to_response: 'combined_credits',
      language: 'en-US',
    },
    { next: { revalidate: 86400 } }
  );

  if (!person || !person.id) return null;

  return {
    kind: 'person',
    id: person.id,
    title: person.name || trimmedName || '',
    subtitle: roleFilter === 'crew' ? 'Sutradara & Kreator' : 'Pemeran',
    biography: person.biography || '',
    imageUrl: person.profile_path ? `${TMDB_IMAGE_BASE_URL}/w500${person.profile_path}` : null,
    backdropUrl: null,
    items: extractPersonCredits(person, roleFilter, 24),
  };
}

/**
 * Fetch TMDB collection metadata and chronologically sorted film parts for Explore view.
 */
export async function getCollectionExploreData(collectionId) {
  const resolvedId = parsePositiveInt(collectionId);
  if (!resolvedId) return null;

  const col = await fetchTMDB(
    `/collection/${resolvedId}`,
    { language: 'en-US' },
    { next: { revalidate: 86400 } }
  );

  if (!col || !col.id) return null;

  return {
    kind: 'collection',
    id: col.id,
    title: col.name || '',
    subtitle: 'Koleksi Franchise',
    biography: col.overview || '',
    imageUrl: col.poster_path ? `${TMDB_IMAGE_BASE_URL}/w500${col.poster_path}` : null,
    backdropUrl: col.backdrop_path ? `${TMDB_IMAGE_BASE_URL}/original${col.backdrop_path}` : null,
    items: extractCollectionParts(col),
  };
}

/**
 * Returns health status of the key manager
 */
export function getTMDBKeyStatus() {
  return keyManager.getStatus();
}

export { TMDBKeyManager };

