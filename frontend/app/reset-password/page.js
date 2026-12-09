'use client';

import { Suspense, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import Link from 'next/link';
import MaruLogo from '@/components/MaruLogo';
import { Lock, Eye, EyeSlash, ArrowLeft, CheckCircle, WarningCircle } from '@phosphor-icons/react';
import { auth } from '@/lib/api';
import { translateAuthError } from '@/lib/authMessages';

function ResetPasswordContent() {
  const searchParams = useSearchParams();
  const token = searchParams.get('token')?.trim() || '';

  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [showNewPassword, setShowNewPassword] = useState(false);
  const [showConfirmPassword, setShowConfirmPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);
  const [success, setSuccess] = useState(false);

  const handleSubmit = async (e) => {
    e.preventDefault();

    if (newPassword !== confirmPassword) {
      setError('Password tidak sama.');
      return;
    }

    if (newPassword.length < 8) {
      setError('Password minimal 8 karakter.');
      return;
    }

    try {
      setLoading(true);
      setError(null);
      await auth.resetPassword(token, newPassword);
      setSuccess(true);
    } catch (err) {
      setError(translateAuthError(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-[#0b0c0f] flex items-center justify-center p-4">
      <div className="w-full max-w-sm">
        {/* Card */}
        <div className="bg-[#14181c] border border-white/[0.08] rounded-lg p-8">
          {/* MARU Logo */}
          <div className="flex justify-center mb-6">
            <Link href="/" className="select-none inline-flex items-center transition-opacity hover:opacity-90" aria-label="MARU - Beranda">
              <MaruLogo variant="lockup" size="lg" />
            </Link>
          </div>

          {/* Title */}
          <h1 className="text-xl font-bold text-white mb-6 text-center">Atur Ulang Password</h1>

          {!token ? (
            <div className="space-y-5">
              <div className="bg-red-950/40 border border-red-800/40 text-red-400 rounded-md p-4 text-sm flex items-start gap-2.5">
                <WarningCircle weight="bold" className="w-5 h-5 shrink-0 mt-0.5" />
                <p>Link tidak valid atau sudah kedaluwarsa.</p>
              </div>
              <div className="text-center">
                <Link
                  href="/lupa-password"
                  className="inline-flex items-center justify-center w-full py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] font-semibold text-white text-sm transition-colors"
                >
                  Minta link reset baru
                </Link>
              </div>
            </div>
          ) : success ? (
            <div className="space-y-5">
              <div className="bg-emerald-950/30 border border-emerald-800/40 text-emerald-300 rounded-md p-4 text-sm flex items-start gap-2.5">
                <CheckCircle weight="bold" className="w-5 h-5 shrink-0 mt-0.5 text-[#00e054]" />
                <p>Password berhasil diubah. Silakan masuk kembali.</p>
              </div>
              <Link
                href="/login"
                className="inline-flex items-center justify-center w-full py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] font-semibold text-white text-sm transition-colors"
              >
                Masuk
              </Link>
            </div>
          ) : (
            <>
              {/* Error */}
              {error && (
                <div className="mb-5 bg-red-950/40 border border-red-800/40 text-red-400 rounded p-3 text-sm space-y-2">
                  <p>{error}</p>
                  {error === 'Link tidak valid atau sudah kedaluwarsa.' && (
                    <Link
                      href="/lupa-password"
                      className="inline-block text-rose-400 hover:text-rose-300 font-medium underline transition-colors"
                    >
                      Minta link reset baru
                    </Link>
                  )}
                </div>
              )}

              {/* Form */}
              <form onSubmit={handleSubmit} className="space-y-4">
                {/* Password baru */}
                <div>
                  <label htmlFor="newPassword" className="block text-xs text-slate-400 mb-1">
                    Password baru
                  </label>
                  <div className="relative">
                    <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                      <Lock weight="bold" className="w-4 h-4 text-slate-500" />
                    </div>
                    <input
                      type={showNewPassword ? 'text' : 'password'}
                      id="newPassword"
                      value={newPassword}
                      onChange={(e) => setNewPassword(e.target.value)}
                      required
                      minLength={8}
                      className="bg-[#0b0c0f] border border-white/[0.1] rounded-md px-4 py-2.5 pl-10 pr-10 text-white text-sm w-full focus:border-[#e11d48] focus:outline-none placeholder-zinc-600 transition-colors"
                      placeholder="Minimal 8 karakter"
                    />
                    <button
                      type="button"
                      onClick={() => setShowNewPassword(!showNewPassword)}
                      className="absolute inset-y-0 right-0 pr-3 flex items-center text-slate-500 hover:text-slate-300 transition-colors duration-200"
                      aria-label={showNewPassword ? 'Sembunyikan password' : 'Tampilkan password'}
                    >
                      {showNewPassword ? (
                        <EyeSlash weight="bold" className="w-4 h-4" />
                      ) : (
                        <Eye weight="bold" className="w-4 h-4" />
                      )}
                    </button>
                  </div>
                </div>

                {/* Ulangi password baru */}
                <div>
                  <label htmlFor="confirmPassword" className="block text-xs text-slate-400 mb-1">
                    Ulangi password baru
                  </label>
                  <div className="relative">
                    <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                      <Lock weight="bold" className="w-4 h-4 text-slate-500" />
                    </div>
                    <input
                      type={showConfirmPassword ? 'text' : 'password'}
                      id="confirmPassword"
                      value={confirmPassword}
                      onChange={(e) => setConfirmPassword(e.target.value)}
                      required
                      className="bg-[#0b0c0f] border border-white/[0.1] rounded-md px-4 py-2.5 pl-10 pr-10 text-white text-sm w-full focus:border-[#e11d48] focus:outline-none placeholder-zinc-600 transition-colors"
                      placeholder="Ulangi password baru"
                    />
                    <button
                      type="button"
                      onClick={() => setShowConfirmPassword(!showConfirmPassword)}
                      className="absolute inset-y-0 right-0 pr-3 flex items-center text-slate-500 hover:text-slate-300 transition-colors duration-200"
                      aria-label={
                        showConfirmPassword
                          ? 'Sembunyikan konfirmasi password'
                          : 'Tampilkan konfirmasi password'
                      }
                    >
                      {showConfirmPassword ? (
                        <EyeSlash weight="bold" className="w-4 h-4" />
                      ) : (
                        <Eye weight="bold" className="w-4 h-4" />
                      )}
                    </button>
                  </div>
                </div>

                <button
                  type="submit"
                  disabled={loading}
                  className="w-full py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] font-semibold text-white text-sm transition-colors disabled:opacity-50 disabled:cursor-not-allowed mt-2"
                >
                  {loading ? 'Memproses...' : 'Simpan Password Baru'}
                </button>
              </form>
            </>
          )}
        </div>

        {/* Back to home */}
        <div className="mt-5 text-center">
          <Link
            href="/"
            className="inline-flex items-center gap-1.5 text-slate-500 hover:text-white text-sm transition-colors duration-200"
          >
            <ArrowLeft weight="bold" className="w-4 h-4" />
            Kembali ke Beranda
          </Link>
        </div>
      </div>
    </div>
  );
}

export default function ResetPasswordPage() {
  return (
    <Suspense
      fallback={
        <div className="min-h-screen bg-[#0b0c0f] flex items-center justify-center p-4">
          <div className="w-full max-w-sm h-96 bg-[#14181c] border border-white/[0.08] rounded-lg animate-pulse" />
        </div>
      }
    >
      <ResetPasswordContent />
    </Suspense>
  );
}
