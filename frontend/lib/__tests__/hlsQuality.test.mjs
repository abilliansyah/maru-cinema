import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import {
  classifyResolution,
  pickHighestQualityLevelIndex,
  getSortedQualityLevels,
  formatLevelMenuLabel,
} from '../hlsQuality.js';

describe('classifyResolution', () => {
  it('classifies standard and cinemascope 2.39:1 Full HD (1920x800) as 1080p FHD', () => {
    assert.deepEqual(classifyResolution(1920, 1080), {
      tier: 1080,
      badgeLabel: '1080p FHD',
      menuLabel: '1080p Full HD',
    });
    assert.deepEqual(classifyResolution(1920, 800), {
      tier: 1080,
      badgeLabel: '1080p FHD',
      menuLabel: '1080p Full HD',
    });
  });

  it('classifies standard and cinemascope 720p (1280x534) as 720p HD', () => {
    assert.deepEqual(classifyResolution(1280, 720), {
      tier: 720,
      badgeLabel: '720p HD',
      menuLabel: '720p HD',
    });
    assert.deepEqual(classifyResolution(1280, 534), {
      tier: 720,
      badgeLabel: '720p HD',
      menuLabel: '720p HD',
    });
  });

  it('classifies 4K, 480p SD, lower heights, and missing dimensions cleanly', () => {
    assert.equal(classifyResolution(3840, 1600)?.badgeLabel, '2160p 4K');
    assert.equal(classifyResolution(854, 480)?.badgeLabel, '480p SD');
    assert.equal(classifyResolution(640, 360)?.badgeLabel, '360p');
    assert.equal(classifyResolution(0, 0), null);
    assert.equal(classifyResolution(null, undefined), null);
  });
});

describe('pickHighestQualityLevelIndex', () => {
  it('picks highest resolution regardless of ascending or descending playlist order', () => {
    const descending = [
      { width: 1920, height: 800, bitrate: 4200000 },
      { width: 1280, height: 534, bitrate: 2100000 },
      { width: 854, height: 356, bitrate: 900000 },
    ];
    assert.equal(pickHighestQualityLevelIndex(descending), 0);

    const ascending = [...descending].reverse();
    assert.equal(pickHighestQualityLevelIndex(ascending), 2);
  });

  it('breaks pixel ties by bitrate and handles missing dimensions using bitrate', () => {
    const levels = [
      { width: 0, height: 0, bitrate: 1200000 },
      { width: 0, height: 0, bitrate: 3500000 },
      { width: 0, height: 0, bitrate: 800000 },
    ];
    assert.equal(pickHighestQualityLevelIndex(levels), 1);
    assert.equal(pickHighestQualityLevelIndex([]), -1);
    assert.equal(pickHighestQualityLevelIndex(null), -1);
  });
});

describe('getSortedQualityLevels', () => {
  it('sorts levels from highest resolution/bitrate to lowest while preserving original index', () => {
    const levels = [
      { width: 1280, height: 534, bitrate: 2000000 },
      { width: 1920, height: 800, bitrate: 4000000 },
      { width: 640, height: 268, bitrate: 600000 },
    ];
    const sorted = getSortedQualityLevels(levels);
    assert.deepEqual(
      sorted.map((item) => item.index),
      [1, 0, 2]
    );
  });
});

describe('formatLevelMenuLabel', () => {
  it('marks highest known resolution level with (Tertinggi) and uses width-aware label', () => {
    const levels = [
      { width: 1920, height: 800, bitrate: 4000000 },
      { width: 1280, height: 534, bitrate: 2000000 },
    ];
    assert.equal(
      formatLevelMenuLabel(levels[0], 0, levels),
      '1080p Full HD (Tertinggi)'
    );
    assert.equal(formatLevelMenuLabel(levels[1], 1, levels), '720p HD');
  });

  it('never falsely labels missing-dimension levels as 1080p', () => {
    const unknownOnly = [{ width: 0, height: 0, bitrate: 0 }];
    const label = formatLevelMenuLabel(unknownOnly[0], 0, unknownOnly);
    assert.equal(label, 'Otomatis (Server)');
    assert.doesNotMatch(label, /1080p/i);

    const bitrateOnly = [{ width: 0, height: 0, bitrate: 1500000 }];
    assert.equal(formatLevelMenuLabel(bitrateOnly[0], 0, bitrateOnly), '720p HD (1500 kbps)');
  });
});
