/**
 * Translates backend auth & account API errors into user-facing Indonesian copy.
 */
export function translateAuthError(err) {
  const status = err?.status;
  const msg = String(err?.message || '').toLowerCase();

  if (status === 0) {
    return 'Tidak dapat terhubung ke server.';
  }
  if (status === 429) {
    return 'Tunggu sebentar sebelum mengirim ulang.';
  }
  if (status === 401) {
    return 'Email atau password salah.';
  }
  if (status === 409 && msg.includes('email already registered')) {
    return 'Email sudah terdaftar.';
  }
  if (status === 403 && msg.includes('current password is incorrect')) {
    return 'Password saat ini salah.';
  }
  if (status === 400) {
    if (msg.includes('token invalid or expired')) {
      return 'Link tidak valid atau sudah kedaluwarsa.';
    }
    if (msg.includes('new password must differ')) {
      return 'Password baru harus berbeda dari password lama.';
    }
    if (msg.includes('password must be at least 8 characters')) {
      return 'Password minimal 8 karakter.';
    }
    if (msg.includes('confirmation username does not match')) {
      return 'Username konfirmasi tidak cocok.';
    }
  }

  return 'Terjadi kesalahan. Coba lagi.';
}
