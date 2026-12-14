import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  COMPLETION_THRESHOLD,
  AUTO_NEXT_SECONDS,
  AUTO_NEXT_STORAGE_KEY,
  computeProgressPercent,
  formatRemainingMinutes,
  isEpisodeCompleted,
  shouldResumeFromPosition,
  findNextEpisode,
  buildContinueWatchingHref,
  buildEpisodeProgressMap,
} from '../seriesPlayback.js';

describe('seriesPlayback constants', () => {
  it('exports expected constants', () => {
    assert.equal(COMPLETION_THRESHOLD, 0.9);
    assert.equal(AUTO_NEXT_SECONDS, 8);
    assert.equal(AUTO_NEXT_STORAGE_KEY, 'maru_series_autonext');
  });
});

describe('computeProgressPercent', () => {
  it('returns 0 for 0/0, negative, or invalid inputs', () => {
    assert.equal(computeProgressPercent(0, 0), 0);
    assert.equal(computeProgressPercent(-10, 100), 0);
    assert.equal(computeProgressPercent(50, -100), 0);
    assert.equal(computeProgressPercent(NaN, 100), 0);
  });

  it('computes rounded percentage and clamps to 100', () => {
    assert.equal(computeProgressPercent(1500, 3000), 50);
    assert.equal(computeProgressPercent(3500, 3000), 100);
    assert.equal(computeProgressPercent(1, 3), 33);
  });
});

describe('formatRemainingMinutes', () => {
  it('formats remaining minutes in Indonesian', () => {
    assert.equal(formatRemainingMinutes(60, 1500), 'sisa 24 mnt');
    assert.equal(formatRemainingMinutes(260, 300), '< 1 mnt lagi');
  });

  it('returns empty string when >= 90% complete or invalid duration', () => {
    assert.equal(formatRemainingMinutes(900, 1000), '');
    assert.equal(formatRemainingMinutes(950, 1000), '');
    assert.equal(formatRemainingMinutes(100, 0), '');
    assert.equal(formatRemainingMinutes(100, -50), '');
  });
});

describe('isEpisodeCompleted', () => {
  it('returns false below 90% threshold and true at or above 90%', () => {
    assert.equal(isEpisodeCompleted(2690, 3000), false);
    assert.equal(isEpisodeCompleted(2700, 3000), true);
    assert.equal(isEpisodeCompleted(3000, 3000), true);
  });

  it('returns false for invalid or negative inputs', () => {
    assert.equal(isEpisodeCompleted(0, 0), false);
    assert.equal(isEpisodeCompleted(-10, 100), false);
    assert.equal(isEpisodeCompleted(50, -100), false);
    assert.equal(isEpisodeCompleted(NaN, 100), false);
  });
});

describe('shouldResumeFromPosition', () => {
  it('returns false when progress < 5s, duration <= 0, or >= 90% complete', () => {
    assert.equal(shouldResumeFromPosition(0, 1000), false);
    assert.equal(shouldResumeFromPosition(4.9, 1000), false);
    assert.equal(shouldResumeFromPosition(100, 0), false);
    assert.equal(shouldResumeFromPosition(900, 1000), false);
    assert.equal(shouldResumeFromPosition(950, 1000), false);
  });

  it('returns true when progress >= 5s and < 90% complete', () => {
    assert.equal(shouldResumeFromPosition(5, 1000), true);
    assert.equal(shouldResumeFromPosition(500, 1000), true);
    assert.equal(shouldResumeFromPosition(899, 1000), true);
  });
});

describe('findNextEpisode', () => {
  const seasons = [
    {
      season_number: 2,
      episodes: [
        { episode_number: 2, title: 'S2E2' },
        { episode_number: 1, title: 'S2E1' },
      ],
    },
    {
      season_number: 1,
      episodes: [
        { episode_number: 1, title: 'S1E1' },
        { episode_number: 2, title: 'S1E2' },
      ],
    },
    {
      season_number: 3,
      episodes: [],
    },
  ];

  it('finds next episode in the same season', () => {
    const next = findNextEpisode(seasons, 1, 1);
    assert.deepEqual(next, {
      seasonNumber: 1,
      episodeNumber: 2,
      episode: { episode_number: 2, title: 'S1E2' },
      needsSeasonFetch: false,
    });
  });

  it('rolls over to next season when episodes are loaded (sorted by episode_number)', () => {
    const next = findNextEpisode(seasons, 1, 2);
    assert.deepEqual(next, {
      seasonNumber: 2,
      episodeNumber: 1,
      episode: { episode_number: 1, title: 'S2E1' },
      needsSeasonFetch: false,
    });
  });

  it('returns needsSeasonFetch: true when next season exists with empty/unloaded episodes', () => {
    const next = findNextEpisode(seasons, 2, 2);
    assert.deepEqual(next, {
      seasonNumber: 3,
      episodeNumber: 1,
      episode: null,
      needsSeasonFetch: true,
    });
  });

  it('returns null at final episode of final season or on invalid inputs', () => {
    assert.equal(findNextEpisode(seasons, 3, 1), null);
    assert.equal(findNextEpisode([], 1, 1), null);
    assert.equal(findNextEpisode(null, 1, 1), null);
    assert.equal(findNextEpisode(seasons, 99, 1), null);
  });
});

describe('buildContinueWatchingHref', () => {
  it('builds /watch/{slug} for film', () => {
    assert.equal(
      buildContinueWatchingHref({ media_type: 'film', media_slug: 'dune-2021' }),
      '/watch/dune-2021'
    );
  });

  it('builds /series/{slug}?season=S&episode=E&autoplay=1 for series with S/E > 0', () => {
    assert.equal(
      buildContinueWatchingHref({
        media_type: 'series',
        media_slug: 'dark-2017',
        season_number: 2,
        episode_number: 4,
      }),
      '/series/dark-2017?season=2&episode=4&autoplay=1'
    );
  });

  it('falls back to /series/{slug} when season_number or episode_number is 0 or missing', () => {
    assert.equal(
      buildContinueWatchingHref({
        media_type: 'series',
        media_slug: 'dark-2017',
        season_number: 0,
        episode_number: 0,
      }),
      '/series/dark-2017'
    );
  });
});

describe('buildEpisodeProgressMap', () => {
  it('maps episode progress array to object keyed by season:episode', () => {
    const ep1 = { season_number: 1, episode_number: 4, progress_seconds: 120, duration_seconds: 1800 };
    const ep2 = { season_number: 2, episode_number: 1, progress_seconds: 500, duration_seconds: 2400 };
    assert.deepEqual(buildEpisodeProgressMap([ep1, ep2]), {
      '1:4': ep1,
      '2:1': ep2,
    });
  });

  it('handles null, undefined, or empty array cleanly', () => {
    assert.deepEqual(buildEpisodeProgressMap(null), {});
    assert.deepEqual(buildEpisodeProgressMap(undefined), {});
    assert.deepEqual(buildEpisodeProgressMap([]), {});
  });
});
