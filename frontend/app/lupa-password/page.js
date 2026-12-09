'use client';

import { useState } from 'react';
import Link from 'next/link';
import MaruLogo from '@/components/MaruLogo';
import { EnvelopeSimple, ArrowLeft, CheckCircle } from '@phosphor-icons/react';
import { auth } from '@/lib/api';
import { translateAuthError } from '@/lib/authMessages';

export default function LupaPasswordPage() {
  const [email, setEmail] = useState('');
  const [loading, setLoading] = useState(false);
  const [submitted, setSubmitted] = useState(false);
  const [error, setError] = useState(null);

  const handleSubmit = async (e) => {
    e.preventDefault();

    try {
      setLoading(true);
      setError(null);
      await auth.forgotPassword(email);
      setSubmitted(true);
    } catch (err) {
      if (err?.status === 0 || err?.status === 429) {
        setError(translateAuthError(err));
      } else {
        setSubmitted(true);
      }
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
          <h1 className="text-xl font-bold text-white mb-2 text-center">Lupa Password</h1>

          {submitted ? (
            <div className="mt-4 space-y-5">
              <div className="bg-emerald-950/30 border border-emerald-800/40 text-emerald-300 rounded-md p-4 text-sm flex items-start gap-2.5">
                <CheckCircle weight="bold" className="w-5 h-5 shrink-0 mt-0.5 text-[#00e054]" />
                <p>
                  Jika email terdaftar dan sudah diverifikasi, link reset sudah dikirim. Periksa
                  inbox Anda.
                </p>
              </div>
              <div className="text-center">
                <Link
                  href="/login"
                  className="inline-flex items-center justify-center w-full py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] font-semibold text-white text-sm transition-colors"
                >
                  Kembali ke halaman masuk
                </Link>
              </div>
            </div>
          ) : (
            <>
              <p className="text-zinc-400 text-xs text-center mb-6">
                Masukkan email akun Anda untuk menerima link reset password.
              </p>

              {/* Error */}
              {error && (
                <div className="mb-5 bg-red-950/40 border border-red-800/40 text-red-400 rounded p-3 text-sm">
                  {error}
                </div>
              )}

              {/* Form */}
              <form onSubmit={handleSubmit} className="space-y-4">
                <div>
                  <label htmlFor="email" className="block text-xs text-slate-400 mb-1">
                    Email
                  </label>
                  <div className="relative">
                    <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                      <EnvelopeSimple weight="bold" className="w-4 h-4 text-slate-500" />
                    </div>
                    <input
                      type="email"
                      id="email"
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                      required
                      className="bg-[#0b0c0f] border border-white/[0.1] rounded-md px-4 py-2.5 pl-10 text-white text-sm w-full focus:border-[#e11d48] focus:outline-none placeholder-zinc-600 transition-colors"
                      placeholder="nama@email.com"
                    />
                  </div>
                </div>

                <button
                  type="submit"
                  disabled={loading}
                  className="w-full py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] font-semibold text-white text-sm transition-colors disabled:opacity-50 disabled:cursor-not-allowed mt-2"
                >
                  {loading ? 'Memproses...' : 'Kirim link reset'}
                </button>
              </form>

              <div className="mt-5 text-center">
                <p className="text-zinc-400 text-sm">
                  Ingat password Anda?{' '}
                  <Link
                    href="/login"
                    className="text-rose-400 hover:text-rose-300 font-medium transition-colors"
                  >
                    Masuk sekarang
                  </Link>
                </p>
              </div>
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
