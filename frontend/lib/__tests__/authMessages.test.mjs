import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { translateAuthError } from '../authMessages.js';

describe('translateAuthError', () => {
  it('maps 401 on login to Indonesian credentials message', () => {
    assert.equal(
      translateAuthError({ status: 401, message: 'invalid credentials' }),
      'Email atau password salah.'
    );
  });

  it('maps 409 email already registered', () => {
    assert.equal(
      translateAuthError({ status: 409, message: 'email already registered' }),
      'Email sudah terdaftar.'
    );
  });

  it('maps 403 current password is incorrect', () => {
    assert.equal(
      translateAuthError({ status: 403, message: 'current password is incorrect' }),
      'Password saat ini salah.'
    );
  });

  it('maps 400 token invalid or expired', () => {
    assert.equal(
      translateAuthError({ status: 400, message: 'token invalid or expired' }),
      'Link tidak valid atau sudah kedaluwarsa.'
    );
  });

  it('maps 400 new password must differ from current password', () => {
    assert.equal(
      translateAuthError({ status: 400, message: 'new password must differ from current password' }),
      'Password baru harus berbeda dari password lama.'
    );
  });

  it('maps 400 password must be at least 8 characters', () => {
    assert.equal(
      translateAuthError({ status: 400, message: 'password must be at least 8 characters' }),
      'Password minimal 8 karakter.'
    );
  });

  it('maps 400 confirmation username does not match', () => {
    assert.equal(
      translateAuthError({ status: 400, message: 'confirmation username does not match' }),
      'Username konfirmasi tidak cocok.'
    );
  });

  it('maps 429 rate limit', () => {
    assert.equal(
      translateAuthError({ status: 429, message: 'please wait before requesting another email' }),
      'Tunggu sebentar sebelum mengirim ulang.'
    );
  });

  it('maps status 0 network error', () => {
    assert.equal(
      translateAuthError({ status: 0, message: 'Network error' }),
      'Tidak dapat terhubung ke server.'
    );
  });

  it('falls back to generic Indonesian error message', () => {
    assert.equal(
      translateAuthError({ status: 500, message: 'internal server error' }),
      'Terjadi kesalahan. Coba lagi.'
    );
    assert.equal(translateAuthError(null), 'Terjadi kesalahan. Coba lagi.');
  });
});
