import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  normalizeTitleForMatch,
  extractPersonCredits,
  extractCollectionParts,
  matchExploreItemToCatalog,
} from '../exploreHelpers.js';

describe('normalizeTitleForMatch', () => {
  it('lowercases, replaces punctuation/colons/hyphens/apostrophes with spaces, collapses whitespace, and trims', () => {
    assert.equal(normalizeTitleForMatch('Spider-Man: No Way Home'), 'spider man no way home');
    assert.equal(normalizeTitleForMatch("Schindler's List"), 'schindler s list');
    assert.equal(normalizeTitleForMatch('  Avengers:   Endgame!!  '), 'avengers endgame');
    assert.equal(normalizeTitleForMatch('Dr. Strangelove (1964)'), 'dr strangelove 1964');
  });

  it('returns empty string for null, undefined, empty, or non-string inputs', () => {
    assert.equal(normalizeTitleForMatch(null), '');
    assert.equal(normalizeTitleForMatch(undefined), '');
    assert.equal(normalizeTitleForMatch(''), '');
    assert.equal(normalizeTitleForMatch(123), '');
  });
});

describe('extractPersonCredits', () => {
  it('returns empty array for null/undefined or missing combined_credits', () => {
    assert.deepEqual(extractPersonCredits(null), []);
    assert.deepEqual(extractPersonCredits(undefined), []);
    assert.deepEqual(extractPersonCredits({}), []);
  });

  it('extracts and sorts film and TV credits for roleFilter="all" and merges duplicate roles', () => {
    const personData = {
      combined_credits: {
        cast: [
          {
            id: 101,
            media_type: 'movie',
            title: 'Inception',
            release_date: '2010-07-16',
            poster_path: '/inc.jpg',
            vote_average: 8.36,
            popularity: 95,
            vote_count: 30000,
            character: 'Cobb',
          },
          {
            id: 202,
            media_type: 'tv',
            name: 'Dark Matter',
            first_air_date: '2024-05-08',
            poster_path: null,
            vote_average: 0,
            popularity: 40,
            vote_count: 500,
            character: 'Jason',
          },
          {
            id: 999,
            media_type: 'movie',
            title: '',
            release_date: '2020-01-01',
          },
        ],
        crew: [
          {
            id: 101,
            media_type: 'movie',
            title: 'Inception',
            release_date: '2010-07-16',
            poster_path: '/inc.jpg',
            vote_average: 8.36,
            popularity: 95,
            vote_count: 30000,
            job: 'Producer',
          },
          {
            id: 101,
            media_type: 'tv',
            name: 'Same ID Series',
            first_air_date: '2022-01-01',
            poster_path: '/same-id-tv.jpg',
            vote_average: 7.52,
            popularity: 60,
            vote_count: 800,
            job: 'Creator',
          },
        ],
      },
    };

    const credits = extractPersonCredits(personData, 'all', 24);
    assert.equal(credits.length, 3);

    assert.deepEqual(credits[0], {
      tmdbId: 101,
      mediaType: 'film',
      title: 'Inception',
      year: 2010,
      posterUrl: 'https://image.tmdb.org/t/p/w500/inc.jpg',
      voteAverage: 8.4,
      roleLabel: 'Cobb, Producer',
    });

    assert.deepEqual(credits[1], {
      tmdbId: 101,
      mediaType: 'series',
      title: 'Same ID Series',
      year: 2022,
      posterUrl: 'https://image.tmdb.org/t/p/w500/same-id-tv.jpg',
      voteAverage: 7.5,
      roleLabel: 'Creator',
    });

    assert.deepEqual(credits[2], {
      tmdbId: 202,
      mediaType: 'series',
      title: 'Dark Matter',
      year: 2024,
      posterUrl: null,
      voteAverage: null,
      roleLabel: 'Jason',
    });
  });

  it('filters to cast only when roleFilter="cast" and respects limit', () => {
    const personData = {
      combined_credits: {
        cast: [
          { id: 1, media_type: 'movie', title: 'Alpha', release_date: '2020-01-01', popularity: 10, character: 'A' },
          { id: 2, media_type: 'movie', title: 'Beta', release_date: '2021-01-01', popularity: 30, character: 'B' },
          { id: 3, media_type: 'movie', title: 'Gamma', release_date: '2022-01-01', popularity: 20, character: 'C' },
        ],
        crew: [
          { id: 4, media_type: 'movie', title: 'Directed One', release_date: '2023-01-01', popularity: 99, job: 'Director' },
        ],
      },
    };

    const castOnly = extractPersonCredits(personData, 'cast', 2);
    assert.equal(castOnly.length, 2);
    assert.deepEqual(
      castOnly.map((c) => c.title),
      ['Beta', 'Gamma']
    );
  });

  it('prioritizes Director/Creator/Executive Producer for roleFilter="crew" and falls back when absent', () => {
    const directorData = {
      combined_credits: {
        cast: [{ id: 1, media_type: 'movie', title: 'Cameo', popularity: 100, character: 'Self' }],
        crew: [
          { id: 10, media_type: 'movie', title: 'Oppenheimer', release_date: '2023-07-21', popularity: 90, job: 'Director' },
          { id: 10, media_type: 'movie', title: 'Oppenheimer', release_date: '2023-07-21', popularity: 90, job: 'Writer' },
          { id: 11, media_type: 'movie', title: 'Short Film', release_date: '1997-01-01', popularity: 5, job: 'Thanks' },
          { id: 12, media_type: 'tv', name: 'TV Show', first_air_date: '2021-01-01', popularity: 50, job: 'Executive Producer' },
        ],
      },
    };

    const crewPriority = extractPersonCredits(directorData, 'crew', 24);
    assert.deepEqual(
      crewPriority.map((c) => ({ title: c.title, roleLabel: c.roleLabel })),
      [
        { title: 'Oppenheimer', roleLabel: 'Director' },
        { title: 'TV Show', roleLabel: 'Executive Producer' },
      ]
    );

    const writerOnlyData = {
      combined_credits: {
        crew: [
          { id: 20, media_type: 'movie', title: 'Arrival', release_date: '2016-11-11', popularity: 70, job: 'Screenplay' },
          { id: 21, media_type: 'movie', title: 'Short Story', release_date: '2010-01-01', popularity: 20, job: 'Writer' },
        ],
      },
    };

    const crewFallback = extractPersonCredits(writerOnlyData, 'crew', 24);
    assert.deepEqual(
      crewFallback.map((c) => ({ title: c.title, roleLabel: c.roleLabel })),
      [
        { title: 'Arrival', roleLabel: 'Screenplay' },
        { title: 'Short Story', roleLabel: 'Writer' },
      ]
    );
  });

  it('uses vote_count and newer year as tiebreakers when popularity is equal', () => {
    const personData = {
      combined_credits: {
        cast: [
          { id: 1, media_type: 'movie', title: 'Older Lower Votes', release_date: '2015-01-01', popularity: 10, vote_count: 100 },
          { id: 2, media_type: 'movie', title: 'Older High Votes', release_date: '2010-01-01', popularity: 10, vote_count: 500 },
          { id: 3, media_type: 'movie', title: 'Newer High Votes', release_date: '2024-01-01', popularity: 10, vote_count: 500 },
        ],
      },
    };

    const credits = extractPersonCredits(personData);
    assert.deepEqual(
      credits.map((c) => c.title),
      ['Newer High Votes', 'Older High Votes', 'Older Lower Votes']
    );
  });
});

describe('extractCollectionParts', () => {
  it('returns empty array for null/undefined or missing parts', () => {
    assert.deepEqual(extractCollectionParts(null), []);
    assert.deepEqual(extractCollectionParts({}), []);
  });

  it('maps parts and sorts chronologically ascending by release_date with undated parts last', () => {
    const collectionData = {
      id: 10,
      name: 'Collection',
      parts: [
        {
          id: 3,
          title: 'Part Three',
          release_date: '',
          poster_path: null,
          vote_average: 0,
          overview: 'Upcoming',
        },
        {
          id: 2,
          title: 'Part Two',
          release_date: '2013-11-08',
          poster_path: '/p2.jpg',
          vote_average: 7.44,
          overview: 'Sequel',
        },
        {
          id: 1,
          original_title: 'Part One',
          release_date: '2011-05-06',
          poster_path: '/p1.jpg',
          vote_average: 6.78,
          overview: 'Origin',
        },
      ],
    };

    const parts = extractCollectionParts(collectionData);
    assert.deepEqual(parts, [
      {
        tmdbId: 1,
        mediaType: 'film',
        title: 'Part One',
        year: 2011,
        posterUrl: 'https://image.tmdb.org/t/p/w500/p1.jpg',
        voteAverage: 6.8,
        overview: 'Origin',
      },
      {
        tmdbId: 2,
        mediaType: 'film',
        title: 'Part Two',
        year: 2013,
        posterUrl: 'https://image.tmdb.org/t/p/w500/p2.jpg',
        voteAverage: 7.4,
        overview: 'Sequel',
      },
      {
        tmdbId: 3,
        mediaType: 'film',
        title: 'Part Three',
        year: null,
        posterUrl: null,
        voteAverage: null,
        overview: 'Upcoming',
      },
    ]);
  });
});

describe('matchExploreItemToCatalog', () => {
  it('matches normalized title and year within +/-1 tolerance', () => {
    const tmdbItem = {
      tmdbId: 299534,
      mediaType: 'film',
      title: 'Avengers: Endgame',
      year: 2019,
    };
    const localMatch = {
      id: 42,
      slug: 'avengers-endgame',
      title: 'Avengers Endgame',
      release_year: 2020,
      type: 'film',
    };

    const matched = matchExploreItemToCatalog(tmdbItem, [localMatch]);
    assert.deepEqual(matched, {
      ...tmdbItem,
      availableInCatalog: true,
      localItem: localMatch,
    });
  });

  it('rejects candidates with year difference > 1 (e.g. 2002 vs 2026)', () => {
    const tmdbItem = {
      tmdbId: 557,
      mediaType: 'film',
      title: 'Spider-Man',
      year: 2002,
    };
    const wrongYearCandidate = {
      id: 77,
      slug: 'spider-man-2026',
      title: 'Spider Man',
      release_year: 2026,
      type: 'film',
    };

    const result = matchExploreItemToCatalog(tmdbItem, [wrongYearCandidate]);
    assert.deepEqual(result, {
      ...tmdbItem,
      availableInCatalog: false,
      localItem: null,
    });
  });

  it('respects mediaType vs candidate type compatibility and supports series year fields', () => {
    const tmdbSeries = {
      tmdbId: 1396,
      mediaType: 'series',
      title: 'Breaking Bad',
      year: 2008,
    };
    const filmCandidate = {
      id: 1,
      slug: 'breaking-bad-film',
      title: 'Breaking Bad',
      release_year: 2008,
      type: 'film',
    };
    const seriesCandidate = {
      id: 2,
      slug: 'breaking-bad',
      title: 'Breaking Bad',
      first_air_date_year: 2008,
      type: 'series',
    };

    assert.deepEqual(matchExploreItemToCatalog(tmdbSeries, [filmCandidate]), {
      ...tmdbSeries,
      availableInCatalog: false,
      localItem: null,
    });

    assert.deepEqual(matchExploreItemToCatalog(tmdbSeries, [filmCandidate, seriesCandidate]), {
      ...tmdbSeries,
      availableInCatalog: true,
      localItem: seriesCandidate,
    });
  });

  it('prefers exact year match over +/-1 year match and handles empty candidates', () => {
    const tmdbItem = { tmdbId: 10, mediaType: 'film', title: 'Dune', year: 2021 };
    const offByOne = { id: 1, slug: 'dune-2022', title: 'Dune', release_year: 2022 };
    const exact = { id: 2, slug: 'dune-2021', title: 'Dune', release_year: 2021 };

    const matched = matchExploreItemToCatalog(tmdbItem, [offByOne, exact]);
    assert.equal(matched.availableInCatalog, true);
    assert.equal(matched.localItem, exact);

    assert.deepEqual(matchExploreItemToCatalog(tmdbItem, []), {
      ...tmdbItem,
      availableInCatalog: false,
      localItem: null,
    });
  });
});
