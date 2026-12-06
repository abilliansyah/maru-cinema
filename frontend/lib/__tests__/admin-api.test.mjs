import { describe, it, beforeEach, afterEach } from 'node:test';
import assert from 'node:assert/strict';
import { admin } from '../api.js';

describe('admin API', () => {
  let originalFetch;
  let calls;

  beforeEach(() => {
    originalFetch = global.fetch;
    calls = [];
    global.fetch = async (url, options = {}) => {
      calls.push({ url, options });
      return {
        ok: true,
        status: 200,
        headers: {
          get: (name) => (name.toLowerCase() === 'content-type' ? 'application/json' : null),
        },
        json: async () => ({ success: true }),
      };
    };
  });

  afterEach(() => {
    global.fetch = originalFetch;
  });

  it('getMirrors sends GET /admin/idlix-mirrors with X-Admin-Key header', async () => {
    await admin.getMirrors('secret-key-123');

    assert.equal(calls.length, 1);
    assert.ok(calls[0].url.endsWith('/admin/idlix-mirrors'));
    assert.equal(calls[0].options.method ?? 'GET', 'GET');
    assert.equal(calls[0].options.headers['X-Admin-Key'], 'secret-key-123');
  });

  it('discoverMirrors sends POST /admin/idlix-mirrors/discover with X-Admin-Key header', async () => {
    await admin.discoverMirrors('secret-key-123');

    assert.equal(calls.length, 1);
    assert.ok(calls[0].url.endsWith('/admin/idlix-mirrors/discover'));
    assert.equal(calls[0].options.method, 'POST');
    assert.equal(calls[0].options.headers['X-Admin-Key'], 'secret-key-123');
  });

  it('setMirror sends POST /admin/idlix-mirrors/set with X-Admin-Key and JSON { mirror }', async () => {
    await admin.setMirror('secret-key-123', 'https://tv4.idlixku.com');

    assert.equal(calls.length, 1);
    assert.ok(calls[0].url.endsWith('/admin/idlix-mirrors/set'));
    assert.equal(calls[0].options.method, 'POST');
    assert.equal(calls[0].options.headers['X-Admin-Key'], 'secret-key-123');
    assert.deepEqual(JSON.parse(calls[0].options.body), {
      mirror: 'https://tv4.idlixku.com',
    });
  });

  it('addMirror sends POST /admin/idlix-mirrors/add with X-Admin-Key and JSON { mirror, activate } (default true)', async () => {
    await admin.addMirror('secret-key-123', 'https://tv5.idlixku.com');

    assert.equal(calls.length, 1);
    assert.ok(calls[0].url.endsWith('/admin/idlix-mirrors/add'));
    assert.equal(calls[0].options.method, 'POST');
    assert.equal(calls[0].options.headers['X-Admin-Key'], 'secret-key-123');
    assert.deepEqual(JSON.parse(calls[0].options.body), {
      mirror: 'https://tv5.idlixku.com',
      activate: true,
    });
  });

  it('addMirror respects explicit activate=false', async () => {
    await admin.addMirror('secret-key-123', 'https://tv5.idlixku.com', false);

    assert.equal(calls.length, 1);
    assert.deepEqual(JSON.parse(calls[0].options.body), {
      mirror: 'https://tv5.idlixku.com',
      activate: false,
    });
  });

  it('deleteMirror sends DELETE /admin/idlix-mirrors with X-Admin-Key and JSON { mirror }', async () => {
    await admin.deleteMirror('secret-key-123', 'https://old.idlixku.com');

    assert.equal(calls.length, 1);
    assert.ok(calls[0].url.endsWith('/admin/idlix-mirrors'));
    assert.equal(calls[0].options.method, 'DELETE');
    assert.equal(calls[0].options.headers['X-Admin-Key'], 'secret-key-123');
    assert.deepEqual(JSON.parse(calls[0].options.body), {
      mirror: 'https://old.idlixku.com',
    });
  });

  it('getCookiesStatus sends GET /admin/idlix-cookies with X-Admin-Key', async () => {
    await admin.getCookiesStatus('secret-key-123');
    assert.equal(calls.length, 1);
    assert.ok(calls[0].url.endsWith('/admin/idlix-cookies'));
    assert.equal(calls[0].options.headers['X-Admin-Key'], 'secret-key-123');
  });

  it('setCookies sends POST /admin/idlix-cookies with X-Admin-Key and JSON { cookies }', async () => {
    await admin.setCookies('secret-key-123', 'a=1; b=2');
    assert.equal(calls.length, 1);
    assert.ok(calls[0].url.endsWith('/admin/idlix-cookies'));
    assert.equal(calls[0].options.method, 'POST');
    assert.equal(calls[0].options.headers['X-Admin-Key'], 'secret-key-123');
    assert.deepEqual(JSON.parse(calls[0].options.body), { cookies: 'a=1; b=2' });
  });

  it('clearCookies sends DELETE /admin/idlix-cookies with X-Admin-Key', async () => {
    await admin.clearCookies('secret-key-123');
    assert.equal(calls.length, 1);
    assert.ok(calls[0].url.endsWith('/admin/idlix-cookies'));
    assert.equal(calls[0].options.method, 'DELETE');
    assert.equal(calls[0].options.headers['X-Admin-Key'], 'secret-key-123');
  });
});
