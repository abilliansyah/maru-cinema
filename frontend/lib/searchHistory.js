export const RECENT_SEARCHES_KEY = 'maru_recent_searches';
export const MAX_RECENT_SEARCHES = 8;

const IGNORED_TAG_NAMES = new Set(['INPUT', 'TEXTAREA', 'SELECT']);

/**
 * Normalizes a search query string (trim + collapse whitespace).
 * Returns empty string if shorter than 2 or longer than 100 characters.
 */
export function normalizeSearchTerm(term) {
  if (typeof term !== 'string') return '';
  const collapsed = term.trim().replace(/\s+/g, ' ');
  if (collapsed.length < 2 || collapsed.length > 100) return '';
  return collapsed;
}

/**
 * Prepends a normalized search term, deduplicating case-insensitively and capping at max.
 */
export function addRecentSearch(list, term, max = MAX_RECENT_SEARCHES) {
  const normalized = normalizeSearchTerm(term);
  const current = Array.isArray(list) ? list : [];
  if (!normalized) return [...current];

  const lower = normalized.toLowerCase();
  const limit = Number.isInteger(max) && max > 0 ? max : MAX_RECENT_SEARCHES;
  const filtered = current.filter(
    (entry) => typeof entry === 'string' && entry.trim().toLowerCase() !== lower
  );
  return [normalized, ...filtered].slice(0, limit);
}

/**
 * Removes matching entries case-insensitively without mutating the input array.
 */
export function removeRecentSearch(list, term) {
  if (!Array.isArray(list)) return [];
  if (typeof term !== 'string') return [...list];
  const lower = term.trim().toLowerCase();
  if (!lower) return [...list];
  return list.filter(
    (entry) => typeof entry === 'string' && entry.trim().toLowerCase() !== lower
  );
}

function resolveStorage(storage) {
  if (storage !== undefined) return storage;
  if (typeof globalThis !== 'undefined' && globalThis.localStorage) {
    return globalThis.localStorage;
  }
  return null;
}

/**
 * Safely loads and normalizes recent search terms from storage.
 */
export function loadRecentSearches(storage) {
  const target = resolveStorage(storage);
  if (!target || typeof target.getItem !== 'function') return [];

  try {
    const raw = target.getItem(RECENT_SEARCHES_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];
    const seen = new Set();
    const out = [];
    for (const item of parsed) {
      const normalized = normalizeSearchTerm(item);
      if (!normalized) continue;
      const lower = normalized.toLowerCase();
      if (seen.has(lower)) continue;
      seen.add(lower);
      out.push(normalized);
      if (out.length >= MAX_RECENT_SEARCHES) break;
    }
    return out;
  } catch {
    return [];
  }
}

/**
 * Safely persists recent search terms to storage.
 */
export function saveRecentSearches(list, storage) {
  const target = resolveStorage(storage);
  if (!target || typeof target.setItem !== 'function') return;

  try {
    const safeList = Array.isArray(list)
      ? list.map(normalizeSearchTerm).filter(Boolean).slice(0, MAX_RECENT_SEARCHES)
      : [];
    target.setItem(RECENT_SEARCHES_KEY, JSON.stringify(safeList));
  } catch {
    // Ignore storage quota or private-mode errors
  }
}

/**
 * Returns true when a global keyboard shortcut (like '/') should be ignored
 * because the user is currently typing in a form field or editable region.
 */
export function shouldIgnoreGlobalShortcut(target) {
  if (!target) return false;
  const tagName = typeof target.tagName === 'string' ? target.tagName.toUpperCase() : '';
  if (IGNORED_TAG_NAMES.has(tagName)) return true;
  if (target.isContentEditable) return true;
  if (typeof target.closest === 'function' && target.closest('[contenteditable="true"]')) {
    return true;
  }
  return false;
}
