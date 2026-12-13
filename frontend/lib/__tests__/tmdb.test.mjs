import { describe, it, beforeEach } from 'node:test';
import assert from 'node:assert/strict';
import {
  TMDBKeyManager,
  upgradeTMDBImageUrl,
  pickBestLogoUrl,
  extractDirectors,
  extractTopCast,
  extractCertification,
  extractYouTubeTrailerKey,
  extractCollection,
} from '../tmdb.js';

describe('TMDBKeyManager', () => {
  beforeEach(() => {
    delete process.env.TMDB_API_KEYS;
    delete process.env.TMDB_API_KEY;
  });

  it('initializes and returns the first active key', () => {
    process.env.TMDB_API_KEYS = 'key_alpha,key_beta';
    const km = new TMDBKeyManager();
    assert.equal(km.getActiveKey(), 'key_alpha');
  });

  it('rotates to next key on HTTP 429 rate limit', () => {
    process.env.TMDB_API_KEYS = 'key_primary,key_backup';
    const km = new TMDBKeyManager();
    assert.equal(km.getActiveKey(), 'key_primary');

    km.reportFailure('key_primary', 429);
    assert.equal(km.getActiveKey(), 'key_backup');
  });

  it('marks key invalid on HTTP 401 expiration', () => {
    process.env.TMDB_API_KEYS = 'expired_key,valid_key';
    const km = new TMDBKeyManager();
    assert.equal(km.getActiveKey(), 'expired_key');

    km.reportFailure('expired_key', 401);
    const status = km.getStatus();
    const badKeyEntry = status.keys.find((k) => k.keyMasked.includes('expired_key'.slice(-4)));
    assert.ok(badKeyEntry, 'expected to find bad key in status');
    assert.equal(badKeyEntry.status, 'invalid');
    assert.equal(km.getActiveKey(), 'valid_key');
  });

  it('records successful requests properly', () => {
    process.env.TMDB_API_KEYS = 'test_key';
    const km = new TMDBKeyManager();
    km.reportSuccess('test_key');
    const status = km.getStatus();
    assert.equal(status.keys[0].successCount, 1);
  });
});

describe('upgradeTMDBImageUrl', () => {
  it('upgrades w500 TMDB URLs to original by default', () => {
    assert.equal(
      upgradeTMDBImageUrl('https://image.tmdb.org/t/p/w500/abc.jpg'),
      'https://image.tmdb.org/t/p/original/abc.jpg'
    );
  });

  it('upgrades w780 TMDB URLs to original by default', () => {
    assert.equal(
      upgradeTMDBImageUrl('https://image.tmdb.org/t/p/w780/xyz.png'),
      'https://image.tmdb.org/t/p/original/xyz.png'
    );
  });

  it('supports custom target size like w1280', () => {
    assert.equal(
      upgradeTMDBImageUrl('https://image.tmdb.org/t/p/w500/abc.jpg', 'w1280'),
      'https://image.tmdb.org/t/p/w1280/abc.jpg'
    );
  });

  it('leaves non-TMDB URLs untouched', () => {
    const ytUrl = 'https://img.youtube.com/vi/dQw4w9WgXcQ/maxresdefault.jpg';
    assert.equal(upgradeTMDBImageUrl(ytUrl), ytUrl);
  });

  it('handles empty, null, and undefined inputs safely', () => {
    assert.equal(upgradeTMDBImageUrl(''), '');
    assert.equal(upgradeTMDBImageUrl(null), '');
    assert.equal(upgradeTMDBImageUrl(undefined), '');
  });
});

describe('pickBestLogoUrl', () => {
  it('returns null for null, undefined, or empty array', () => {
    assert.equal(pickBestLogoUrl(null), null);
    assert.equal(pickBestLogoUrl(undefined), null);
    assert.equal(pickBestLogoUrl([]), null);
  });

  it('prefers English PNG logo over non-English and SVG logos', () => {
    const logos = [
      { file_path: '/fr-high.png', iso_639_1: 'fr', vote_average: 9.5, vote_count: 50 },
      { file_path: '/en-vector.svg', iso_639_1: 'en', vote_average: 9.0, vote_count: 40 },
      { file_path: '/en-low.png', iso_639_1: 'en', vote_average: 5.0, vote_count: 10 },
      { file_path: '/en-best.png', iso_639_1: 'en', vote_average: 8.2, vote_count: 25 },
    ];
    assert.equal(
      pickBestLogoUrl(logos),
      'https://image.tmdb.org/t/p/original/en-best.png'
    );
  });

  it('prefers null/empty language PNG over other languages when no English logo exists', () => {
    const logos = [
      { file_path: '/ja.png', iso_639_1: 'ja', vote_average: 8.0, vote_count: 20 },
      { file_path: '/neutral.png', iso_639_1: null, vote_average: 5.0, vote_count: 5 },
    ];
    assert.equal(
      pickBestLogoUrl(logos),
      'https://image.tmdb.org/t/p/original/neutral.png'
    );
  });

  it('returns null when entries lack file_path', () => {
    assert.equal(pickBestLogoUrl([{ iso_639_1: 'en', file_path: '' }]), null);
  });
});

describe('extractDirectors', () => {
  it('returns Director names for movie', () => {
    const detail = {
      credits: {
        crew: [
          { name: 'Anthony Russo', job: 'Director' },
          { name: 'Joe Russo', job: 'Director' },
          { name: 'Kevin Feige', job: 'Producer' },
        ],
      },
    };
    assert.deepEqual(extractDirectors(detail, 'movie'), ['Anthony Russo', 'Joe Russo']);
  });

  it('returns created_by names for tv', () => {
    const detail = {
      created_by: [{ name: 'Vince Gilligan' }, { name: 'Peter Gould' }],
      credits: {
        crew: [{ name: 'Someone Else', job: 'Executive Producer' }],
      },
    };
    assert.deepEqual(extractDirectors(detail, 'tv'), ['Vince Gilligan', 'Peter Gould']);
  });

  it('falls back to Executive Producer (max 3) for tv when created_by is empty', () => {
    const detail = {
      created_by: [],
      credits: {
        crew: [
          { name: 'EP One', job: 'Executive Producer' },
          { name: 'EP Two', job: 'Executive Producer' },
          { name: 'Writer One', job: 'Writer' },
          { name: 'EP Three', job: 'Executive Producer' },
          { name: 'EP Four', job: 'Executive Producer' },
        ],
      },
    };
    assert.deepEqual(extractDirectors(detail, 'tv'), ['EP One', 'EP Two', 'EP Three']);
  });

  it('handles null, undefined, and empty objects cleanly', () => {
    assert.deepEqual(extractDirectors(null, 'movie'), []);
    assert.deepEqual(extractDirectors(undefined, 'tv'), []);
    assert.deepEqual(extractDirectors({}, 'movie'), []);
    assert.deepEqual(extractDirectors({}, 'tv'), []);
  });
});

describe('extractTopCast', () => {
  it('caps cast at limit and maps profile_path to w185 URL or null', () => {
    const detail = {
      credits: {
        cast: [
          { id: 1, name: 'Tom Holland', character: 'Peter Parker', profile_path: '/tom.jpg' },
          { id: 2, name: 'Zendaya', character: 'MJ', profile_path: null },
          { id: 3, name: 'Benedict Cumberbatch', character: 'Doctor Strange', profile_path: '/ben.jpg' },
        ],
      },
    };
    assert.deepEqual(extractTopCast(detail, 2), [
      {
        id: 1,
        name: 'Tom Holland',
        character: 'Peter Parker',
        profileUrl: 'https://image.tmdb.org/t/p/w185/tom.jpg',
      },
      {
        id: 2,
        name: 'Zendaya',
        character: 'MJ',
        profileUrl: null,
      },
    ]);
  });

  it('defaults limit to 12 and handles missing cast cleanly', () => {
    const many = Array.from({ length: 15 }, (_, i) => ({
      id: i + 1,
      name: `Actor ${i + 1}`,
      character: `Role ${i + 1}`,
      profile_path: `/a${i + 1}.jpg`,
    }));
    assert.equal(extractTopCast({ credits: { cast: many } }).length, 12);
    assert.deepEqual(extractTopCast(null), []);
    assert.deepEqual(extractTopCast({}), []);
  });
});

describe('extractCertification', () => {
  it('prefers ID over US for movie release_dates', () => {
    const detail = {
      release_dates: {
        results: [
          { iso_3166_1: 'US', release_dates: [{ certification: 'PG-13' }] },
          { iso_3166_1: 'ID', release_dates: [{ certification: '' }, { certification: '13+' }] },
        ],
      },
    };
    assert.equal(extractCertification(detail, 'movie'), '13+');
  });

  it('falls back to US then first non-empty for movie release_dates', () => {
    const detailUS = {
      release_dates: {
        results: [
          { iso_3166_1: 'ID', release_dates: [{ certification: '  ' }] },
          { iso_3166_1: 'US', release_dates: [{ certification: 'R' }] },
          { iso_3166_1: 'GB', release_dates: [{ certification: '15' }] },
        ],
      },
    };
    assert.equal(extractCertification(detailUS, 'movie'), 'R');

    const detailOther = {
      release_dates: {
        results: [
          { iso_3166_1: 'DE', release_dates: [{ certification: '' }] },
          { iso_3166_1: 'GB', release_dates: [{ certification: '12A' }] },
        ],
      },
    };
    assert.equal(extractCertification(detailOther, 'movie'), '12A');
  });

  it('prefers ID over US then first non-empty for tv content_ratings', () => {
    const detailID = {
      content_ratings: {
        results: [
          { iso_3166_1: 'US', rating: 'TV-MA' },
          { iso_3166_1: 'ID', rating: 'D17+' },
        ],
      },
    };
    assert.equal(extractCertification(detailID, 'tv'), 'D17+');

    const detailUS = {
      content_ratings: {
        results: [
          { iso_3166_1: 'GB', rating: '15' },
          { iso_3166_1: 'US', rating: 'TV-14' },
        ],
      },
    };
    assert.equal(extractCertification(detailUS, 'tv'), 'TV-14');

    const detailFallback = {
      content_ratings: {
        results: [
          { iso_3166_1: 'JP', rating: '' },
          { iso_3166_1: 'KR', rating: '15' },
        ],
      },
    };
    assert.equal(extractCertification(detailFallback, 'tv'), '15');
  });

  it('returns null when certification is absent or empty', () => {
    assert.equal(extractCertification(null, 'movie'), null);
    assert.equal(extractCertification({}, 'movie'), null);
    assert.equal(extractCertification({ content_ratings: { results: [] } }, 'tv'), null);
  });
});

describe('extractYouTubeTrailerKey', () => {
  it('ignores non-YouTube sites like Vimeo', () => {
    const detail = {
      videos: {
        results: [
          { site: 'Vimeo', type: 'Trailer', official: true, key: 'vimeo123' },
        ],
      },
    };
    assert.equal(extractYouTubeTrailerKey(detail), null);
  });

  it('prefers official Trailer over unofficial Trailer over Teaser', () => {
    const detail = {
      videos: {
        results: [
          { site: 'YouTube', type: 'Teaser', official: true, key: 'teaser_key' },
          { site: 'YouTube', type: 'Trailer', official: false, key: 'unofficial_trailer' },
          { site: 'Vimeo', type: 'Trailer', official: true, key: 'vimeo_trailer' },
          { site: 'YouTube', type: 'Trailer', official: true, key: 'official_trailer' },
        ],
      },
    };
    assert.equal(extractYouTubeTrailerKey(detail), 'official_trailer');
  });

  it('falls back to unofficial Trailer then Teaser', () => {
    const detailUnofficial = {
      videos: {
        results: [
          { site: 'YouTube', type: 'Teaser', official: true, key: 'teaser_key' },
          { site: 'YouTube', type: 'Trailer', official: false, key: 'unofficial_trailer' },
        ],
      },
    };
    assert.equal(extractYouTubeTrailerKey(detailUnofficial), 'unofficial_trailer');

    const detailTeaser = {
      videos: {
        results: [
          { site: 'YouTube', type: 'Featurette', official: true, key: 'feat_key' },
          { site: 'YouTube', type: 'Teaser', official: false, key: 'teaser_key' },
        ],
      },
    };
    assert.equal(extractYouTubeTrailerKey(detailTeaser), 'teaser_key');
  });

  it('returns null when no matching videos exist', () => {
    assert.equal(extractYouTubeTrailerKey(null), null);
    assert.equal(extractYouTubeTrailerKey({}), null);
    assert.equal(
      extractYouTubeTrailerKey({
        videos: { results: [{ site: 'YouTube', type: 'Behind the Scenes', official: true, key: 'bts' }] },
      }),
      null
    );
  });
});

describe('extractCollection', () => {
  it('maps belongs_to_collection with posterUrl and backdropUrl', () => {
    const detail = {
      belongs_to_collection: {
        id: 531241,
        name: 'Spider-Man (Avengers) Collection',
        poster_path: '/col-poster.jpg',
        backdrop_path: '/col-backdrop.jpg',
      },
    };
    assert.deepEqual(extractCollection(detail), {
      id: 531241,
      name: 'Spider-Man (Avengers) Collection',
      posterUrl: 'https://image.tmdb.org/t/p/w500/col-poster.jpg',
      backdropUrl: 'https://image.tmdb.org/t/p/original/col-backdrop.jpg',
    });
  });

  it('returns null posterUrl/backdropUrl when paths are missing', () => {
    const detail = {
      belongs_to_collection: {
        id: 42,
        name: 'Minimal Collection',
        poster_path: null,
        backdrop_path: '',
      },
    };
    assert.deepEqual(extractCollection(detail), {
      id: 42,
      name: 'Minimal Collection',
      posterUrl: null,
      backdropUrl: null,
    });
  });

  it('returns null when belongs_to_collection is absent', () => {
    assert.equal(extractCollection(null), null);
    assert.equal(extractCollection({}), null);
    assert.equal(extractCollection({ belongs_to_collection: null }), null);
  });
});
