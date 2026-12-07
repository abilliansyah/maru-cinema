const RATING_STEPS = [0.5, 1.0, 1.5, 2.0, 2.5, 3.0, 3.5, 4.0, 4.5, 5.0];

const ID_MONTHS = [
  'Jan',
  'Feb',
  'Mar',
  'Apr',
  'Mei',
  'Jun',
  'Jul',
  'Agu',
  'Sep',
  'Okt',
  'Nov',
  'Des',
];

/**
 * Formats a numeric star rating (0.5..5.0) with one decimal place.
 * Returns empty string for null, undefined, or invalid values.
 */
export function formatStarLabel(rating) {
  if (rating === null || rating === undefined || rating === '') {
    return '';
  }
  const num = Number(rating);
  if (!Number.isFinite(num) || num <= 0 || num > 5) {
    return '';
  }
  return num.toFixed(1);
}

/**
 * Normalizes rating histogram buckets into 10 entries (0.5..5.0)
 * with heightPct scaled 0..100 against the max bucket count.
 */
export function normalizeHistogram(buckets) {
  const countsByStep = new Map();

  if (Array.isArray(buckets)) {
    for (const bucket of buckets) {
      if (!bucket) continue;
      const ratingNum = Number(bucket.rating);
      const countNum = Number(bucket.count);
      if (!Number.isFinite(ratingNum) || !Number.isFinite(countNum) || countNum < 0) {
        continue;
      }
      const stepKey = Math.round(ratingNum * 2);
      if (stepKey >= 1 && stepKey <= 10) {
        countsByStep.set(stepKey, Math.floor(countNum));
      }
    }
  }

  let maxCount = 0;
  const raw = RATING_STEPS.map((rating) => {
    const stepKey = Math.round(rating * 2);
    const count = countsByStep.get(stepKey) || 0;
    if (count > maxCount) {
      maxCount = count;
    }
    return { rating, count };
  });

  return raw.map(({ rating, count }) => ({
    rating,
    count,
    heightPct: maxCount > 0 ? Math.round((count / maxCount) * 100) : 0,
  }));
}

/**
 * Extracts 1-2 uppercase initials from a display name or username.
 * Falls back to "U" when empty or invalid.
 */
export function getUserInitials(name) {
  if (typeof name !== 'string') {
    return 'U';
  }
  const trimmed = name.trim();
  if (!trimmed) {
    return 'U';
  }
  const parts = trimmed.split(/\s+/).filter(Boolean);
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }
  return parts[0].slice(0, 2).toUpperCase();
}

/**
 * Resolves the canonical frontend detail route for a film or series.
 */
export function getMediaHref(mediaType, mediaSlug) {
  return mediaType === 'series' ? `/series/${mediaSlug}` : `/film/${mediaSlug}`;
}

/**
 * Formats an ISO date string into a compact Indonesian date
 * (e.g. "7 Des 2026" or "Hari ini").
 */
export function formatRelativeDate(isoDate) {
  if (!isoDate) {
    return '';
  }
  const date = new Date(isoDate);
  if (Number.isNaN(date.getTime())) {
    return '';
  }
  const now = new Date();
  if (
    date.getFullYear() === now.getFullYear() &&
    date.getMonth() === now.getMonth() &&
    date.getDate() === now.getDate()
  ) {
    return 'Hari ini';
  }
  return `${date.getDate()} ${ID_MONTHS[date.getMonth()]} ${date.getFullYear()}`;
}
