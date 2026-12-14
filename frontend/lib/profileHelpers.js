export const MONTH_LABELS_ID = [
  'Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun',
  'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des',
];

const MONTH_NAMES_UPPER_ID = [
  'JANUARI', 'FEBRUARI', 'MARET', 'APRIL', 'MEI', 'JUNI',
  'JULI', 'AGUSTUS', 'SEPTEMBER', 'OKTOBER', 'NOVEMBER', 'DESEMBER',
];

/**
 * Group chronological diary entries by YYYY-MM using uppercase Indonesian month labels.
 * @param {Array<object>|null|undefined} entries
 * @returns {Array<{ key: string, label: string, entries: Array<object> }>}
 */
export function groupDiaryByMonth(entries) {
  if (!Array.isArray(entries) || entries.length === 0) {
    return [];
  }

  const groups = new Map();

  for (const entry of entries) {
    const rawDate = entry?.watched_date;
    if (typeof rawDate !== 'string') continue;

    const match = /^(\d{4})-(\d{2})/.exec(rawDate.trim());
    if (!match) continue;

    const year = match[1];
    const monthIndex = Number.parseInt(match[2], 10) - 1;
    if (monthIndex < 0 || monthIndex > 11) continue;

    const key = `${year}-${match[2]}`;
    let group = groups.get(key);
    if (!group) {
      group = {
        key,
        label: `${MONTH_NAMES_UPPER_ID[monthIndex]} ${year}`,
        entries: [],
      };
      groups.set(key, group);
    }
    group.entries.push(entry);
  }

  return Array.from(groups.values());
}

/**
 * Format total watch duration in minutes into Indonesian hours/minutes text.
 * @param {number} totalMinutes
 * @returns {string}
 */
export function formatWatchDuration(totalMinutes) {
  if (typeof totalMinutes !== 'number' || !Number.isFinite(totalMinutes) || totalMinutes <= 0) {
    return '0 mnt';
  }

  const wholeMinutes = Math.floor(totalMinutes);
  if (wholeMinutes <= 0) {
    return '0 mnt';
  }

  const hours = Math.floor(wholeMinutes / 60);
  const minutes = wholeMinutes % 60;

  if (hours === 0) {
    return `${minutes} mnt`;
  }
  if (minutes === 0) {
    return `${hours} jam`;
  }
  return `${hours} jam ${minutes} mnt`;
}

/**
 * Pure non-mutating swap of an item at `index` with `index + direction` (-1 or +1).
 * Returns a shallow copy unchanged if inputs or bounds are invalid.
 * @param {Array<any>} items
 * @param {number} index
 * @param {number} direction
 * @returns {Array<any>}
 */
export function moveFavoriteItem(items, index, direction) {
  if (!Array.isArray(items)) {
    return [];
  }

  const copy = [...items];
  if (
    !Number.isInteger(index) ||
    (direction !== -1 && direction !== 1) ||
    index < 0 ||
    index >= copy.length
  ) {
    return copy;
  }

  const target = index + direction;
  if (target < 0 || target >= copy.length) {
    return copy;
  }

  const temp = copy[index];
  copy[index] = copy[target];
  copy[target] = temp;
  return copy;
}
