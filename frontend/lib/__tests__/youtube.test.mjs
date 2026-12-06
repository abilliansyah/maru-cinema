import test from 'node:test';
import assert from 'node:assert/strict';
import { findYouTubeTrailer } from '../youtube.js';

test('findYouTubeTrailer returns null without calling fetchImpl for empty or whitespace title', async () => {
  let called = false;
  const mockFetch = async () => {
    called = true;
    return { ok: true, text: async () => '' };
  };

  assert.equal(await findYouTubeTrailer('', 2026, 'movie', mockFetch), null);
  assert.equal(await findYouTubeTrailer('   ', 2026, 'movie', mockFetch), null);
  assert.equal(await findYouTubeTrailer(null, 2026, 'movie', mockFetch), null);
  assert.equal(called, false);
});

test('findYouTubeTrailer extracts videoId from valid YouTube search HTML', async () => {
  let capturedUrl = '';
  let capturedOptions = null;
  const mockFetch = async (url, options) => {
    capturedUrl = url;
    capturedOptions = options;
    return {
      ok: true,
      text: async () => '<html><script>var ytInitialData = {"videoId":"dQw4w9WgXcQ"};</script></html>',
    };
  };

  const result = await findYouTubeTrailer('The Odyssey', 2026, 'movie', mockFetch);
  assert.equal(result, 'https://www.youtube.com/watch?v=dQw4w9WgXcQ');
  assert.match(capturedUrl, /^https:\/\/www\.youtube\.com\/results\?search_query=/);
  assert.ok(capturedUrl.includes(encodeURIComponent('The Odyssey 2026 official trailer')));
  assert.ok(capturedOptions?.signal);
  assert.ok(capturedOptions?.headers?.['User-Agent']);
});

test('findYouTubeTrailer returns null on non-OK HTTP status and network errors', async () => {
  const status500Fetch = async () => ({
    ok: false,
    status: 500,
    text: async () => 'Internal Server Error',
  });
  assert.equal(await findYouTubeTrailer('Dune', 2026, 'movie', status500Fetch), null);

  const errorFetch = async () => {
    throw new Error('Network failure');
  };
  assert.equal(await findYouTubeTrailer('Dune', 2026, 'series', errorFetch), null);
});
