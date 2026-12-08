import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { deviceLabel } from '../device.js';

describe('deviceLabel', () => {
  it('detects Chrome on Windows', () => {
    const ua =
      'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36';
    assert.equal(deviceLabel(ua), 'Chrome di Windows');
  });

  it('detects Safari on iPhone', () => {
    const ua =
      'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1';
    assert.equal(deviceLabel(ua), 'Safari di iPhone');
  });

  it('detects Firefox on Linux', () => {
    const ua =
      'Mozilla/5.0 (X11; Linux x86_64; rv:121.0) Gecko/20100101 Firefox/121.0';
    assert.equal(deviceLabel(ua), 'Firefox di Linux');
  });

  it('returns fallback for empty or unrecognized user agent', () => {
    assert.equal(deviceLabel(''), 'Perangkat tidak dikenal');
    assert.equal(deviceLabel(null), 'Perangkat tidak dikenal');
    assert.equal(deviceLabel('custom-bot/1.0'), 'Perangkat tidak dikenal');
  });
});
