'use client';

import { Suspense, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { EnvelopeSimple, Lock, Eye, EyeSlash, ArrowLeft } from '@phosphor-icons/react';
import { useAuth } from '@/hooks/useAuth';

function LoginContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { login } = useAuth();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const handleSubmit = async (e) => {
    e.preventDefault();

    try {
      setLoading(true);
      setError(null);

      await login(email, password);

      // Redirect to intended page or home
      const redirect = searchParams.get('redirect') || '/';
      router.push(redirect);
    } catch (err) {
      setError(err.message || 'Login gagal. Periksa email dan password Anda.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-[#07080b] flex items-center justify-center p-4">
      <div className="w-full max-w-sm">
        {/* Card */}
        <div className="bg-[#0c0d12] border border-white/[0.08] rounded-2xl p-8 shadow-2xl">
          {/* MARU Logo */}
          <div className="flex justify-center mb-6">
            <Link href="/" className="flex items-center gap-2.5 group select-none">
              <div className="w-9 h-9 rounded-full bg-gradient-to-tr from-rose-600 via-rose-500 to-amber-400 p-[2px] shadow-lg shadow-rose-600/30">
                <div className="w-full h-full bg-[#0a0a0f] rounded-full flex items-center justify-center">
                  <span className="w-3 h-3 rounded-full bg-rose-500" />
                </div>
              </div>
              <span className="text-2xl font-black text-white tracking-wider">
                MARU
              </span>
            </Link>
          </div>

          {/* Title */}
          <h1 className="text-xl font-bold text-white mb-6 text-center">Masuk ke Akun</h1>

          {/* Error */}
          {error && (
            <div className="mb-5 bg-red-950/40 border border-red-800/40 text-red-400 rounded p-3 text-sm">
              {error}
            </div>
          )}

          {/* Form */}
          <form onSubmit={handleSubmit} className="space-y-4">
            {/* Email */}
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
                  className="bg-zinc-800 border border-white/[0.1] rounded px-4 py-3 pl-10 text-white text-sm w-full focus:border-[#E50914] focus:outline-none placeholder-slate-600 transition-colors duration-200"
                  placeholder="nama@email.com"
                />
              </div>
            </div>

            {/* Password */}
            <div>
              <label htmlFor="password" className="block text-xs text-slate-400 mb-1">
                Password
              </label>
              <div className="relative">
                <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                  <Lock weight="bold" className="w-4 h-4 text-slate-500" />
                </div>
                <input
                  type={showPassword ? 'text' : 'password'}
                  id="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  required
                  className="bg-zinc-800 border border-white/[0.1] rounded px-4 py-3 pl-10 pr-10 text-white text-sm w-full focus:border-[#E50914] focus:outline-none placeholder-slate-600 transition-colors duration-200"
                  placeholder="Masukkan password"
                />
                <button
                  type="button"
                  onClick={() => setShowPassword(!showPassword)}
                  className="absolute inset-y-0 right-0 pr-3 flex items-center text-slate-500 hover:text-slate-300 transition-colors duration-200"
                  aria-label={showPassword ? 'Sembunyikan password' : 'Tampilkan password'}
                >
                  {showPassword ? (
                    <EyeSlash weight="bold" className="w-4 h-4" />
                  ) : (
                    <Eye weight="bold" className="w-4 h-4" />
                  )}
                </button>
              </div>
            </div>

            {/* Submit */}
            <button
              type="submit"
              disabled={loading}
              className="w-full py-3 rounded-full bg-gradient-to-r from-rose-600 via-rose-500 to-amber-500 hover:from-rose-500 hover:to-amber-400 font-bold text-white text-sm transition-all duration-200 hover:scale-[1.02] active:scale-[0.98] disabled:opacity-50 disabled:cursor-not-allowed mt-2 shadow-lg shadow-rose-900/30"
            >
              {loading ? 'Memproses...' : 'Masuk'}
            </button>
          </form>

          {/* Register link */}
          <div className="mt-5 text-center">
            <p className="text-slate-400 text-sm">
              Belum punya akun?{' '}
              <Link
                href="/register"
                className="text-[#E50914] hover:text-red-400 font-medium transition-colors duration-200"
              >
                Daftar sekarang
              </Link>
            </p>
          </div>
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

export default function LoginPage() {
  return (
    <Suspense
      fallback={
        <div className="min-h-screen bg-[#07080b] flex items-center justify-center p-4">
          <div className="w-full max-w-sm h-96 bg-[#0c0d12] border border-white/[0.08] rounded-2xl animate-pulse" />
        </div>
      }
    >
      <LoginContent />
    </Suspense>
  );
}
