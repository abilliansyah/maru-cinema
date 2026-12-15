const TMDB_POSTER_W500_BASE = 'https://image.tmdb.org/t/p/w500';
const PRIORITY_CREW_JOBS = new Set(['Director', 'Creator', 'Executive Producer']);

function parseYear(rawDate) {
  if (typeof rawDate === 'number' && Number.isInteger(rawDate) && rawDate > 0) {
    return rawDate;
  }
  if (typeof rawDate !== 'string') {
    return null;
  }
  const match = /^(\d{4})/.exec(rawDate.trim());
  if (!match) {
    return null;
  }
  const year = Number.parseInt(match[1], 10);
  return Number.isFinite(year) ? year : null;
}

function formatVoteAverage(rawVote) {
  if (typeof rawVote !== 'number' || !Number.isFinite(rawVote) || rawVote <= 0) {
    return null;
  }
  return Math.round(rawVote * 10) / 10;
}

function buildPosterUrl(posterPath) {
  if (typeof posterPath !== 'string') {
    return null;
  }
  const trimmed = posterPath.trim();
  if (!trimmed) {
    return null;
  }
  const normalizedPath = trimmed.startsWith('/') ? trimmed : `/${trimmed}`;
  return `${TMDB_POSTER_W500_BASE}${normalizedPath}`;
}

function normalizeCandidateType(rawType) {
  if (typeof rawType !== 'string') {
    return null;
  }
  const lowered = rawType.trim().toLowerCase();
  if (lowered === 'film' || lowered === 'movie') {
    return 'film';
  }
  if (lowered === 'series' || lowered === 'tv') {
    return 'series';
  }
  return null;
}

function extractCandidateYear(candidate) {
  if (!candidate || typeof candidate !== 'object') {
    return null;
  }
  const raw =
    candidate.release_year ??
    candidate.first_air_date_year ??
    candidate.first_air_year ??
    candidate.year;
  if (raw == null || raw === '') {
    return null;
  }
  const numeric = typeof raw === 'number' ? raw : Number.parseInt(String(raw).trim(), 10);
  return Number.isFinite(numeric) && numeric > 0 ? numeric : null;
}

/**
 * Normalize a film or series title for tolerant local-catalog comparison.
 * @param {string} title
 * @returns {string}
 */
export function normalizeTitleForMatch(title) {
  if (typeof title !== 'string' || !title) {
    return '';
  }
  return title
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s]/gu, ' ')
    .replace(/\s+/g, ' ')
    .trim();
}

/**
 * Extract, deduplicate, and rank TMDB person combined credits into film/series items.
 * @param {object|null|undefined} personData
 * @param {'all'|'cast'|'crew'} [roleFilter='all']
 * @param {number} [limit=24]
 * @returns {Array<{ tmdbId: number, mediaType: 'film'|'series', title: string, year: number|null, posterUrl: string|null, voteAverage: number|null, roleLabel: string }>}
 */
export function extractPersonCredits(personData, roleFilter = 'all', limit = 24) {
  const combined = personData?.combined_credits;
  if (!combined || typeof combined !== 'object') {
    return [];
  }

  const castList = Array.isArray(combined.cast) ? combined.cast : [];
  const crewList = Array.isArray(combined.crew) ? combined.crew : [];

  const selectedEntries = [];

  if (roleFilter === 'cast' || roleFilter === 'all') {
    for (const entry of castList) {
      selectedEntries.push({
        entry,
        role: typeof entry?.character === 'string' ? entry.character.trim() : '',
      });
    }
  }

  if (roleFilter === 'crew' || roleFilter === 'all') {
    let crewSource = crewList;
    if (roleFilter === 'crew') {
      const priorityCrew = crewList.filter((c) => PRIORITY_CREW_JOBS.has(c?.job));
      if (priorityCrew.length > 0) {
        crewSource = priorityCrew;
      }
    }
    for (const entry of crewSource) {
      selectedEntries.push({
        entry,
        role: typeof entry?.job === 'string' ? entry.job.trim() : '',
      });
    }
  }

  const deduped = new Map();

  for (const { entry, role } of selectedEntries) {
    if (!entry || entry.id == null) {
      continue;
    }

    const isTv = entry.media_type === 'tv';
    const mediaType = isTv ? 'series' : 'film';
    const rawTitle = isTv
      ? entry.name || entry.original_name || entry.title || ''
      : entry.title || entry.original_title || entry.name || '';
    const title = typeof rawTitle === 'string' ? rawTitle.trim() : '';
    if (!title) {
      continue;
    }

    const year = parseYear(isTv ? entry.first_air_date : entry.release_date);
    const posterUrl = buildPosterUrl(entry.poster_path);
    const voteAverage = formatVoteAverage(entry.vote_average);
    const popularity =
      typeof entry.popularity === 'number' && Number.isFinite(entry.popularity) ? entry.popularity : 0;
    const voteCount =
      typeof entry.vote_count === 'number' && Number.isFinite(entry.vote_count) ? entry.vote_count : 0;

    const key = `${mediaType}:${entry.id}`;
    const existing = deduped.get(key);

    if (!existing) {
      const roles = new Set();
      if (role) roles.add(role);
      deduped.set(key, {
        tmdbId: entry.id,
        mediaType,
        title,
        year,
        posterUrl,
        voteAverage,
        roles,
        _popularity: popularity,
        _voteCount: voteCount,
      });
    } else {
      if (role) existing.roles.add(role);
      if (popularity > existing._popularity) existing._popularity = popularity;
      if (voteCount > existing._voteCount) existing._voteCount = voteCount;
      if (existing.year == null && year != null) existing.year = year;
      if (existing.posterUrl == null && posterUrl != null) existing.posterUrl = posterUrl;
      if (existing.voteAverage == null && voteAverage != null) existing.voteAverage = voteAverage;
    }
  }

  const sorted = Array.from(deduped.values()).sort((a, b) => {
    if (b._popularity !== a._popularity) {
      return b._popularity - a._popularity;
    }
    if (b._voteCount !== a._voteCount) {
      return b._voteCount - a._voteCount;
    }
    const yearA = a.year ?? -Infinity;
    const yearB = b.year ?? -Infinity;
    if (yearB !== yearA) {
      return yearB - yearA;
    }
    return a.title.localeCompare(b.title);
  });

  const cap = typeof limit === 'number' && Number.isFinite(limit) ? Math.max(0, limit) : 24;

  return sorted.slice(0, cap).map((item) => ({
    tmdbId: item.tmdbId,
    mediaType: item.mediaType,
    title: item.title,
    year: item.year,
    posterUrl: item.posterUrl,
    voteAverage: item.voteAverage,
    roleLabel: Array.from(item.roles).join(', '),
  }));
}

/**
 * Extract and chronologically sort TMDB collection parts.
 * @param {object|null|undefined} collectionData
 * @returns {Array<{ tmdbId: number, mediaType: 'film', title: string, year: number|null, posterUrl: string|null, voteAverage: number|null, overview: string }>}
 */
export function extractCollectionParts(collectionData) {
  const parts = Array.isArray(collectionData?.parts) ? collectionData.parts : [];
  if (parts.length === 0) {
    return [];
  }

  const mapped = [];
  for (const part of parts) {
    if (!part || part.id == null) {
      continue;
    }
    const rawTitle = part.title || part.original_title || '';
    const title = typeof rawTitle === 'string' ? rawTitle.trim() : '';
    if (!title) {
      continue;
    }

    const releaseDate = typeof part.release_date === 'string' ? part.release_date.trim() : '';
    mapped.push({
      tmdbId: part.id,
      mediaType: 'film',
      title,
      year: parseYear(releaseDate),
      posterUrl: buildPosterUrl(part.poster_path),
      voteAverage: formatVoteAverage(part.vote_average),
      overview: typeof part.overview === 'string' ? part.overview.trim() : '',
      _releaseDate: /^\d{4}/.test(releaseDate) ? releaseDate : '',
    });
  }

  mapped.sort((a, b) => {
    if (a._releaseDate && !b._releaseDate) return -1;
    if (!a._releaseDate && b._releaseDate) return 1;
    if (a._releaseDate && b._releaseDate) {
      if (a._releaseDate < b._releaseDate) return -1;
      if (a._releaseDate > b._releaseDate) return 1;
    }
    return 0;
  });

  return mapped.map(({ _releaseDate, ...rest }) => rest);
}

/**
 * Match a normalized TMDB explore item against local catalog search candidates.
 * @param {object} tmdbItem
 * @param {Array<object>} localCandidates
 * @returns {object}
 */
export function matchExploreItemToCatalog(tmdbItem, localCandidates) {
  if (!tmdbItem || typeof tmdbItem !== 'object') {
    return { availableInCatalog: false, localItem: null };
  }

  const normTitle = normalizeTitleForMatch(tmdbItem.title);
  if (!normTitle || !Array.isArray(localCandidates) || localCandidates.length === 0) {
    return { ...tmdbItem, availableInCatalog: false, localItem: null };
  }

  const tmdbYear = parseYear(tmdbItem.year);
  const tmdbMediaType = normalizeCandidateType(tmdbItem.mediaType);

  let best = null;
  let bestScore = Infinity;

  for (const candidate of localCandidates) {
    if (!candidate || typeof candidate !== 'object') {
      continue;
    }

    if (normalizeTitleForMatch(candidate.title) !== normTitle) {
      continue;
    }

    if (candidate.type != null && candidate.type !== '' && tmdbMediaType) {
      const candType = normalizeCandidateType(candidate.type);
      if (candType && candType !== tmdbMediaType) {
        continue;
      }
    }

    const candYear = extractCandidateYear(candidate);
    let score = 2;
    if (tmdbYear != null && candYear != null) {
      const yearDiff = Math.abs(candYear - tmdbYear);
      if (yearDiff > 1) {
        continue;
      }
      score = yearDiff;
    }

    if (score < bestScore) {
      best = candidate;
      bestScore = score;
      if (bestScore === 0) {
        break;
      }
    }
  }

  return {
    ...tmdbItem,
    availableInCatalog: Boolean(best),
    localItem: best || null,
  };
}
