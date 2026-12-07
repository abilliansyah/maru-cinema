import { NextResponse } from 'next/server';
import {
  getDiscoverMovies,
  getMediaDetail,
  getMediaImages,
  getMediaVideos,
  pickBestLogoUrl,
  searchMedia,
  TMDB_IMAGE_BASE_URL,
  upgradeTMDBImageUrl,
} from '@/lib/tmdb';
import { findYouTubeTrailer } from '@/lib/youtube';

const API_BASE_URL = process.env.API_BASE_URL || 'http://localhost:8080';

// In-memory cache for featured items (1 hour TTL)
let cachedFeatured = null;
let lastCacheTime = 0;
let inFlightPromise = null;
const CACHE_DURATION = 60 * 60 * 1000; // 1 jam
const CACHE_HEADERS = {
  'Cache-Control': 'public, s-maxage=300, stale-while-revalidate=3600',
};

// Helper fetch detail, logo & official YouTube trailer from TMDB with Auto-Rotation
async function getTmdbDetailAndLogo(tmdbId, mediaType = 'movie') {
  try {
    const [detailData, imagesData, videosData] = await Promise.all([
      getMediaDetail(mediaType, tmdbId).catch(() => ({})),
      getMediaImages(mediaType, tmdbId).catch(() => ({ logos: [] })),
      getMediaVideos(mediaType, tmdbId).catch(() => ({ results: [] })),
    ]);

    const tagline = detailData?.tagline || '';
    const logoUrl = pickBestLogoUrl(imagesData?.logos);
    const overview = detailData?.overview || '';
    const backdropUrl = detailData?.backdrop_path
      ? `${TMDB_IMAGE_BASE_URL}/original${detailData.backdrop_path}`
      : null;

    const videos = Array.isArray(videosData?.results) ? videosData.results : [];
    const trailerVideo =
      videos.find((v) => v.site === 'YouTube' && v.type === 'Trailer' && v.official && v.key) ||
      videos.find((v) => v.site === 'YouTube' && v.type === 'Trailer' && v.key);
    const trailerUrl = trailerVideo ? `https://www.youtube.com/watch?v=${trailerVideo.key}` : null;

    return { tagline, logoUrl, overview, backdropUrl, trailerUrl };
  } catch (e) {
    return { tagline: '', logoUrl: null, overview: '', backdropUrl: null, trailerUrl: null };
  }
}

// Helper cek apakah film ada di database lokal
async function findLocalFilm(title, currentYear) {
  const baseSlug = title
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '');

  // 1. Coba slug dengan tahun
  try {
    const r1 = await fetch(`${API_BASE_URL}/films/${baseSlug}-${currentYear}`, { cache: 'no-store' });
    if (r1.ok) return await r1.json();
  } catch {}

  // 2. Coba slug tanpa tahun
  try {
    const r2 = await fetch(`${API_BASE_URL}/films/${baseSlug}`, { cache: 'no-store' });
    if (r2.ok) return await r2.json();
  } catch {}

  // 3. Coba search title
  try {
    const r3 = await fetch(`${API_BASE_URL}/search?q=${encodeURIComponent(title)}`, { cache: 'no-store' });
    if (r3.ok) {
      const list = await r3.json();
      if (Array.isArray(list)) {
        const match = list.find((f) => (f.release_year || currentYear) === currentYear);
        if (match) return match;
      }
    }
  } catch {}

  return null;
}

async function refreshFeaturedCache() {
  if (inFlightPromise) {
    return inFlightPromise;
  }

  inFlightPromise = (async () => {
    const currentYear = new Date().getFullYear();

    // 1. Ambil film 2026 terpopuler langsung dari TMDB Discover with Auto-Rotation:
    // - Berdasarkan Popularitas (jumlah penonton/watch traffic tertinggi)
    // - Berdasarkan Reviewer Terbanyak (vote_count.desc)
    const [popData, votesData] = await Promise.all([
      getDiscoverMovies({ year: currentYear, sortBy: 'popularity.desc', page: 1 }).catch(() => ({ results: [] })),
      getDiscoverMovies({ year: currentYear, sortBy: 'vote_count.desc', page: 1 }).catch(() => ({ results: [] })),
    ]);

    // Satukan dan hapus duplikat
    const tmdbMap = new Map();
    [...(popData?.results || []), ...(votesData?.results || [])].forEach((m) => {
      if (m && m.id) tmdbMap.set(m.id, m);
    });

    // 2. Cocokkan film-film top TMDB dengan database lokal FilmStream
    const matchedItems = [];
    for (const tmdb of tmdbMap.values()) {
      const localFilm = await findLocalFilm(tmdb.title, currentYear);
      if (!localFilm) continue;

      const rating = tmdb.vote_average ? parseFloat(tmdb.vote_average.toFixed(1)) : 0;
      const voteCount = tmdb.vote_count || 0;
      const popularity = tmdb.popularity || 0;

      // ── LOGIKA RANKING 3 VARIABEL SESUAI PERMINTAAN USER ──
      // 1. Tahun Film: Wajib tahun sekarang (2026)
      // 2. Jumlah Reviewer: voteCount
      // 3. Rating Tinggi: rating (misal The Odyssey rating 8.0)
      // 4. Popularitas / Jumlah Watch yang banyak: popularity
      const rankingScore = (popularity * 3) + (voteCount * 0.5) + (rating * 100);

      const {
        tagline,
        logoUrl,
        overview: detailOverview,
        backdropUrl: detailBackdropUrl,
        trailerUrl,
      } = await getTmdbDetailAndLogo(tmdb.id, 'movie');

      matchedItems.push({
        ...localFilm,
        type: 'film',
        release_year: currentYear,
        rating: rating > 0 ? rating : null,
        voteCount,
        popularity,
        rankingScore,
        tagline,
        logoUrl,
        overview: tmdb.overview || detailOverview || localFilm.synopsis || '',
        backdropUrl: upgradeTMDBImageUrl(
          detailBackdropUrl ||
            (tmdb.backdrop_path ? `${TMDB_IMAGE_BASE_URL}/original${tmdb.backdrop_path}` : localFilm.poster_url),
          'original'
        ),
        trailer_url: trailerUrl || localFilm.trailer_url || null,
        genres: Array.isArray(localFilm.genres) ? localFilm.genres : [],
      });
    }

    // 3. Urutkan berdasarkan Skor Popularitas (Jumlah Watch + Reviewer + Rating) Tertinggi
    matchedItems.sort((a, b) => b.rankingScore - a.rankingScore);

    // 4. Tambahan Serial TV tahun sekarang yang populer untuk variasi
    try {
      const seriesRes = await fetch(`${API_BASE_URL}/series?year=${currentYear}&limit=15&offset=0`, { cache: 'no-store' });
      if (seriesRes.ok) {
        const seriesData = await seriesRes.json();
        const list = Array.isArray(seriesData) ? seriesData : seriesData?.series || [];
        for (const s of list.slice(0, 5)) {
          const sRating = parseFloat(s.vote_average) || 0;
          matchedItems.push({
            ...s,
            type: 'series',
            release_year: currentYear,
            rating: sRating > 0 ? sRating : null,
            voteCount: 100,
            popularity: 50,
            rankingScore: (sRating * 100) + 50,
            tagline: '',
            logoUrl: null,
            backdropUrl: upgradeTMDBImageUrl(s.backdrop_path || s.poster_path || s.poster_url, 'original'),
            genres: Array.isArray(s.genres) ? s.genres : [],
          });
        }
      }
    } catch {}

    const heroSlides = matchedItems.slice(0, 8);
    const resolvedHeroSlides = await Promise.all(
      heroSlides.map(async (item) => {
        let enriched = {
          ...item,
          backdropUrl: upgradeTMDBImageUrl(item.backdropUrl, 'original'),
        };

        if ((!enriched.logoUrl || !enriched.tagline) && enriched.title) {
          try {
            const mediaType = enriched.type === 'series' ? 'tv' : 'movie';
            const searchRes = await searchMedia({
              query: enriched.title,
              type: mediaType,
              year: enriched.release_year || enriched.first_air_year,
            });
            const match = searchRes?.results?.[0];
            if (match?.id) {
              const tmdbMeta = await getTmdbDetailAndLogo(match.id, mediaType);
              const candidateBackdrop =
                tmdbMeta.backdropUrl ||
                (match.backdrop_path ? `${TMDB_IMAGE_BASE_URL}/original${match.backdrop_path}` : enriched.backdropUrl);

              enriched = {
                ...enriched,
                logoUrl: tmdbMeta.logoUrl || enriched.logoUrl,
                tagline: tmdbMeta.tagline || enriched.tagline,
                backdropUrl: upgradeTMDBImageUrl(candidateBackdrop, 'original'),
                overview: enriched.overview || tmdbMeta.overview || match.overview || enriched.synopsis || '',
                trailer_url: tmdbMeta.trailerUrl || enriched.trailer_url || null,
              };
            }
          } catch {}
        }

        if (enriched.trailer_url) return enriched;
        const resolvedUrl = await findYouTubeTrailer(
          enriched.title,
          enriched.release_year || enriched.first_air_year,
          enriched.type
        );
        return resolvedUrl ? { ...enriched, trailer_url: resolvedUrl } : enriched;
      })
    );

    const payload = {
      currentYear,
      heroSlides: resolvedHeroSlides,
      popularThisYear: matchedItems.slice(0, 20),
      allRanked: matchedItems,
    };

    cachedFeatured = payload;
    lastCacheTime = Date.now();
    return payload;
  })();

  try {
    return await inFlightPromise;
  } finally {
    inFlightPromise = null;
  }
}

export async function GET() {
  const now = Date.now();
  if (cachedFeatured && now - lastCacheTime < CACHE_DURATION) {
    return NextResponse.json(cachedFeatured, { headers: CACHE_HEADERS });
  }

  if (cachedFeatured) {
    refreshFeaturedCache().catch(() => {});
    return NextResponse.json(cachedFeatured, { headers: CACHE_HEADERS });
  }

  try {
    const data = await refreshFeaturedCache();
    return NextResponse.json(data, { headers: CACHE_HEADERS });
  } catch (err) {
    console.error('Featured API Error:', err);
    return NextResponse.json({ heroSlides: [], popularThisYear: [] });
  }
}

