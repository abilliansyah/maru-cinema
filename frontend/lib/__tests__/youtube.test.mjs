import test from 'node:test';
import assert from 'node:assert/strict';
import {
  findYouTubeTrailer,
  hasValidTrailer,
  resolveTrailerEmbed,
} from '../youtube.js';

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

test('resolveTrailerEmbed resolves valid youtubeKey with and without autoplay', () => {
  assert.equal(
    resolveTrailerEmbed({ youtubeKey: 'dQw4w9WgXcQ' }),
    'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ?rel=0'
  );
  assert.equal(
    resolveTrailerEmbed({ youtubeKey: '  dQw4w9WgXcQ  ', autoplay: true }),
    'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ?autoplay=1&rel=0'
  );
  assert.equal(hasValidTrailer({ youtubeKey: 'dQw4w9WgXcQ' }), true);
});

test('resolveTrailerEmbed normalizes allowlisted YouTube watch, youtu.be, embed, and shorts URLs', () => {
  assert.equal(
    resolveTrailerEmbed({ embedUrl: 'https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=12s' }),
    'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ?rel=0'
  );
  assert.equal(
    resolveTrailerEmbed({ embedUrl: 'https://youtu.be/dQw4w9WgXcQ?si=test', autoplay: true }),
    'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ?autoplay=1&rel=0'
  );
  assert.equal(
    resolveTrailerEmbed({ embedUrl: 'https://youtube.com/embed/dQw4w9WgXcQ' }),
    'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ?rel=0'
  );
  assert.equal(
    resolveTrailerEmbed({ embedUrl: 'https://m.youtube.com/shorts/dQw4w9WgXcQ' }),
    'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ?rel=0'
  );
  assert.equal(
    resolveTrailerEmbed({ embedUrl: 'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ' }),
    'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ?rel=0'
  );
});

test('resolveTrailerEmbed allows player.vimeo.com/video/ URLs and rejects other Vimeo paths', () => {
  assert.equal(
    resolveTrailerEmbed({ embedUrl: 'https://player.vimeo.com/video/123456789?h=abcdef' }),
    'https://player.vimeo.com/video/123456789?h=abcdef'
  );
  assert.equal(
    resolveTrailerEmbed({ embedUrl: 'https://player.vimeo.com/video/' }),
    null
  );
  assert.equal(
    resolveTrailerEmbed({ embedUrl: 'https://player.vimeo.com/other/123456789' }),
    null
  );
});

test('resolveTrailerEmbed rejects arbitrary hosts, non-https schemes, and malformed YouTube URLs', () => {
  assert.equal(resolveTrailerEmbed({ embedUrl: 'https://evil.example.com/embed/123' }), null);
  assert.equal(resolveTrailerEmbed({ embedUrl: 'javascript:alert(1)' }), null);
  assert.equal(resolveTrailerEmbed({ embedUrl: 'http://www.youtube.com/watch?v=dQw4w9WgXcQ' }), null);
  assert.equal(resolveTrailerEmbed({ embedUrl: 'https://www.youtube.com/watch?v=bad' }), null);
  assert.equal(resolveTrailerEmbed({ embedUrl: 'https://www.youtube.com/results?search_query=trailer' }), null);
  assert.equal(resolveTrailerEmbed({ embedUrl: 'https://youtu.be/' }), null);
  assert.equal(resolveTrailerEmbed({ youtubeKey: 'short', embedUrl: 'not-a-url' }), null);
  assert.equal(hasValidTrailer({ embedUrl: 'https://evil.example.com/embed' }), false);
});
