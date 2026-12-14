import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  MAX_RECENT_SEARCHES,
  RECENT_SEARCHES_KEY,
  addRecentSearch,
  loadRecentSearches,
  normalizeSearchTerm,
  removeRecentSearch,
  saveRecentSearches,
  shouldIgnoreGlobalShortcut,
} from '../searchHistory.js';

describe('searchHistory helpers', () => {
  it('normalizeSearchTerm trims, collapses whitespace, and rejects <2 or >100 chars', () => {
    assert.equal(normalizeSearchTerm('  spider   man  '), 'spider man');
    assert.equal(normalizeSearchTerm('a'), '');
    assert.equal(normalizeSearchTerm('   '), '');
    assert.equal(normalizeSearchTerm(null), '');
    assert.equal(normalizeSearchTerm('x'.repeat(101)), '');
    assert.equal(normalizeSearchTerm('x'.repeat(100)), 'x'.repeat(100));
  });

  it('addRecentSearch prepends term, dedupes case-insensitively, and caps at MAX_RECENT_SEARCHES', () => {
    let list = ['Dune', 'Inception', 'Dark', 'Oppenheimer', 'Barbie', 'Tenet', 'Avatar', 'Matrix'];
    list = addRecentSearch(list, '  inception ');
    assert.equal(list[0], 'inception');
    assert.equal(list.length, MAX_RECENT_SEARCHES);
    assert.equal(list.filter((x) => x.toLowerCase() === 'inception').length, 1);

    list = addRecentSearch(list, 'Interstellar');
    assert.equal(list[0], 'Interstellar');
    assert.equal(list.length, MAX_RECENT_SEARCHES);
    assert.equal(list.includes('Matrix'), false);
  });

  it('removeRecentSearch removes matching entries case-insensitively without mutating input', () => {
    const initial = ['Dune', 'Dark', 'Tenet'];
    const next = removeRecentSearch(initial, 'dark');
    assert.deepEqual(next, ['Dune', 'Tenet']);
    assert.deepEqual(initial, ['Dune', 'Dark', 'Tenet']);
  });

  it('loadRecentSearches & saveRecentSearches handle corrupt JSON and unavailable storage safely', () => {
    assert.deepEqual(loadRecentSearches(null), []);
    assert.deepEqual(
      loadRecentSearches({ getItem: () => '{broken json' }),
      []
    );
    assert.deepEqual(
      loadRecentSearches({ getItem: () => JSON.stringify(['  Dune  ', 123, 'x', 'Dark']) }),
      ['Dune', 'Dark']
    );

    const store = new Map();
    const mockStorage = {
      getItem: (k) => (store.has(k) ? store.get(k) : null),
      setItem: (k, v) => store.set(k, v),
    };
    saveRecentSearches(['Dune', 'Dark'], mockStorage);
    assert.deepEqual(JSON.parse(store.get(RECENT_SEARCHES_KEY)), ['Dune', 'Dark']);
    assert.doesNotThrow(() => saveRecentSearches(['Dune'], { setItem: () => { throw new Error('quota'); } }));
  });

  it('shouldIgnoreGlobalShortcut ignores form inputs, textareas, selects, and contentEditable elements', () => {
    assert.equal(shouldIgnoreGlobalShortcut(null), false);
    assert.equal(shouldIgnoreGlobalShortcut({ tagName: 'BODY' }), false);
    assert.equal(shouldIgnoreGlobalShortcut({ tagName: 'INPUT' }), true);
    assert.equal(shouldIgnoreGlobalShortcut({ tagName: 'textarea' }), true);
    assert.equal(shouldIgnoreGlobalShortcut({ tagName: 'SELECT' }), true);
    assert.equal(shouldIgnoreGlobalShortcut({ tagName: 'DIV', isContentEditable: true }), true);
    assert.equal(
      shouldIgnoreGlobalShortcut({
        tagName: 'SPAN',
        closest: (sel) => (sel === '[contenteditable="true"]' ? {} : null),
      }),
      true
    );
  });
});
