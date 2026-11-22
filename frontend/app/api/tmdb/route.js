import { NextResponse } from 'next/server';
import { searchMedia, getMediaDetail, getMediaImages, TMDB_IMAGE_BASE_URL } from '@/lib/tmdb';

// In-memory cache for fast repeated lookups
const cache = new Map();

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
      const fallback = { rating: null, tagline: '', logoUrl: null };
      cache.set(cacheKey, fallback);
      return NextResponse.json(fallback);
    }

    const tmdbId = result.id;
    const rating = result.vote_average ? parseFloat(result.vote_average.toFixed(1)) : null;
    const voteCount = result.vote_count || 0;

    // 2. Fetch details for tagline & images (logos) with Auto-Rotation
    const [detailData, imagesData] = await Promise.all([
      getMediaDetail(type, tmdbId).catch(() => ({})),
      getMediaImages(type, tmdbId).catch(() => ({ logos: [] })),
    ]);

    const tagline = detailData?.tagline || '';
    let logoUrl = null;

    const logos = imagesData?.logos || [];
    const bestLogo = logos.find((l) => l.iso_639_1 === 'en') || logos[0];
    if (bestLogo && bestLogo.file_path) {
      logoUrl = `${TMDB_IMAGE_BASE_URL}/w500${bestLogo.file_path}`;
    }

    const payload = {
      tmdbId,
      rating: rating > 0 ? rating : null,
      voteCount,
      tagline,
      logoUrl,
      backdropUrl: result.backdrop_path ? `${TMDB_IMAGE_BASE_URL}/original${result.backdrop_path}` : null,
      title: result.title || result.name || title,
    };

    cache.set(cacheKey, payload);
    return NextResponse.json(payload);
  } catch (err) {
    console.error('TMDB API Error:', err);
    return NextResponse.json({ rating: null, tagline: '', logoUrl: null });
  }
}

