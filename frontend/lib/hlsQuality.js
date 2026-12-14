/**
 * Width-aware HLS quality classification, level selection, and label helpers.
 * Handles widescreen/cinemascope (e.g. 1920x800) accurately without false 1080p guesses.
 */

function toPositiveNumber(val) {
  const n = Number(val);
  return Number.isFinite(n) && n > 0 ? n : 0;
}

function computeLevelScore(level) {
  const width = toPositiveNumber(level?.width);
  const height = toPositiveNumber(level?.height);
  const bitrate = toPositiveNumber(level?.bitrate);
  const pixelArea = width > 0 && height > 0 ? width * height : height > 0 ? height * height : width > 0 ? width * width : 0;
  return { pixelArea, bitrate };
}

/**
 * Classifies video dimensions into a standard Indonesian resolution descriptor.
 * Uses width as well as height so 2.39:1 cinemascope streams (1920x800) report 1080p FHD.
 */
export function classifyResolution(width, height) {
  const w = toPositiveNumber(width);
  const h = toPositiveNumber(height);
  if (w === 0 && h === 0) return null;

  if (w >= 3800 || h >= 2160) {
    return { tier: 2160, badgeLabel: '2160p 4K', menuLabel: '4K Ultra HD' };
  }
  if (w >= 1900 || h >= 1080) {
    return { tier: 1080, badgeLabel: '1080p FHD', menuLabel: '1080p Full HD' };
  }
  if (w >= 1260 || h >= 720) {
    return { tier: 720, badgeLabel: '720p HD', menuLabel: '720p HD' };
  }
  if (w >= 850 || h >= 480) {
    return { tier: 480, badgeLabel: '480p SD', menuLabel: '480p SD' };
  }
  if (h > 0) {
    const label = `${h}p`;
    return { tier: h, badgeLabel: label, menuLabel: label };
  }
  const widthLabel = `${w}w`;
  return { tier: w, badgeLabel: widthLabel, menuLabel: widthLabel };
}

/**
 * Returns levels sorted from highest resolution/bitrate to lowest while preserving original index.
 */
export function getSortedQualityLevels(levels) {
  if (!Array.isArray(levels) || levels.length === 0) return [];

  return levels
    .map((level, index) => ({
      index,
      level,
      ...computeLevelScore(level),
    }))
    .sort((a, b) => {
      if (b.pixelArea !== a.pixelArea) return b.pixelArea - a.pixelArea;
      if (b.bitrate !== a.bitrate) return b.bitrate - a.bitrate;
      return a.index - b.index;
    });
}

/**
 * Picks the index of the highest-quality HLS level based on pixel area then bitrate.
 * Returns -1 when levels is empty or invalid.
 */
export function pickHighestQualityLevelIndex(levels) {
  const sorted = getSortedQualityLevels(levels);
  return sorted.length > 0 ? sorted[0].index : -1;
}

/**
 * Formats an HLS level for the player quality settings menu without fake 1080p fallbacks.
 */
export function formatLevelMenuLabel(level, index, levels = []) {
  const info = classifyResolution(level?.width, level?.height);
  const highestIdx = pickHighestQualityLevelIndex(levels);

  if (info) {
    return index === highestIdx && levels.length > 1
      ? `${info.menuLabel} (Tertinggi)`
      : info.menuLabel;
  }

  const bitrate = toPositiveNumber(level?.bitrate);
  if (bitrate > 0) {
    const kbps = Math.round(bitrate / 1000);
    if (bitrate >= 2500000) return `1080p Full HD (${kbps} kbps)`;
    if (bitrate >= 1000000) return `720p HD (${kbps} kbps)`;
    return `${kbps} kbps`;
  }

  return 'Otomatis (Server)';
}
