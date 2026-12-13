import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  YEAR_PRESETS,
  FILM_SORT_OPTIONS,
  SERIES_SORT_OPTIONS,
  parseCatalogSearchParams,
  buildCatalogQuery,
  applyFilterPatch,
  genreNameToSlug,
} from '../catalogFilters.js';

describe('catalogFilters constants', () => {
  it('exposes Indonesian labels for year presets and sort options', () => {
    assert.equal(YEAR_PRESETS[0].id, '');
    assert.equal(YEAR_PRESETS[0].label, 'Semua Tahun');
    assert.equal(YEAR_PRESETS.find((p) => p.id === 'classic')?.label, 'Klasik (< 2000)');

    assert.equal(FILM_SORT_OPTIONS[0].value, '');
    assert.equal(FILM_SORT_OPTIONS[0].label, 'Tahun Rilis Terbaru');
    assert.equal(FILM_SORT_OPTIONS.find((o) => o.value === 'rating')?.label, 'Rating Tertinggi');

    assert.equal(SERIES_SORT_OPTIONS[0].value, '');
    assert.equal(SERIES_SORT_OPTIONS[0].label, 'Baru Ditambahkan');
    assert.equal(SERIES_SORT_OPTIONS.find((o) => o.value === 'year')?.label, 'Tahun Rilis Terbaru');
  });
});

describe('applyFilterPatch', () => {
  const baseOnPage4 = {
    genre: 'action',
    yearPreset: '2020-2023',
    yearFrom: '2020',
    yearTo: '2023',
    sort: 'rating',
    page: 4,
  };

  it('resets page from 4 to 1 when genre changes', () => {
    const next = applyFilterPatch(baseOnPage4, { genre: 'drama' });
    assert.equal(next.genre, 'drama');
    assert.equal(next.page, 1);
  });

  it('resets page from 4 to 1 when sort changes', () => {
    const next = applyFilterPatch(baseOnPage4, { sort: 'popular' });
    assert.equal(next.sort, 'popular');
    assert.equal(next.page, 1);
  });

  it('resets page from 4 to 1 and resolves yearFrom/yearTo when yearPreset changes', () => {
    const next = applyFilterPatch(baseOnPage4, { yearPreset: '2010s' });
    assert.equal(next.yearPreset, '2010s');
    assert.equal(next.yearFrom, '2010');
    assert.equal(next.yearTo, '2019');
    assert.equal(next.page, 1);
  });

  it('clears yearFrom and yearTo when yearPreset is reset to empty', () => {
    const next = applyFilterPatch(baseOnPage4, { yearPreset: '' });
    assert.equal(next.yearPreset, '');
    assert.equal(next.yearFrom, '');
    assert.equal(next.yearTo, '');
    assert.equal(next.page, 1);
  });

  it('preserves explicit page in patch (e.g. { page: 2 })', () => {
    const next = applyFilterPatch(baseOnPage4, { page: 2 });
    assert.equal(next.page, 2);
    assert.equal(next.genre, 'action');
    assert.equal(next.sort, 'rating');
  });
});

describe('parseCatalogSearchParams and buildCatalogQuery', () => {
  it('round-trips genre, year_from/year_to (and yearPreset), sort, and page cleanly', () => {
    const input = new URLSearchParams('genre=sci-fi&year_from=2020&year_to=2023&sort=rating&page=3');
    const parsed = parseCatalogSearchParams(input);
    assert.deepEqual(parsed, {
      genre: 'sci-fi',
      yearPreset: '2020-2023',
      yearFrom: '2020',
      yearTo: '2023',
      sort: 'rating',
      page: 3,
    });

    const query = buildCatalogQuery(parsed);
    assert.equal(query, 'genre=sci-fi&year_from=2020&year_to=2023&sort=rating&page=3');
  });

  it('supports plain objects and classic (< 2000) preset without year_from', () => {
    const parsed = parseCatalogSearchParams({
      genre: 'drama',
      year_to: '1999',
      sort: 'popular',
      page: '1',
    });
    assert.deepEqual(parsed, {
      genre: 'drama',
      yearPreset: 'classic',
      yearFrom: '',
      yearTo: '1999',
      sort: 'popular',
      page: 1,
    });

    const query = buildCatalogQuery(parsed);
    assert.equal(query, 'genre=drama&year_to=1999&sort=popular');
  });

  it('omits default page=1 and empty params', () => {
    const parsed = parseCatalogSearchParams(new URLSearchParams(''));
    assert.deepEqual(parsed, {
      genre: '',
      yearPreset: '',
      yearFrom: '',
      yearTo: '',
      sort: '',
      page: 1,
    });

    assert.equal(buildCatalogQuery(parsed), '');
    assert.equal(buildCatalogQuery({ genre: '', yearFrom: '', yearTo: '', sort: '', page: 1 }), '');
  });

  it('handles invalid or negative page numbers by defaulting to 1', () => {
    assert.equal(parseCatalogSearchParams(new URLSearchParams('page=0')).page, 1);
    assert.equal(parseCatalogSearchParams(new URLSearchParams('page=-5')).page, 1);
    assert.equal(parseCatalogSearchParams(new URLSearchParams('page=abc')).page, 1);
  });
});

describe('genreNameToSlug', () => {
  it('converts TMDB / display genre names to canonical lowercase hyphenated slugs', () => {
    assert.equal(genreNameToSlug('Action'), 'action');
    assert.equal(genreNameToSlug('Science Fiction'), 'science-fiction');
    assert.equal(genreNameToSlug('Sci-Fi & Fantasy'), 'sci-fi-fantasy');
    assert.equal(genreNameToSlug('Action & Adventure'), 'action-adventure');
  });

  it('returns empty string for empty, null, or undefined inputs', () => {
    assert.equal(genreNameToSlug(''), '');
    assert.equal(genreNameToSlug('   '), '');
    assert.equal(genreNameToSlug(null), '');
    assert.equal(genreNameToSlug(undefined), '');
  });
});
