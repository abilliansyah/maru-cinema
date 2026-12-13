import { NextResponse } from 'next/server';
import {
  searchMedia,
  getMediaDetailRich,
  pickBestLogoUrl,
  extractDirectors,
  extractTopCast,
  extractCertification,
  extractYouTubeTrailerKey,
  extractCollection,
  TMDB_IMAGE_BASE_URL,
} from '@/lib/tmdb';

// Bounded in-memory cache for fast repeated lookups
const MAX_CACHE_ENTRIES = 500;
const cache = new Map();

function setCache(key, value) {
  if (!cache.has(key) && cache.size >= MAX_CACHE_ENTRIES) {
    const oldestKey = cache.keys().next().value;
    if (oldestKey !== undefined) {
      cache.delete(oldestKey);
    }
  }
  cache.set(key, value);
}

const EMPTY_FALLBACK = {
  rating: null,
  tagline: '',
  logoUrl: null,
  backdropUrl: null,
  certification: null,
  directors: [],
  cast: [],
  trailerKey: null,
  collection: null,
};

export async function GET(request) {
  const { searchParams } = new URL(request.url);
  const title = searchParams.get('title');
  const year = searchParams.get('year');
  const type = searchParams.get('type') === 'series' ? 'tv' : 'movie';

  if (!title) {
    return NextResponse.json({ error: 'Title is required' }, { status: 400 });
  }

  // Bersihkan judul dari karakter tambahan, tahun, atau format slug
  const cleanTitle = title
    .replace(/[-_]/g, ' ')
    .replace(/\b(19\d\d|20\d\d)\b/g, '')
    .trim();

  const cacheKey = `${type}:${cleanTitle.toLowerCase()}:${year || ''}`;
  if (cache.has(cacheKey)) {
    return NextResponse.json(cache.get(cacheKey));
  }

  try {
    // 1. Search movie / TV on TMDB with Auto-Rotation
    const searchData = await searchMedia({ query: cleanTitle, type, year });
    const result = searchData.results?.[0];

    if (!result) {
      setCache(cacheKey, EMPTY_FALLBACK);
      return NextResponse.json(EMPTY_FALLBACK);
    }

    const tmdbId = result.id;
    const rating = result.vote_average ? parseFloat(result.vote_average.toFixed(1)) : null;
    const voteCount = result.vote_count || 0;

    // 2. Single enriched TMDB call via append_to_response
    let detailData = {};
    let detailOk = true;
    try {
      const rich = await getMediaDetailRich(type, tmdbId);
      if (rich && typeof rich === 'object') {
        detailData = rich;
      } else {
        detailOk = false;
      }
    } catch {
      detailOk = false;
    }

    const backdropPath = detailData?.backdrop_path || result.backdrop_path || null;
    const runtime =
      typeof detailData?.runtime === 'number' && detailData.runtime > 0
        ? detailData.runtime
        : Array.isArray(detailData?.episode_run_time) && detailData.episode_run_time.length > 0
          ? detailData.episode_run_time[0]
          : null;

    const payload = {
      tmdbId,
      rating: rating > 0 ? rating : null,
      voteCount,
      tagline: detailData?.tagline || '',
      logoUrl: pickBestLogoUrl(detailData?.images?.logos),
      backdropUrl: backdropPath ? `${TMDB_IMAGE_BASE_URL}/original${backdropPath}` : null,
      title: result.title || result.name || title,
      runtime,
      certification: extractCertification(detailData, type),
      directors: extractDirectors(detailData, type),
      cast: extractTopCast(detailData),
      trailerKey: extractYouTubeTrailerKey(detailData),
      collection: extractCollection(detailData),
    };

    if (detailOk) {
      setCache(cacheKey, payload);
    }
    return NextResponse.json(payload);
  } catch (err) {
    console.error('TMDB API Error:', err);
    return NextResponse.json(EMPTY_FALLBACK);
  }
}

