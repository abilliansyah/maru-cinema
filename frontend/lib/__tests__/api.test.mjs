import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { APIError } from '../api.js';

describe('APIError', () => {
  it('creates an APIError instance with status and data', () => {
    const err = new APIError('Not Found', 404, { detail: 'Film not found' });
    assert.equal(err.name, 'APIError');
    assert.equal(err.message, 'Not Found');
    assert.equal(err.status, 404);
    assert.deepEqual(err.data, { detail: 'Film not found' });
    assert.ok(err instanceof Error);
  });

  it('handles default error properties cleanly', () => {
    const err = new APIError('Internal Error', 500, null);
    assert.equal(err.status, 500);
    assert.equal(err.data, null);
  });
});
