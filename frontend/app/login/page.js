'use client';

import { Suspense, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import MaruLogo from '@/components/MaruLogo';
import { EnvelopeSimple, Lock, Eye, EyeSlash, ArrowLeft } from '@phosphor-icons/react';
import { useAuth } from '@/hooks/useAuth';
import { translateAuthError } from '@/lib/authMessages';

function LoginContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { login } = useAuth();

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [remember, setRemember] = useState(true);
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const handleSubmit = async (e) => {
    e.preventDefault();

    try {
      setLoading(true);
      setError(null);

      await login(email, password, remember);

      // Redirect to intended page or home
      const redirect = searchParams.get('redirect') || '/';
      router.push(redirect);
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
                  className="bg-[#0b0c0f] border border-white/[0.1] rounded-md px-4 py-2.5 pl-10 text-white text-sm w-full focus:border-[#e11d48] focus:outline-none placeholder-zinc-600 transition-colors"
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
                  className="bg-[#0b0c0f] border border-white/[0.1] rounded-md px-4 py-2.5 pl-10 pr-10 text-white text-sm w-full focus:border-[#e11d48] focus:outline-none placeholder-zinc-600 transition-colors"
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

            {/* Remember me & Forgot password */}
            <div className="flex items-center justify-between text-xs pt-0.5">
              <label
                htmlFor="remember"
                className="inline-flex items-center gap-2 text-slate-400 hover:text-slate-300 cursor-pointer select-none"
              >
                <input
                  type="checkbox"
                  id="remember"
                  checked={remember}
                  onChange={(e) => setRemember(e.target.checked)}
                  className="w-4 h-4 rounded border-white/[0.1] bg-[#0b0c0f] accent-[#e11d48] cursor-pointer"
                />
                <span>Ingat saya</span>
              </label>
              <Link
                href="/lupa-password"
                className="text-rose-400 hover:text-rose-300 font-medium transition-colors"
              >
                Lupa password?
              </Link>
            </div>

            {/* Submit */}
            <button
              type="submit"
              disabled={loading}
              className="w-full py-2.5 rounded-md bg-[#e11d48] hover:bg-[#be123c] font-semibold text-white text-sm transition-colors disabled:opacity-50 disabled:cursor-not-allowed mt-2"
            >
              {loading ? 'Memproses...' : 'Masuk'}
            </button>
          </form>

          {/* Register link */}
          <div className="mt-5 text-center">
            <p className="text-zinc-400 text-sm">
              Belum punya akun?{' '}
              <Link
                href="/register"
                className="text-rose-400 hover:text-rose-300 font-medium transition-colors"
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
        <div className="min-h-screen bg-[#0b0c0f] flex items-center justify-center p-4">
          <div className="w-full max-w-sm h-96 bg-[#14181c] border border-white/[0.08] rounded-lg animate-pulse" />
        </div>
      }
    >
      <LoginContent />
    </Suspense>
  );
}
