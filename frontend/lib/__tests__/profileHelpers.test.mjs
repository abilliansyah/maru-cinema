import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  MONTH_LABELS_ID,
  groupDiaryByMonth,
  formatWatchDuration,
  moveFavoriteItem,
} from '../profileHelpers.js';

describe('MONTH_LABELS_ID', () => {
  it('contains 12 short Indonesian month labels', () => {
    assert.deepEqual(MONTH_LABELS_ID, [
      'Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun',
      'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des',
    ]);
  });
});

describe('groupDiaryByMonth', () => {
  it('returns empty array for null, undefined, or empty inputs', () => {
    assert.deepEqual(groupDiaryByMonth(null), []);
    assert.deepEqual(groupDiaryByMonth(undefined), []);
    assert.deepEqual(groupDiaryByMonth([]), []);
  });

  it('groups entries by YYYY-MM with uppercase Indonesian month labels', () => {
    const e1 = { id: 1, watched_date: '2026-12-20', title: 'Dune' };
    const e2 = { id: 2, watched_date: '2026-12-05', title: 'Arrival' };
    const e3 = { id: 3, watched_date: '2026-08-17', title: 'Interstellar' };
    const e4 = { id: 4, watched_date: '2025-01-02', title: 'Tenet' };

    const grouped = groupDiaryByMonth([e1, e2, e3, e4]);

    assert.deepEqual(grouped, [
      { key: '2026-12', label: 'DESEMBER 2026', entries: [e1, e2] },
      { key: '2026-08', label: 'AGUSTUS 2026', entries: [e3] },
      { key: '2025-01', label: 'JANUARI 2025', entries: [e4] },
    ]);
  });

  it('skips entries with missing or invalid watched_date', () => {
    const valid = { id: 1, watched_date: '2026-05-10', title: 'Valid' };
    const missing = { id: 2, title: 'Missing' };
    const badMonth = { id: 3, watched_date: '2026-13-01', title: 'BadMonth' };

    assert.deepEqual(groupDiaryByMonth([missing, valid, badMonth]), [
      { key: '2026-05', label: 'MEI 2026', entries: [valid] },
    ]);
  });
});

describe('formatWatchDuration', () => {
  it('returns "0 mnt" for zero, negative, or non-finite values', () => {
    assert.equal(formatWatchDuration(0), '0 mnt');
    assert.equal(formatWatchDuration(-15), '0 mnt');
    assert.equal(formatWatchDuration(NaN), '0 mnt');
    assert.equal(formatWatchDuration(Infinity), '0 mnt');
    assert.equal(formatWatchDuration(null), '0 mnt');
    assert.equal(formatWatchDuration(undefined), '0 mnt');
  });

  it('formats minutes-only, exact hours, and hours + minutes in Indonesian', () => {
    assert.equal(formatWatchDuration(45), '45 mnt');
    assert.equal(formatWatchDuration(120), '2 jam');
    assert.equal(formatWatchDuration(755), '12 jam 35 mnt');
  });
});

describe('moveFavoriteItem', () => {
  it('swaps item left (-1) or right (+1) without mutating the original array', () => {
    const original = ['a', 'b', 'c', 'd'];

    const movedLeft = moveFavoriteItem(original, 2, -1);
    assert.deepEqual(movedLeft, ['a', 'c', 'b', 'd']);
    assert.deepEqual(original, ['a', 'b', 'c', 'd']);

    const movedRight = moveFavoriteItem(original, 1, 1);
    assert.deepEqual(movedRight, ['a', 'c', 'b', 'd']);
    assert.deepEqual(original, ['a', 'b', 'c', 'd']);
  });

  it('returns shallow copy unchanged when out of bounds or given invalid input', () => {
    const original = ['a', 'b', 'c'];

    const atStart = moveFavoriteItem(original, 0, -1);
    assert.deepEqual(atStart, ['a', 'b', 'c']);
    assert.notEqual(atStart, original);

    const atEnd = moveFavoriteItem(original, 2, 1);
    assert.deepEqual(atEnd, ['a', 'b', 'c']);
    assert.notEqual(atEnd, original);

    const badDir = moveFavoriteItem(original, 1, 2);
    assert.deepEqual(badDir, ['a', 'b', 'c']);

    const badIndex = moveFavoriteItem(original, -1, 1);
    assert.deepEqual(badIndex, ['a', 'b', 'c']);

    assert.deepEqual(moveFavoriteItem(null, 0, 1), []);
  });
});
