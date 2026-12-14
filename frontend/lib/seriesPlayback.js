/**
 * Pure playback, progress, and binge-watching helpers for series & watch history.
 */

export const COMPLETION_THRESHOLD = 0.9;
export const AUTO_NEXT_SECONDS = 8;
export const AUTO_NEXT_STORAGE_KEY = 'maru_series_autonext';

/**
 * Compute clamped integer progress percentage (0..100).
 */
export function computeProgressPercent(progressSeconds, durationSeconds) {
  if (
    !Number.isFinite(progressSeconds) ||
    !Number.isFinite(durationSeconds) ||
    durationSeconds <= 0 ||
    progressSeconds <= 0
  ) {
    return 0;
  }
  return Math.min(100, Math.round((progressSeconds / durationSeconds) * 100));
}

/**
 * Format remaining watch time in Indonesian ("sisa X mnt" or "< 1 mnt lagi").
 * Returns "" when >= 90% complete or duration is invalid.
 */
export function formatRemainingMinutes(progressSeconds, durationSeconds) {
  if (
    !Number.isFinite(progressSeconds) ||
    !Number.isFinite(durationSeconds) ||
    durationSeconds <= 0
  ) {
    return '';
  }

  const safeProgress = Math.max(0, progressSeconds);
  if (safeProgress / durationSeconds >= COMPLETION_THRESHOLD) {
    return '';
  }

  const remainingSeconds = Math.max(0, durationSeconds - safeProgress);
  if (remainingSeconds < 60) {
    return '< 1 mnt lagi';
  }

  return `sisa ${Math.round(remainingSeconds / 60)} mnt`;
}

/**
 * Return true iff progress has reached the 90% completion threshold.
 */
export function isEpisodeCompleted(progressSeconds, durationSeconds) {
  if (
    !Number.isFinite(progressSeconds) ||
    !Number.isFinite(durationSeconds) ||
    durationSeconds <= 0 ||
    progressSeconds < 0
  ) {
    return false;
  }

  return progressSeconds / durationSeconds >= COMPLETION_THRESHOLD;
}

/**
 * Return true iff playback should auto-resume from saved position
 * (at least 5s watched and below 90% completion threshold).
 */
export function shouldResumeFromPosition(progressSeconds, durationSeconds) {
  if (
    !Number.isFinite(progressSeconds) ||
    !Number.isFinite(durationSeconds) ||
    durationSeconds <= 0
  ) {
    return false;
  }

  return (
    progressSeconds >= 5 &&
    progressSeconds / durationSeconds < COMPLETION_THRESHOLD
  );
}

/**
 * Find the next episode after (currentSeasonNum, currentEpisodeNum) across sorted seasons.
 * Returns { seasonNumber, episodeNumber, episode, needsSeasonFetch } or null on finale/invalid input.
 */
export function findNextEpisode(seasons, currentSeasonNum, currentEpisodeNum) {
  if (
    !Array.isArray(seasons) ||
    seasons.length === 0 ||
    !Number.isFinite(currentSeasonNum) ||
    !Number.isFinite(currentEpisodeNum)
  ) {
    return null;
  }

  const sortedSeasons = [...seasons]
    .filter((s) => s && Number.isFinite(s.season_number))
    .sort((a, b) => a.season_number - b.season_number);

  const currentSeasonIndex = sortedSeasons.findIndex(
    (s) => s.season_number === currentSeasonNum
  );
  if (currentSeasonIndex === -1) {
    return null;
  }

  const currentSeason = sortedSeasons[currentSeasonIndex];
  const currentEpisodes = Array.isArray(currentSeason.episodes)
    ? [...currentSeason.episodes]
        .filter((ep) => ep && Number.isFinite(ep.episode_number))
        .sort((a, b) => a.episode_number - b.episode_number)
    : [];

  const nextInSeason = currentEpisodes.find(
    (ep) => ep.episode_number > currentEpisodeNum
  );
  if (nextInSeason) {
    return {
      seasonNumber: currentSeasonNum,
      episodeNumber: nextInSeason.episode_number,
      episode: nextInSeason,
      needsSeasonFetch: false,
    };
  }

  const nextSeason = sortedSeasons[currentSeasonIndex + 1];
  if (!nextSeason) {
    return null;
  }

  const nextSeasonEpisodes = Array.isArray(nextSeason.episodes)
    ? [...nextSeason.episodes]
        .filter((ep) => ep && Number.isFinite(ep.episode_number))
        .sort((a, b) => a.episode_number - b.episode_number)
    : [];

  if (nextSeasonEpisodes.length > 0) {
    const firstEpisode = nextSeasonEpisodes[0];
    return {
      seasonNumber: nextSeason.season_number,
      episodeNumber: firstEpisode.episode_number,
      episode: firstEpisode,
      needsSeasonFetch: false,
    };
  }

  return {
    seasonNumber: nextSeason.season_number,
    episodeNumber: 1,
    episode: null,
    needsSeasonFetch: true,
  };
}

/**
 * Build the navigation href for a Continue Watching card item.
 */
export function buildContinueWatchingHref(item) {
  if (!item || !item.media_slug) {
    return '/';
  }

  const encodedSlug = encodeURIComponent(item.media_slug);
  if (item.media_type === 'series') {
    const season = Number(item.season_number);
    const episode = Number(item.episode_number);
    if (season > 0 && episode > 0) {
      return `/series/${encodedSlug}?season=${season}&episode=${episode}&autoplay=1`;
    }
    return `/series/${encodedSlug}`;
  }

  return `/watch/${encodedSlug}`;
}

/**
 * Map an array of episode progress records to a lookup object keyed by `${season_number}:${episode_number}`.
 */
export function buildEpisodeProgressMap(episodes) {
  const map = {};
  if (!Array.isArray(episodes)) {
    return map;
  }

  for (const ep of episodes) {
    if (ep && ep.season_number != null && ep.episode_number != null) {
      map[`${ep.season_number}:${ep.episode_number}`] = ep;
    }
  }

  return map;
}
