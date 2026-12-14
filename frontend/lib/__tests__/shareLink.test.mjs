import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { shareOrCopyLink } from '../shareLink.js';

describe('shareOrCopyLink', () => {
  it('returns error when url is empty', async () => {
    assert.equal(await shareOrCopyLink({ title: 'Test', url: '' }, {}), 'error');
  });

  it('returns shared when navigator.share succeeds', async () => {
    let called = false;
    const result = await shareOrCopyLink(
      { title: 'Dune', text: 'Sci-Fi', url: 'https://maru.local/film/dune' },
      {
        navigator: {
          share: async (payload) => {
            called = true;
            assert.equal(payload.title, 'Dune');
          },
        },
      }
    );
    assert.equal(called, true);
    assert.equal(result, 'shared');
  });

  it('returns cancelled when navigator.share throws AbortError', async () => {
    const abortErr = new Error('User cancelled');
    abortErr.name = 'AbortError';
    const result = await shareOrCopyLink(
      { title: 'Dune', url: 'https://maru.local/film/dune' },
      {
        navigator: {
          share: async () => {
            throw abortErr;
          },
          clipboard: {
            writeText: async () => {
              throw new Error('should not fall back on AbortError');
            },
          },
        },
      }
    );
    assert.equal(result, 'cancelled');
  });

  it('falls back to clipboard when navigator.share throws non-abort error or is unavailable', async () => {
    let copiedUrl = '';
    const res1 = await shareOrCopyLink(
      { title: 'Dune', url: 'https://maru.local/film/dune' },
      {
        navigator: {
          share: async () => {
            throw new Error('NotAllowedError');
          },
          clipboard: {
            writeText: async (u) => {
              copiedUrl = u;
            },
          },
        },
      }
    );
    assert.equal(res1, 'copied');
    assert.equal(copiedUrl, 'https://maru.local/film/dune');

    const res2 = await shareOrCopyLink(
      { title: 'Dark', url: 'https://maru.local/series/dark' },
      {
        navigator: {
          clipboard: {
            writeText: async (u) => {
              copiedUrl = u;
            },
          },
        },
      }
    );
    assert.equal(res2, 'copied');
    assert.equal(copiedUrl, 'https://maru.local/series/dark');
  });

  it('returns error when both share and clipboard fail or are missing', async () => {
    const res = await shareOrCopyLink(
      { title: 'Dark', url: 'https://maru.local/series/dark' },
      {
        navigator: {
          clipboard: {
            writeText: async () => {
              throw new Error('denied');
            },
          },
        },
      }
    );
    assert.equal(res, 'error');
  });
});
