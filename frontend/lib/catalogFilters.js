export const YEAR_PRESETS = [
  { id: '', label: 'Semua Tahun', yearFrom: '', yearTo: '' },
  { id: '2026', label: '2026', yearFrom: '2026', yearTo: '2026' },
  { id: '2025', label: '2025', yearFrom: '2025', yearTo: '2025' },
  { id: '2024', label: '2024', yearFrom: '2024', yearTo: '2024' },
  { id: '2020-2023', label: '2020–2023', yearFrom: '2020', yearTo: '2023' },
  { id: '2010s', label: '2010-an', yearFrom: '2010', yearTo: '2019' },
  { id: '2000s', label: '2000-an', yearFrom: '2000', yearTo: '2009' },
  { id: 'classic', label: 'Klasik (< 2000)', yearFrom: '', yearTo: '1999' },
];

export const FILM_SORT_OPTIONS = [
  { value: '', label: 'Tahun Rilis Terbaru' },
  { value: 'recent', label: 'Baru Ditambahkan' },
  { value: 'rating', label: 'Rating Tertinggi' },
  { value: 'popular', label: 'Paling Populer' },
  { value: 'title', label: 'Judul A–Z' },
];

export const SERIES_SORT_OPTIONS = [
  { value: '', label: 'Baru Ditambahkan' },
  { value: 'year', label: 'Tahun Rilis Terbaru' },
  { value: 'rating', label: 'Rating Tertinggi' },
  { value: 'popular', label: 'Paling Populer' },
  { value: 'title', label: 'Judul A–Z' },
];

function readParam(searchParams, key) {
  if (!searchParams) return '';
  if (typeof searchParams.get === 'function') {
    return String(searchParams.get(key) ?? '').trim();
  }
  const raw = searchParams[key];
  const value = Array.isArray(raw) ? raw[0] : raw;
  return String(value ?? '').trim();
}

function matchYearPreset(yearFrom, yearTo) {
  const from = String(yearFrom ?? '').trim();
  const to = String(yearTo ?? '').trim();
  const found = YEAR_PRESETS.find((preset) => preset.yearFrom === from && preset.yearTo === to);
  return found ? found.id : '';
}

function normalizePage(value) {
  const parsed = parseInt(value, 10);
  return Number.isFinite(parsed) && parsed >= 1 ? parsed : 1;
}

export function parseCatalogSearchParams(searchParams) {
  const genre = readParam(searchParams, 'genre');
  const yearFrom = readParam(searchParams, 'year_from');
  const yearTo = readParam(searchParams, 'year_to');
  const sort = readParam(searchParams, 'sort');
  const page = normalizePage(readParam(searchParams, 'page'));
  const yearPreset = matchYearPreset(yearFrom, yearTo);

  return {
    genre,
    yearPreset,
    yearFrom,
    yearTo,
    sort,
    page,
  };
}

export function buildCatalogQuery(nextState = {}) {
  const params = new URLSearchParams();
  const genre = String(nextState.genre ?? '').trim();
  const sort = String(nextState.sort ?? '').trim();

  let yearFrom = String(nextState.yearFrom ?? '').trim();
  let yearTo = String(nextState.yearTo ?? '').trim();
  if (nextState.yearFrom === undefined && nextState.yearTo === undefined && nextState.yearPreset) {
    const preset = YEAR_PRESETS.find((p) => p.id === nextState.yearPreset);
    if (preset) {
      yearFrom = preset.yearFrom;
      yearTo = preset.yearTo;
    }
  }

  if (genre) params.set('genre', genre);
  if (yearFrom) params.set('year_from', yearFrom);
  if (yearTo) params.set('year_to', yearTo);
  if (sort) params.set('sort', sort);

  const page = normalizePage(nextState.page);
  if (page > 1) {
    params.set('page', String(page));
  }

  return params.toString();
}

export function applyFilterPatch(currentState = {}, patch = {}) {
  const base = {
    genre: String(currentState.genre ?? '').trim(),
    yearPreset: String(currentState.yearPreset ?? '').trim(),
    yearFrom: String(currentState.yearFrom ?? '').trim(),
    yearTo: String(currentState.yearTo ?? '').trim(),
    sort: String(currentState.sort ?? '').trim(),
    page: normalizePage(currentState.page),
  };

  const next = { ...base, ...patch };

  if (Object.prototype.hasOwnProperty.call(patch, 'yearPreset')) {
    const preset = YEAR_PRESETS.find((p) => p.id === patch.yearPreset) || YEAR_PRESETS[0];
    next.yearPreset = preset.id;
    next.yearFrom = preset.yearFrom;
    next.yearTo = preset.yearTo;
  } else if (
    Object.prototype.hasOwnProperty.call(patch, 'yearFrom') ||
    Object.prototype.hasOwnProperty.call(patch, 'yearTo')
  ) {
    next.yearFrom = String(next.yearFrom ?? '').trim();
    next.yearTo = String(next.yearTo ?? '').trim();
    next.yearPreset = matchYearPreset(next.yearFrom, next.yearTo);
  }

  if (Object.prototype.hasOwnProperty.call(patch, 'page') && patch.page !== undefined) {
    next.page = normalizePage(patch.page);
  } else {
    next.page = 1;
  }

  return next;
}

export function genreNameToSlug(name) {
  if (!name) return '';
  return String(name)
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
}
